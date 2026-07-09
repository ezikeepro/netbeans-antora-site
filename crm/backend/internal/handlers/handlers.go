// Package handlers implements the HTTP API surface described in the spec's
// section 5. Handlers are thin: they validate input, enforce scoping, and
// delegate to the store and services.
package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/auth"
	"github.com/ezikeepro/webcam-crm/backend/internal/cache"
	"github.com/ezikeepro/webcam-crm/backend/internal/config"
	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
	"github.com/ezikeepro/webcam-crm/backend/internal/search"
	"github.com/ezikeepro/webcam-crm/backend/internal/services"
	"github.com/ezikeepro/webcam-crm/backend/internal/store"
	"github.com/ezikeepro/webcam-crm/backend/internal/ws"
)

// Handlers bundles the dependencies shared by all HTTP handlers.
type Handlers struct {
	Store    *store.Store
	Auth     *auth.Manager
	Cache    *cache.Cache
	Search   *search.Client
	Notifier *services.Notifier
	Hub      *ws.Hub
	Cfg      *config.Config
}

// producerScopeForRequest returns the producer id a producer principal is
// limited to. For admins it returns nil (no scope). For producers it resolves
// their own producer record. Other roles get an error.
func (h *Handlers) producerScopeForRequest(ctx context.Context, p *middleware.Principal) (*uuid.UUID, error) {
	switch p.Role {
	case models.RoleAdmin:
		return nil, nil
	case models.RoleProducer:
		prod, err := h.Store.GetProducerByUser(ctx, p.UserID)
		if err != nil {
			return nil, err
		}
		return &prod.ID, nil
	default:
		return nil, store.ErrNotFound
	}
}

// parseRange reads from/to query params, defaulting to the trailing 30 days.
func parseRange(r *http.Request) (string, string) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if to == "" {
		to = time.Now().Format("2006-01-02")
	}
	if from == "" {
		from = time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	}
	return from, to
}

func writeStoreErr(w http.ResponseWriter, err error) {
	if err == store.ErrNotFound {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	httpx.Error(w, http.StatusInternalServerError, err.Error())
}
