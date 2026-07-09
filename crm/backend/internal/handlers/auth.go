package handlers

import (
	"net/http"
	"time"

	"github.com/ezikeepro/webcam-crm/backend/internal/auth"
	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken string      `json:"access_token"`
	ExpiresAt   time.Time   `json:"expires_at"`
	User        interface{} `json:"user"`
}

// Login authenticates a user, returns an access token in the body and sets the
// refresh token as an httpOnly cookie (per the spec's auth module).
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	user, err := h.Store.GetUserByEmail(r.Context(), req.Email)
	if err != nil || !user.IsActive || !auth.CheckPassword(user.PasswordHash, req.Password) {
		httpx.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	access, exp, err := h.Auth.Generate(user.ID, user.Role, auth.AccessToken)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "token error")
		return
	}
	refresh, refreshExp, err := h.Auth.Generate(user.ID, user.Role, auth.RefreshToken)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "token error")
		return
	}
	h.setRefreshCookie(w, refresh, refreshExp)
	httpx.JSON(w, http.StatusOK, loginResponse{AccessToken: access, ExpiresAt: exp, User: user})
}

// Refresh mints a new access token from a valid refresh cookie, rotating the
// refresh token.
func (h *Handlers) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "missing refresh token")
		return
	}
	claims, err := h.Auth.Parse(cookie.Value)
	if err != nil || claims.Type != auth.RefreshToken {
		httpx.Error(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	user, err := h.Store.GetUser(r.Context(), claims.UserID)
	if err != nil || !user.IsActive {
		httpx.Error(w, http.StatusUnauthorized, "user unavailable")
		return
	}
	access, exp, err := h.Auth.Generate(user.ID, user.Role, auth.AccessToken)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "token error")
		return
	}
	refresh, refreshExp, _ := h.Auth.Generate(user.ID, user.Role, auth.RefreshToken)
	h.setRefreshCookie(w, refresh, refreshExp)
	httpx.JSON(w, http.StatusOK, loginResponse{AccessToken: access, ExpiresAt: exp, User: user})
}

// Logout clears the refresh cookie.
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   h.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

func (h *Handlers) setRefreshCookie(w http.ResponseWriter, token string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    token,
		Path:     "/api/v1/auth",
		Domain:   h.Cfg.CookieDomain,
		HttpOnly: true,
		Secure:   h.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  exp,
	})
}

// Me returns the current authenticated user.
func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	user, err := h.Store.GetUser(r.Context(), p.UserID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	settings, _ := h.Store.GetSettings(r.Context(), p.UserID)
	httpx.JSON(w, http.StatusOK, map[string]any{"user": user, "settings": settings})
}

type updateMeRequest struct {
	Name           string  `json:"name"`
	AvatarURL      *string `json:"avatar_url"`
	NotifyTelegram *bool   `json:"notify_telegram"`
	NotifyPush     *bool   `json:"notify_push"`
	NotifyEmail    *bool   `json:"notify_email"`
	TelegramChatID *string `json:"telegram_chat_id"`
}

// UpdateMe patches the current user's profile and notification settings.
func (h *Handlers) UpdateMe(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	var req updateMeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	user, err := h.Store.UpdateUserProfile(r.Context(), p.UserID, req.Name, req.AvatarURL)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	settings, _ := h.Store.GetSettings(r.Context(), p.UserID)
	if req.NotifyTelegram != nil {
		settings.NotifyTelegram = *req.NotifyTelegram
	}
	if req.NotifyPush != nil {
		settings.NotifyPush = *req.NotifyPush
	}
	if req.NotifyEmail != nil {
		settings.NotifyEmail = *req.NotifyEmail
	}
	if req.TelegramChatID != nil {
		settings.TelegramChatID = req.TelegramChatID
	}
	if err := h.Store.UpdateSettings(r.Context(), settings); err != nil {
		writeStoreErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"user": user, "settings": settings})
}
