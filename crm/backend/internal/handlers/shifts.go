package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
	"github.com/ezikeepro/webcam-crm/backend/internal/models"
	"github.com/ezikeepro/webcam-crm/backend/internal/store"
)

// ListShifts returns shifts for a week (?week=2026-W20) or an explicit range,
// optionally filtered by producer/operator and scoped to the caller.
func (h *Handlers) ListShifts(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	f := store.ShiftFilter{}

	if week := r.URL.Query().Get("week"); week != "" {
		from, to, err := weekRange(week)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid week")
			return
		}
		f.From, f.To = from, to
	} else {
		f.From, f.To = parseRange(r)
	}

	// Apply role scoping.
	switch p.Role {
	case models.RoleProducer:
		prod, err := h.Store.GetProducerByUser(r.Context(), p.UserID)
		if err != nil {
			writeStoreErr(w, err)
			return
		}
		f.ProducerID = &prod.ID
	case models.RoleOperator:
		op, err := h.Store.GetOperatorByUser(r.Context(), p.UserID)
		if err != nil {
			writeStoreErr(w, err)
			return
		}
		f.OperatorID = &op.ID
	case models.RoleAdmin:
		if q := r.URL.Query().Get("producerId"); q != "" {
			if id, err := uuid.Parse(q); err == nil {
				f.ProducerID = &id
			}
		}
	}
	if q := r.URL.Query().Get("operatorId"); q != "" && p.Role != models.RoleOperator {
		if id, err := uuid.Parse(q); err == nil {
			f.OperatorID = &id
		}
	}

	shifts, err := h.Store.ListShifts(r.Context(), f)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, shifts)
}

type createShiftRequest struct {
	OperatorID string   `json:"operator_id"`
	ModelIDs   []string `json:"model_ids"`
	Date       string   `json:"date"`
	StartTime  string   `json:"start_time"`
	EndTime    string   `json:"end_time"`
	Platform   string   `json:"platform"`
	Notes      *string  `json:"notes"`
	ProducerID string   `json:"producer_id"`
}

// CreateShift schedules a shift, enforcing the Sunday deadline for producers.
func (h *Handlers) CreateShift(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	var req createShiftRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	producerID, err := h.resolveTargetProducer(r, p, req.ProducerID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "producer scope required")
		return
	}
	if err := h.checkDeadline(p, req.Date); err != nil {
		httpx.Error(w, http.StatusForbidden, err.Error())
		return
	}
	operatorID, err := uuid.Parse(req.OperatorID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid operator_id")
		return
	}
	modelIDs, err := parseUUIDs(req.ModelIDs)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid model_ids")
		return
	}
	sh, err := h.Store.CreateShift(r.Context(), store.CreateShiftInput{
		ProducerID: producerID,
		OperatorID: operatorID,
		ModelIDs:   modelIDs,
		Date:       req.Date,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Platform:   req.Platform,
		Notes:      req.Notes,
	})
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	h.indexShift(r.Context(), sh)
	httpx.JSON(w, http.StatusCreated, sh)
}

type updateShiftRequest struct {
	OperatorID *string   `json:"operator_id"`
	ModelIDs   *[]string `json:"model_ids"`
	Date       *string   `json:"date"`
	StartTime  *string   `json:"start_time"`
	EndTime    *string   `json:"end_time"`
	Platform   *string   `json:"platform"`
	Status     *string   `json:"status"`
	Notes      *string   `json:"notes"`
}

// UpdateShift patches a shift; producers are blocked after the deadline.
func (h *Handlers) UpdateShift(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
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
	if err := h.checkDeadline(p, existing.Date); err != nil {
		httpx.Error(w, http.StatusForbidden, err.Error())
		return
	}
	var req updateShiftRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	in := store.UpdateShiftInput{Date: req.Date, StartTime: req.StartTime, EndTime: req.EndTime, Platform: req.Platform, Notes: req.Notes}
	if req.OperatorID != nil {
		oid, err := uuid.Parse(*req.OperatorID)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid operator_id")
			return
		}
		in.OperatorID = &oid
	}
	if req.ModelIDs != nil {
		ids, err := parseUUIDs(*req.ModelIDs)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid model_ids")
			return
		}
		in.ModelIDs = &ids
	}
	if req.Status != nil {
		st := models.ShiftStatus(*req.Status)
		in.Status = &st
	}
	sh, err := h.Store.UpdateShift(r.Context(), id, in)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	h.indexShift(r.Context(), sh)
	httpx.JSON(w, http.StatusOK, sh)
}

// DeleteShift removes a shift (deadline enforced for producers).
func (h *Handlers) DeleteShift(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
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
	if err := h.checkDeadline(p, existing.Date); err != nil {
		httpx.Error(w, http.StatusForbidden, err.Error())
		return
	}
	if err := h.Store.DeleteShift(r.Context(), id); err != nil {
		writeStoreErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// StartShift lets an operator mark the actual start of their shift.
func (h *Handlers) StartShift(w http.ResponseWriter, r *http.Request) {
	h.transitionShift(w, r, h.Store.StartShift)
}

// EndShift lets an operator mark the actual end of their shift.
func (h *Handlers) EndShift(w http.ResponseWriter, r *http.Request) {
	h.transitionShift(w, r, h.Store.EndShift)
}

func (h *Handlers) transitionShift(w http.ResponseWriter, r *http.Request, fn func(context.Context, uuid.UUID) (*models.Shift, error)) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	sh, err := fn(r.Context(), id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	h.indexShift(r.Context(), sh)
	httpx.JSON(w, http.StatusOK, sh)
}

type copyWeekRequest struct {
	FromWeek   string `json:"from_week"`
	ToWeek     string `json:"to_week"`
	ProducerID string `json:"producer_id"`
}

// CopyWeek duplicates a producer's shifts from one ISO week to another,
// resetting statuses and token totals — the "copy last week" planner feature.
func (h *Handlers) CopyWeek(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	var req copyWeekRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	producerID, err := h.resolveTargetProducer(r, p, req.ProducerID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "producer scope required")
		return
	}
	fromStart, _, err := weekRange(req.FromWeek)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid from_week")
		return
	}
	toStart, toEnd, err := weekRange(req.ToWeek)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid to_week")
		return
	}
	if err := h.checkDeadline(p, toEnd); err != nil {
		httpx.Error(w, http.StatusForbidden, err.Error())
		return
	}
	fromT, _ := time.Parse("2006-01-02", fromStart)
	toT, _ := time.Parse("2006-01-02", toStart)
	dayShift := int(toT.Sub(fromT).Hours() / 24)

	fromEnd := fromT.AddDate(0, 0, 6).Format("2006-01-02")
	src, err := h.Store.ListShifts(r.Context(), store.ShiftFilter{From: fromStart, To: fromEnd, ProducerID: &producerID})
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	created := 0
	for _, s := range src {
		d, _ := time.Parse("2006-01-02", s.Date)
		newDate := d.AddDate(0, 0, dayShift).Format("2006-01-02")
		sh, err := h.Store.CreateShift(r.Context(), store.CreateShiftInput{
			ProducerID: producerID,
			OperatorID: s.OperatorID,
			ModelIDs:   s.ModelIDs,
			Date:       newDate,
			StartTime:  s.StartTime,
			EndTime:    s.EndTime,
			Platform:   s.Platform,
			Notes:      s.Notes,
		})
		if err == nil {
			h.indexShift(r.Context(), sh)
			created++
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]int{"created": created})
}

// checkDeadline enforces that producers cannot mutate a shift once the Sunday
// 23:59 deadline of the week preceding the shift has passed. Admins bypass it.
func (h *Handlers) checkDeadline(p *middleware.Principal, date string) error {
	if p.Role == models.RoleAdmin {
		return nil
	}
	deadline, err := scheduleDeadline(date)
	if err != nil {
		return err
	}
	if time.Now().After(deadline) {
		return fmt.Errorf("schedule locked: editing deadline (%s) has passed; contact an admin",
			deadline.Format("2006-01-02 15:04"))
	}
	return nil
}

// indexShift pushes a shift document into Elasticsearch (best-effort).
func (h *Handlers) indexShift(ctx context.Context, sh *models.Shift) {
	if h.Search == nil {
		return
	}
	h.Search.IndexShift(ctx, sh.ID.String(), map[string]any{
		"shift_id":          sh.ID.String(),
		"producer_id":       sh.ProducerID.String(),
		"operator_id":       sh.OperatorID.String(),
		"operator_nickname": sh.OperatorNickname,
		"platform":          sh.Platform,
		"status":            string(sh.Status),
		"date":              sh.Date,
		"tokens_total":      sh.TokensTotal,
		"income_usd":        sh.IncomeUSD,
	})
}
