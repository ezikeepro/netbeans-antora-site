package handlers

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
	"github.com/ezikeepro/webcam-crm/backend/internal/services"
)

type tokensRequest struct {
	Tokens     int    `json:"tokens"`
	Platform   string `json:"platform"`
	RecordedAt string `json:"recorded_at"`
}

// SubmitTokens ingests a token reading from the browser extension. It is
// authenticated by the operator's X-API-Key (not JWT). The reported `tokens`
// value is the cumulative session total.
func (h *Handlers) SubmitTokens(w http.ResponseWriter, r *http.Request) {
	shiftID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid shift id")
		return
	}
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		httpx.Error(w, http.StatusUnauthorized, "missing X-API-Key")
		return
	}
	operatorID, err := h.Store.ResolveAPIKey(r.Context(), apiKey)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "invalid api key")
		return
	}
	shift, err := h.Store.GetShift(r.Context(), shiftID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if shift.OperatorID != operatorID {
		httpx.Error(w, http.StatusForbidden, "shift does not belong to operator")
		return
	}

	var req tokensRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	recordedAt := time.Now()
	if req.RecordedAt != "" {
		if t, err := time.Parse(time.RFC3339, req.RecordedAt); err == nil {
			recordedAt = t
		}
	}
	prevBest, _ := h.Store.ShiftBestTokens(r.Context(), operatorID, shiftID)

	ev, err := h.Store.RecordTokens(r.Context(), shiftID, req.Tokens, req.Platform, recordedAt)
	if err != nil {
		writeStoreErr(w, err)
		return
	}

	// Detect a new personal token record and notify the operator.
	if req.Tokens > prevBest && prevBest > 0 {
		if uid, err := h.Store.UserIDForOperator(r.Context(), operatorID); err == nil {
			h.Notifier.Notify(r.Context(), []uuid.UUID{uid}, "token_record",
				"New token record!",
				"You just set a new personal best this shift.", "/shifts",
				services.ChannelInApp, services.ChannelPush)
		}
	}

	if updated, err := h.Store.GetShift(r.Context(), shiftID); err == nil {
		h.indexShift(r.Context(), updated)
	}
	httpx.JSON(w, http.StatusAccepted, ev)
}

type manualTokensRequest struct {
	Tokens int `json:"tokens"`
}

// SetTokensManual lets a producer/admin set a shift's token total by hand
// (fallback for operators without the extension). Requires JWT.
func (h *Handlers) SetTokensManual(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.Store.GetShift(r.Context(), id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if !h.canAccessProducer(r, existing.ProducerID) {
		httpx.Error(w, http.StatusForbidden, "out of scope")
		return
	}
	var req manualTokensRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	sh, err := h.Store.SetShiftTokensManual(r.Context(), id, req.Tokens)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	h.indexShift(r.Context(), sh)
	httpx.JSON(w, http.StatusOK, sh)
}

// ActiveShift returns the operator's current active shift for the extension.
func (h *Handlers) ActiveShift(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	if p.Role != models.RoleOperator {
		httpx.Error(w, http.StatusForbidden, "operators only")
		return
	}
	op, err := h.Store.GetOperatorByUser(r.Context(), p.UserID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	sh, err := h.Store.GetActiveShiftForOperator(r.Context(), op.ID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, sh)
}
