package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

// StudioAnalytics serves the studio dashboard. Admins see the whole studio;
// producers are transparently scoped to their own team.
func (h *Handlers) StudioAnalytics(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	from, to := parseRange(r)
	scope, err := h.producerScopeForRequest(r.Context(), p)
	if err != nil {
		httpx.Error(w, http.StatusForbidden, "not permitted")
		return
	}
	dash, err := h.Store.GetStudioDashboard(r.Context(), from, to, scope)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dash)
}

// ProducerAnalytics serves a specific producer's dashboard (Admin, or the
// producer themselves).
func (h *Handlers) ProducerAnalytics(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if p.Role == models.RoleProducer {
		prod, err := h.Store.GetProducerByUser(r.Context(), p.UserID)
		if err != nil || prod.ID != id {
			httpx.Error(w, http.StatusForbidden, "out of scope")
			return
		}
	}
	from, to := parseRange(r)
	dash, err := h.Store.GetStudioDashboard(r.Context(), from, to, &id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dash)
}

// OperatorAnalytics serves the operator card. Producers can only view their own
// operators; operators can only view themselves.
func (h *Handlers) OperatorAnalytics(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	op, err := h.Store.GetOperator(r.Context(), id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	switch p.Role {
	case models.RoleProducer:
		if !h.canAccessProducer(r, op.ProducerID) {
			httpx.Error(w, http.StatusForbidden, "out of scope")
			return
		}
	case models.RoleOperator:
		if op.UserID != p.UserID {
			httpx.Error(w, http.StatusForbidden, "out of scope")
			return
		}
	}
	from, to := parseRange(r)
	stats, err := h.Store.GetOperatorStats(r.Context(), id, from, to)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, stats)
}

// Leaderboard returns top operators for a period (?period=week|month).
func (h *Handlers) Leaderboard(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	from, to := periodRange(r.URL.Query().Get("period"))
	scope, _ := h.producerScopeForRequest(r.Context(), p)
	rows, err := h.Store.Leaderboard(r.Context(), from, to, scope, 10)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, rows)
}
