// Command api is the CRM HTTP/WebSocket server. It owns the request surface,
// the live WebSocket hub, and publishes notification jobs to RabbitMQ.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ezikeepro/webcam-crm/backend/internal/auth"
	"github.com/ezikeepro/webcam-crm/backend/internal/cache"
	"github.com/ezikeepro/webcam-crm/backend/internal/config"
	"github.com/ezikeepro/webcam-crm/backend/internal/database"
	"github.com/ezikeepro/webcam-crm/backend/internal/handlers"
	"github.com/ezikeepro/webcam-crm/backend/internal/logger"
	"github.com/ezikeepro/webcam-crm/backend/internal/queue"
	"github.com/ezikeepro/webcam-crm/backend/internal/search"
	"github.com/ezikeepro/webcam-crm/backend/internal/server"
	"github.com/ezikeepro/webcam-crm/backend/internal/services"
	"github.com/ezikeepro/webcam-crm/backend/internal/store"
	"github.com/ezikeepro/webcam-crm/backend/internal/ws"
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
	if err := database.Migrate(ctx, pool); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}

	st := store.New(pool)
	if err := st.EnsureSeed(ctx,
		envDefault("ADMIN_EMAIL", "admin@webcam-crm.local"),
		envDefault("ADMIN_PASSWORD", "admin12345")); err != nil {
		log.Error("seed", "err", err)
		os.Exit(1)
	}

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

	var searchClient *search.Client
	if sc, err := search.Connect(cfg.ElasticURL, log); err != nil {
		log.Warn("elasticsearch connect failed; search disabled", "err", err)
	} else {
		if err := sc.EnsureIndices(ctx); err != nil {
			log.Warn("elasticsearch index setup failed", "err", err)
		}
		searchClient = sc
	}

	hub := ws.NewHub(log)
	go server.RunWSBridge(ctx, rc, hub, log)

	h := &handlers.Handlers{
		Store:    st,
		Auth:     auth.NewManager(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL),
		Cache:    rc,
		Search:   searchClient,
		Notifier: services.NewNotifier(q),
		Hub:      hub,
		Cfg:      cfg,
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.NewRouter(h, cfg),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("api listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("shutting down api")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func envDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
