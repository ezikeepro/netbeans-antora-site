// Package scheduler runs the cron jobs from the specification: late-arrival and
// no-show detection, schedule-creation reminders, the Sunday deadline warning,
// and upcoming-shift reminders.
package scheduler

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"

	"github.com/ezikeepro/webcam-crm/backend/internal/services"
	"github.com/ezikeepro/webcam-crm/backend/internal/store"
)

// Scheduler owns the cron runner and the dependencies its jobs need.
type Scheduler struct {
	c        *cron.Cron
	store    *store.Store
	notifier *services.Notifier
	log      *slog.Logger
}

// New builds a scheduler.
func New(st *store.Store, n *services.Notifier, log *slog.Logger) *Scheduler {
	return &Scheduler{
		c:        cron.New(),
		store:    st,
		notifier: n,
		log:      log,
	}
}

// Start registers all jobs and begins running them.
func (s *Scheduler) Start(ctx context.Context) error {
	jobs := []struct {
		spec string
		fn   func()
	}{
		// Late arrivals: every 2 minutes (spec §7).
		{"*/2 * * * *", func() { s.checkLate(ctx) }},
		// No-shows: every 5 minutes.
		{"*/5 * * * *", func() { s.checkNoShows(ctx) }},
		// Upcoming shift reminders: every 5 minutes.
		{"*/5 * * * *", func() { s.remindUpcoming(ctx) }},
		// Schedule creation reminders: Fri 18:00 and Sat 12:00.
		{"0 18 * * 5", func() { s.remindSchedule(ctx, "Schedule reminder", "Please create next week's schedule.") }},
		{"0 12 * * 6", func() { s.remindSchedule(ctx, "Schedule reminder", "Reminder: next week's schedule is still pending.") }},
		// Deadline warning: Sun 20:00.
		{"0 20 * * 0", func() { s.remindSchedule(ctx, "Schedule deadline", "The schedule deadline is tonight at 23:59.") }},
	}
	for _, j := range jobs {
		if _, err := s.c.AddFunc(j.spec, j.fn); err != nil {
			return err
		}
	}
	s.c.Start()
	s.log.Info("scheduler started", "jobs", len(jobs))
	return nil
}

// Stop halts the cron runner.
func (s *Scheduler) Stop() { s.c.Stop() }

func (s *Scheduler) checkLate(ctx context.Context) {
	candidates, err := s.store.MarkLateShifts(ctx, 10)
	if err != nil {
		s.log.Warn("mark late", "err", err)
		return
	}
	for _, c := range candidates {
		recipients := s.producerAndAdmins(ctx, c.ProducerID)
		s.notifier.Notify(ctx, recipients, "shift_late",
			"Operator is late",
			c.Nickname+" has not started their shift (10+ min late).", "/schedule",
			services.ChannelInApp, services.ChannelPush, services.ChannelTelegram)
	}
}

func (s *Scheduler) checkNoShows(ctx context.Context) {
	candidates, err := s.store.MarkNoShows(ctx, 30)
	if err != nil {
		s.log.Warn("mark no-shows", "err", err)
		return
	}
	for _, c := range candidates {
		recipients := s.producerAndAdmins(ctx, c.ProducerID)
		s.notifier.Notify(ctx, recipients, "shift_missed",
			"Shift missed (no-show)",
			c.Nickname+" did not show up for their shift (30+ min).", "/schedule",
			services.ChannelInApp, services.ChannelPush, services.ChannelTelegram, services.ChannelEmail)
	}
}

func (s *Scheduler) remindUpcoming(ctx context.Context) {
	candidates, err := s.store.UpcomingShifts(ctx, 30)
	if err != nil {
		s.log.Warn("upcoming shifts", "err", err)
		return
	}
	for _, c := range candidates {
		uid, err := s.store.UserIDForOperator(ctx, c.OperatorID)
		if err != nil {
			continue
		}
		s.notifier.Notify(ctx, []uuid.UUID{uid}, "shift_soon",
			"Shift starting soon",
			"Your shift starts within 30 minutes.", "/schedule",
			services.ChannelInApp, services.ChannelPush)
	}
}

func (s *Scheduler) remindSchedule(ctx context.Context, title, body string) {
	producers, err := s.store.ListProducers(ctx)
	if err != nil {
		s.log.Warn("list producers", "err", err)
		return
	}
	for _, p := range producers {
		s.notifier.Notify(ctx, []uuid.UUID{p.UserID}, "schedule_reminder",
			title, body, "/schedule",
			services.ChannelInApp, services.ChannelPush, services.ChannelEmail)
	}
}

// producerAndAdmins returns the producer's user id plus all admin ids.
func (s *Scheduler) producerAndAdmins(ctx context.Context, producerID uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	if uid, err := s.store.UserIDForProducer(ctx, producerID); err == nil {
		out = append(out, uid)
	}
	if admins, err := s.store.AdminUserIDs(ctx); err == nil {
		out = append(out, admins...)
	}
	return out
}
