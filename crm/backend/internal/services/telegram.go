package services

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// TelegramClient is a minimal Bot API client for sending alert messages.
type TelegramClient struct {
	token string
	log   *slog.Logger
	http  *http.Client
}

// NewTelegramClient builds a client. An empty token disables sending.
func NewTelegramClient(token string, log *slog.Logger) *TelegramClient {
	return &TelegramClient{token: token, log: log, http: &http.Client{Timeout: 10 * time.Second}}
}

// Send delivers a message to a chat. It is best-effort: errors are logged only.
func (t *TelegramClient) Send(ctx context.Context, chatID, title, body, link string) {
	if t.token == "" {
		return
	}
	text := "*" + title + "*\n" + body
	if link != "" {
		text += "\n" + link
	}
	payload, _ := json.Marshal(map[string]any{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	})
	url := "https://api.telegram.org/bot" + t.token + "/sendMessage"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.http.Do(req)
	if err != nil {
		t.log.Warn("telegram send", "err", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		t.log.Warn("telegram send non-2xx", "status", resp.StatusCode)
	}
}
