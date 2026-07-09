// Package server wires the HTTP router and the graceful HTTP server.
package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/ezikeepro/webcam-crm/backend/internal/config"
	"github.com/ezikeepro/webcam-crm/backend/internal/handlers"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

// NewRouter builds the full API surface described in the specification.
func NewRouter(h *handlers.Handlers, cfg *config.Config) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "X-API-Key"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/healthz", h.Health)
	r.Get("/api/v1/ws", h.WebSocket)

	authed := middleware.Authenticator(h.Auth)
	admin := middleware.RequireRole(models.RoleAdmin)
	adminOrProducer := middleware.RequireRole(models.RoleAdmin, models.RoleProducer)

	r.Route("/api/v1", func(r chi.Router) {
		// --- Auth (public) ---
		r.Post("/auth/login", h.Login)
		r.Post("/auth/refresh", h.Refresh)
		r.Post("/auth/logout", h.Logout)

		// --- Extension token ingestion (API-key auth, not JWT) ---
		r.Post("/shifts/{id}/tokens", h.SubmitTokens)

		// --- Authenticated routes ---
		r.Group(func(r chi.Router) {
			r.Use(authed)

			r.Get("/users/me", h.Me)
			r.Patch("/users/me", h.UpdateMe)

			// Producers (admin-managed).
			r.With(admin).Get("/producers", h.ListProducers)
			r.With(admin).Post("/producers", h.CreateProducer)
			r.Get("/producers/{id}", h.GetProducer)
			r.With(admin).Patch("/producers/{id}", h.UpdateProducer)
			r.With(admin).Delete("/producers/{id}", h.DeleteProducer)

			// Operators.
			r.Get("/operators", h.ListOperators)
			r.With(adminOrProducer).Post("/operators", h.CreateOperator)
			r.Get("/operators/{id}", h.GetOperator)
			r.With(adminOrProducer).Patch("/operators/{id}", h.UpdateOperator)
			r.With(admin).Post("/operators/{id}/move", h.MoveOperator)
			r.With(adminOrProducer).Delete("/operators/{id}", h.DeleteOperator)
			r.With(adminOrProducer).Post("/operators/{id}/api-key", h.IssueOperatorKey)
			r.Get("/operators/{id}/stats", h.OperatorAnalytics)

			// Models.
			r.Get("/models", h.ListModels)
			r.With(adminOrProducer).Post("/models", h.CreateModel)
			r.With(adminOrProducer).Patch("/models/{id}", h.UpdateModel)
			r.With(adminOrProducer).Delete("/models/{id}", h.DeleteModel)

			// Shifts.
			r.Get("/shifts", h.ListShifts)
			r.Get("/shifts/active", h.ActiveShift)
			r.With(adminOrProducer).Post("/shifts", h.CreateShift)
			r.With(adminOrProducer).Post("/shifts/copy-week", h.CopyWeek)
			r.With(adminOrProducer).Patch("/shifts/{id}", h.UpdateShift)
			r.With(adminOrProducer).Delete("/shifts/{id}", h.DeleteShift)
			r.Post("/shifts/{id}/start", h.StartShift)
			r.Post("/shifts/{id}/end", h.EndShift)
			r.With(adminOrProducer).Post("/shifts/{id}/tokens-manual", h.SetTokensManual)

			// Analytics.
			r.Get("/analytics/studio", h.StudioAnalytics)
			r.Get("/analytics/producer/{id}", h.ProducerAnalytics)
			r.Get("/analytics/operator/{id}", h.OperatorAnalytics)
			r.Get("/analytics/leaderboard", h.Leaderboard)
			r.Get("/analytics/export/operators.csv", h.ExportOperatorsCSV)

			// Notifications.
			r.Get("/notifications", h.ListNotifications)
			r.Patch("/notifications/{id}/read", h.MarkNotificationRead)
			r.Patch("/notifications/read-all", h.MarkAllNotificationsRead)
		})
	})

	return r
}
