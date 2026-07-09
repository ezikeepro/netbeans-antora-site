package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
)

// ListProducers returns all producers (Admin only route).
func (h *Handlers) ListProducers(w http.ResponseWriter, r *http.Request) {
	producers, err := h.Store.ListProducers(r.Context())
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, producers)
}

type createProducerRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	Name       string `json:"name"`
	StudioName string `json:"studio_name"`
}

// CreateProducer provisions a producer account (Admin only).
func (h *Handlers) CreateProducer(w http.ResponseWriter, r *http.Request) {
	var req createProducerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.Email == "" || req.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "email and password required")
		return
	}
	p, err := h.Store.CreateProducer(r.Context(), req.Email, req.Password, req.Name, req.StudioName)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, p)
}

// GetProducer returns one producer.
func (h *Handlers) GetProducer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	p, err := h.Store.GetProducer(r.Context(), id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

type updateProducerRequest struct {
	StudioName string `json:"studio_name"`
	Name       string `json:"name"`
}

// UpdateProducer patches a producer (Admin only).
func (h *Handlers) UpdateProducer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req updateProducerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	p, err := h.Store.UpdateProducer(r.Context(), id, req.StudioName, req.Name)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

// DeleteProducer removes a producer (Admin only).
func (h *Handlers) DeleteProducer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.DeleteProducer(r.Context(), id); err != nil {
		writeStoreErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
