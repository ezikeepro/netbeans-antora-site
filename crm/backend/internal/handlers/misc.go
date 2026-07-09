package handlers

import (
	"net/http"
	"strconv"

	"github.com/ezikeepro/webcam-crm/backend/internal/httpx"
	"github.com/ezikeepro/webcam-crm/backend/internal/middleware"
)

func itoaInt(i int) string  { return strconv.Itoa(i) }
func ftoa(f float64) string { return strconv.FormatFloat(f, 'f', 2, 64) }

// Health is a liveness/readiness probe.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.Store.Pool().Ping(r.Context()); err != nil {
		httpx.Error(w, http.StatusServiceUnavailable, "db unavailable")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// WebSocket upgrades the connection for real-time in-app notifications. The
// access token is supplied via the `token` query param (browsers cannot set
// headers on the WebSocket handshake).
func (h *Handlers) WebSocket(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		httpx.Error(w, http.StatusUnauthorized, "missing token")
		return
	}
	claims, err := h.Auth.Parse(token)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "invalid token")
		return
	}
	h.Hub.Handle(claims.UserID, w, r)
}

// analyticsExport streams the analytical table as CSV.
func (h *Handlers) ExportOperatorsCSV(w http.ResponseWriter, r *http.Request) {
	p := middleware.MustPrincipal(r.Context())
	from, to := parseRange(r)
	scope, _ := h.producerScopeForRequest(r.Context(), p)
	dash, err := h.Store.GetStudioDashboard(r.Context(), from, to, scope)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=operators.csv")
	_, _ = w.Write([]byte("operator,tokens,income_usd,shifts\n"))
	for _, row := range dash.TopOperators {
		line := row.Name + "," +
			itoaInt(int(row.Tokens)) + "," +
			ftoa(row.IncomeUSD) + "," +
			itoaInt(row.Shifts) + "\n"
		_, _ = w.Write([]byte(line))
	}
}
