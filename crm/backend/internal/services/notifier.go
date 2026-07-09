// Package services holds cross-cutting application services that sit above the
// store: notification fan-out and the worker-side delivery dispatcher.
package services

import (
	"context"

	"github.com/google/uuid"

	"github.com/ezikeepro/webcam-crm/backend/internal/queue"
)

// Channel constants mirror the delivery channels in the specification.
const (
	ChannelInApp    = "in_app"
	ChannelTelegram = "telegram"
	ChannelEmail    = "email"
	ChannelPush     = "push"
)

// Notifier publishes notification jobs onto RabbitMQ for the worker to deliver.
type Notifier struct {
	q *queue.Queue
}

// NewNotifier builds a Notifier bound to a queue.
func NewNotifier(q *queue.Queue) *Notifier { return &Notifier{q: q} }

// Notify enqueues a notification for a set of recipients over the given channels.
func (n *Notifier) Notify(ctx context.Context, userIDs []uuid.UUID, typ, title, body, link string, channels ...string) {
	if len(channels) == 0 {
		channels = []string{ChannelInApp, ChannelPush}
	}
	for _, uid := range userIDs {
		_ = n.q.Publish(ctx, queue.NotificationJob{
			UserID:   uid.String(),
			Type:     typ,
			Title:    title,
			Body:     body,
			Link:     link,
			Channels: channels,
		})
	}
}
