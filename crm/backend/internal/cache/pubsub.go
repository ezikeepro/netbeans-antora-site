package cache

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// WSChannel is the Redis pub/sub channel used to bridge notifications from the
// worker process to the API process, which owns the live WebSocket hub.
const WSChannel = "crm:ws"

// Publish sends a raw payload on a pub/sub channel.
func (c *Cache) Publish(ctx context.Context, channel string, payload []byte) error {
	return c.rdb.Publish(ctx, channel, payload).Err()
}

// Subscribe returns a pub/sub subscription for a channel. Callers read from
// Channel() and must Close() when done.
func (c *Cache) Subscribe(ctx context.Context, channel string) *redis.PubSub {
	return c.rdb.Subscribe(ctx, channel)
}
