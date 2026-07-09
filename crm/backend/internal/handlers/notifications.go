package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
)

// ListNotifications returns the caller's notifications with an unread count.
func (h *Handlers) ListNotifications(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := h.Store.ListNotifications(r.Context(), p.UserID, limit)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	unread, _ := h.Store.UnreadCount(r.Context(), p.UserID)
	httpx.JSON(w, http.StatusOK, map[string]any{"items": list, "unread_count": unread})
}

// MarkNotificationRead marks one notification as read.
func (h *Handlers) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.MarkRead(r.Context(), p.UserID, id); err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "read"})
}

// MarkAllNotificationsRead marks every notification read for the caller.
func (h *Handlers) MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	if err := h.Store.MarkAllRead(r.Context(), p.UserID); err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "all read"})
}
