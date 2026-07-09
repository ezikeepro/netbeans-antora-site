package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
)

// ListOperators returns operators, scoped to the caller's producer when the
// caller is a producer.
func (h *Handlers) ListOperators(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	scope, err := h.scopeFromQueryOrRole(r, p)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	ops, err := h.Store.ListOperators(r.Context(), scope)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ops)
}

type createOperatorRequest struct {
	Email      string  `json:"email"`
	Password   string  `json:"password"`
	Name       string  `json:"name"`
	Nickname   string  `json:"nickname"`
	Phone      *string `json:"phone"`
	ProducerID string  `json:"producer_id"` // required for admin; ignored for producer
}

// CreateOperator provisions an operator under a producer.
func (h *Handlers) CreateOperator(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	var req createOperatorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	producerID, err := h.resolveTargetProducer(r, p, req.ProducerID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "producer scope required")
		return
	}
	if req.Email == "" || req.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "email and password required")
		return
	}
	op, err := h.Store.CreateOperator(r.Context(), producerID, req.Email, req.Password, req.Name, req.Nickname, req.Phone)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, op)
}

// GetOperator returns one operator, enforcing producer scope.
func (h *Handlers) GetOperator(w http.ResponseWriter, r *http.Request) {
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
	if !h.canAccessProducer(r, op.ProducerID) {
		httpx.Error(w, http.StatusForbidden, "out of scope")
		return
	}
	httpx.JSON(w, http.StatusOK, op)
}

type updateOperatorRequest struct {
	Nickname string  `json:"nickname"`
	Phone    *string `json:"phone"`
	IsActive *bool   `json:"is_active"`
}

// UpdateOperator patches an operator within scope.
func (h *Handlers) UpdateOperator(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.Store.GetOperator(r.Context(), id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if !h.canAccessProducer(r, existing.ProducerID) {
		httpx.Error(w, http.StatusForbidden, "out of scope")
		return
	}
	var req updateOperatorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	op, err := h.Store.UpdateOperator(r.Context(), id, req.Nickname, req.Phone, req.IsActive)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, op)
}

type moveOperatorRequest struct {
	ProducerID string `json:"producer_id"`
}

// MoveOperator reassigns an operator to another producer (Admin only).
func (h *Handlers) MoveOperator(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req moveOperatorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	newProducer, err := uuid.Parse(req.ProducerID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid producer_id")
		return
	}
	if err := h.Store.MoveOperator(r.Context(), id, newProducer); err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "moved"})
}

// DeleteOperator removes an operator within scope.
func (h *Handlers) DeleteOperator(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.Store.GetOperator(r.Context(), id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if !h.canAccessProducer(r, existing.ProducerID) {
		httpx.Error(w, http.StatusForbidden, "out of scope")
		return
	}
	if err := h.Store.DeleteOperator(r.Context(), id); err != nil {
		writeStoreErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// IssueOperatorKey creates a browser-extension API key for an operator.
func (h *Handlers) IssueOperatorKey(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.Store.GetOperator(r.Context(), id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if !h.canAccessProducer(r, existing.ProducerID) {
		httpx.Error(w, http.StatusForbidden, "out of scope")
		return
	}
	key, err := h.Store.IssueAPIKey(r.Context(), id, "extension")
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"api_key": key})
}

// --- scoping helpers shared by operators and models ---

// scopeFromQueryOrRole resolves the producer filter: admins may pass ?producerId=,
// producers are always locked to their own producer.
func (h *Handlers) scopeFromQueryOrRole(r *http.Request, p *middleware.Principal) (*uuid.UUID, error) {
	if p.Role == models.RoleProducer {
		prod, err := h.Store.GetProducerByUser(r.Context(), p.UserID)
		if err != nil {
			return nil, err
		}
		return &prod.ID, nil
	}
	if q := r.URL.Query().Get("producerId"); q != "" {
		id, err := uuid.Parse(q)
		if err != nil {
			return nil, err
		}
		return &id, nil
	}
	return nil, nil
}

// resolveTargetProducer determines which producer a create should attach to.
func (h *Handlers) resolveTargetProducer(r *http.Request, p *middleware.Principal, requested string) (uuid.UUID, error) {
	if p.Role == models.RoleProducer {
		prod, err := h.Store.GetProducerByUser(r.Context(), p.UserID)
		if err != nil {
			return uuid.Nil, err
		}
		return prod.ID, nil
	}
	return uuid.Parse(requested)
}

// canAccessProducer reports whether the caller may touch resources under a
// producer. Admins always may; producers only their own.
func (h *Handlers) canAccessProducer(r *http.Request, producerID uuid.UUID) bool {
	p := middleware.MustPrincipal(r.Context())
	if p.Role == models.RoleAdmin {
		return true
	}
	if p.Role == models.RoleProducer {
		prod, err := h.Store.GetProducerByUser(r.Context(), p.UserID)
		return err == nil && prod.ID == producerID
	}
	return false
}
