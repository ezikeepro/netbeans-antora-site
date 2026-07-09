package server

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/cache"
	"github.com/ezikeepro/webcam-crm/backend/internal/services"
	"github.com/ezikeepro/webcam-crm/backend/internal/ws"
)

// RunWSBridge subscribes to the Redis pub/sub channel that the worker publishes
// notifications on and forwards each message to the live WebSocket hub. This
// decouples the worker (which persists/delivers) from the API (which holds the
// socket connections).
func RunWSBridge(ctx context.Context, c *cache.Cache, hub *ws.Hub, log *slog.Logger) {
	sub := c.Subscribe(ctx, cache.WSChannel)
	defer sub.Close()
	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			var m services.WSMessage
			if err := json.Unmarshal([]byte(msg.Payload), &m); err != nil {
				continue
			}
			uid, err := uuid.Parse(m.UserID)
			if err != nil {
				continue
			}
			hub.Push(uid, ws.Event{Type: m.Type, Payload: m.Payload})
		}
	}
}
