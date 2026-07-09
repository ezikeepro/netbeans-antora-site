// Package queue wraps RabbitMQ for asynchronous notification dispatch. The API
// publishes notification jobs; the worker consumes and delivers them across
// channels (in-app, Telegram, email, push).
package queue

import (
	"context"
	"encoding/json"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ExchangeName is the topic exchange all notification jobs flow through.
const (
	ExchangeName      = "crm.notifications"
	NotificationQueue = "crm.notifications.dispatch"
	RoutingKey        = "notification.dispatch"
)

// NotificationJob is the payload published for the worker to deliver.
type NotificationJob struct {
	UserID   string            `json:"user_id"`
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Body     string            `json:"body"`
	Link     string            `json:"link,omitempty"`
	Channels []string          `json:"channels"`
	Meta     map[string]string `json:"meta,omitempty"`
}

// Queue owns a connection and channel to RabbitMQ.
type Queue struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

// Connect dials RabbitMQ (retrying), declares the exchange and queue, and binds
// them so both publisher and consumer share the same topology.
func Connect(url string) (*Queue, error) {
	var conn *amqp.Connection
	var err error
	for i := 0; i < 30; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}
	if err := ch.ExchangeDeclare(ExchangeName, "topic", true, false, false, false, nil); err != nil {
		conn.Close()
		return nil, err
	}
	if _, err := ch.QueueDeclare(NotificationQueue, true, false, false, false, nil); err != nil {
		conn.Close()
		return nil, err
	}
	if err := ch.QueueBind(NotificationQueue, RoutingKey, ExchangeName, false, nil); err != nil {
		conn.Close()
		return nil, err
	}
	return &Queue{conn: conn, ch: ch}, nil
}

// Publish enqueues a notification job.
func (q *Queue) Publish(ctx context.Context, job NotificationJob) error {
	body, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.ch.PublishWithContext(ctx, ExchangeName, RoutingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
	})
}

// Consume registers a handler for notification jobs and blocks until ctx ends.
func (q *Queue) Consume(ctx context.Context, handler func(context.Context, NotificationJob) error) error {
	if err := q.ch.Qos(10, 0, false); err != nil {
		return err
	}
	deliveries, err := q.ch.Consume(NotificationQueue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d, ok := <-deliveries:
			if !ok {
				return nil
			}
			var job NotificationJob
			if err := json.Unmarshal(d.Body, &job); err != nil {
				_ = d.Nack(false, false) // malformed: drop
				continue
			}
			if err := handler(ctx, job); err != nil {
				_ = d.Nack(false, true) // transient: requeue
				continue
			}
			_ = d.Ack(false)
		}
	}
}

// Close tears down channel and connection.
func (q *Queue) Close() {
	if q.ch != nil {
		_ = q.ch.Close()
	}
	if q.conn != nil {
		_ = q.conn.Close()
	}
}
