package services

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/smtp"
	"strconv"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/cache"
	"github.com/ezikeepro/webcam-crm/backend/internal/config"
	"github.com/ezikeepro/webcam-crm/backend/internal/queue"
	"github.com/ezikeepro/webcam-crm/backend/internal/store"
)

// WSMessage is the payload bridged over Redis pub/sub to the API's WebSocket hub.
type WSMessage struct {
	UserID  string `json:"user_id"`
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

// Dispatcher runs in the worker process and delivers notification jobs across
// channels: it persists the in-app record, bridges a live WebSocket event via
// Redis, and best-effort delivers Telegram and Email.
type Dispatcher struct {
	store    *store.Store
	cache    *cache.Cache
	cfg      *config.Config
	log      *slog.Logger
	telegram *TelegramClient
}

// NewDispatcher wires a Dispatcher.
func NewDispatcher(st *store.Store, c *cache.Cache, cfg *config.Config, log *slog.Logger) *Dispatcher {
	return &Dispatcher{
		store:    st,
		cache:    c,
		cfg:      cfg,
		log:      log,
		telegram: NewTelegramClient(cfg.TelegramBotToken, log),
	}
}

// Handle processes a single notification job. Returning an error causes the
// queue to requeue the delivery.
func (d *Dispatcher) Handle(ctx context.Context, job queue.NotificationJob) error {
	userID, err := uuid.Parse(job.UserID)
	if err != nil {
		return nil // unrecoverable: drop
	}

	settings, err := d.store.GetSettings(ctx, userID)
	if err != nil {
		return err
	}

	var link *string
	if job.Link != "" {
		link = &job.Link
	}

	// Always persist an in-app record; it also backs the bell dropdown.
	n, err := d.store.CreateNotification(ctx, userID, job.Type, job.Title, job.Body, ChannelInApp, link)
	if err != nil {
		return err
	}

	// Bridge a live WebSocket event to the API process.
	unread, _ := d.store.UnreadCount(ctx, userID)
	msg, _ := json.Marshal(WSMessage{
		UserID: userID.String(),
		Type:   "notification",
		Payload: map[string]any{
			"notification": n,
			"unread_count": unread,
		},
	})
	if err := d.cache.Publish(ctx, cache.WSChannel, msg); err != nil {
		d.log.Warn("ws bridge publish", "err", err)
	}

	// Fan out to opt-in channels. Failures here are logged, not fatal, so a
	// broken SMTP server never blocks in-app delivery.
	for _, ch := range job.Channels {
		switch ch {
		case ChannelTelegram:
			if settings.NotifyTelegram && settings.TelegramChatID != nil {
				d.telegram.Send(ctx, *settings.TelegramChatID, job.Title, job.Body, job.Link)
			}
		case ChannelEmail:
			if settings.NotifyEmail {
				d.sendEmail(ctx, userID, job.Title, job.Body)
			}
		case ChannelPush, ChannelInApp:
			// In-app already persisted; Web Push delivery is handled client-side
			// via the persisted record + WebSocket signal.
		}
	}
	return nil
}

func (d *Dispatcher) sendEmail(ctx context.Context, userID uuid.UUID, subject, body string) {
	if d.cfg.SMTPHost == "" {
		return
	}
	user, err := d.store.GetUser(ctx, userID)
	if err != nil {
		return
	}
	addr := d.cfg.SMTPHost + ":" + strconv.Itoa(d.cfg.SMTPPort)
	auth := smtp.PlainAuth("", d.cfg.SMTPUser, d.cfg.SMTPPassword, d.cfg.SMTPHost)
	msg := []byte("From: " + d.cfg.SMTPFrom + "\r\n" +
		"To: " + user.Email + "\r\n" +
		"Subject: " + subject + "\r\n\r\n" + body + "\r\n")
	if err := smtp.SendMail(addr, auth, d.cfg.SMTPFrom, []string{user.Email}, msg); err != nil {
		d.log.Warn("smtp send", "err", err)
	}
}
