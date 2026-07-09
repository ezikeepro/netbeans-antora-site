package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
)

// ListModels returns models scoped to the caller's producer when applicable.
func (h *Handlers) ListModels(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	scope, err := h.scopeFromQueryOrRole(r, p)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	list, err := h.Store.ListModels(r.Context(), scope)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

type createModelRequest struct {
	Name             string  `json:"name"`
	Nickname         string  `json:"nickname"`
	PlatformUsername *string `json:"platform_username"`
	ProducerID       string  `json:"producer_id"`
}

// CreateModel adds a model under a producer.
func (h *Handlers) CreateModel(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	var req createModelRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	producerID, err := h.resolveTargetProducer(r, p, req.ProducerID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "producer scope required")
		return
	}
	m, err := h.Store.CreateModel(r.Context(), producerID, req.Name, req.Nickname, req.PlatformUsername)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, m)
}

type updateModelRequest struct {
	Name             string  `json:"name"`
	Nickname         string  `json:"nickname"`
	PlatformUsername *string `json:"platform_username"`
	IsActive         *bool   `json:"is_active"`
}

// UpdateModel patches a model within scope.
func (h *Handlers) UpdateModel(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.Store.GetModel(r.Context(), id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if !h.canAccessProducer(r, existing.ProducerID) {
		httpx.Error(w, http.StatusForbidden, "out of scope")
		return
	}
	var req updateModelRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	m, err := h.Store.UpdateModel(r.Context(), id, req.Name, req.Nickname, req.PlatformUsername, req.IsActive)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, m)
}

// DeleteModel removes a model within scope.
func (h *Handlers) DeleteModel(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.Store.GetModel(r.Context(), id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if !h.canAccessProducer(r, existing.ProducerID) {
		httpx.Error(w, http.StatusForbidden, "out of scope")
		return
	}
	if err := h.Store.DeleteModel(r.Context(), id); err != nil {
		writeStoreErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
