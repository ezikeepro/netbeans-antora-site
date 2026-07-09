// Command worker consumes notification jobs from RabbitMQ and runs the cron
// scheduler. It delivers notifications across channels and bridges live events
// to the API's WebSocket hub via Redis pub/sub.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ezikeepro/webcam-crm/backend/internal/cache"
	"github.com/ezikeepro/webcam-crm/backend/internal/config"
	"github.com/ezikeepro/webcam-crm/backend/internal/database"
	"github.com/ezikeepro/webcam-crm/backend/internal/logger"
	"github.com/ezikeepro/webcam-crm/backend/internal/queue"
	"github.com/ezikeepro/webcam-crm/backend/internal/scheduler"
	"github.com/ezikeepro/webcam-crm/backend/internal/services"
	"github.com/ezikeepro/webcam-crm/backend/internal/store"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.Env)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Error("database connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	st := store.New(pool)

	rc, err := cache.Connect(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Error("redis connect", "err", err)
		os.Exit(1)
	}
	defer rc.Close()

	q, err := queue.Connect(cfg.RabbitMQURL)
	if err != nil {
		log.Error("rabbitmq connect", "err", err)
		os.Exit(1)
	}
	defer q.Close()

	// Cron scheduler publishes notification jobs.
	sched := scheduler.New(st, services.NewNotifier(q), log)
	if err := sched.Start(ctx); err != nil {
		log.Error("scheduler start", "err", err)
		os.Exit(1)
	}
	defer sched.Stop()

	// Consume and deliver notification jobs.
	dispatcher := services.NewDispatcher(st, rc, cfg, log)
	go func() {
		log.Info("worker consuming notifications")
		if err := q.Consume(ctx, dispatcher.Handle); err != nil && ctx.Err() == nil {
			log.Error("consume", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("shutting down worker")
}
