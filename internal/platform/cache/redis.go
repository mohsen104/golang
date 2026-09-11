// Package cache provides a Redis client with context-aware helpers shared
// across the application (caching, rate limiting, etc.).
package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yourorg/my-golang/internal/platform/config"
)

// Cache wraps a Redis client.
type Cache struct {
	client *redis.Client
}

// NewCache creates and validates a new Redis client from the given
// configuration. It pings Redis before returning so startup fails fast if
// Redis is unreachable.
func NewCache(ctx context.Context, cfg config.RedisConfig) (*Cache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("cache: failed to ping redis: %w", err)
	}

	return &Cache{client: client}, nil
}

// Client exposes the underlying Redis client for advanced use cases
// (e.g. feature-specific commands not wrapped by this package).
func (c *Cache) Client() *redis.Client {
	return c.client
}

// Get retrieves a string value by key. It returns redis.Nil (wrapped) if
// the key does not exist; callers should check errors.Is(err, redis.Nil).
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

// Set stores a string value with an optional expiration (0 means no
// expiration).
func (c *Cache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.client.Set(ctx, key, value, ttl).Err()
}

// Del removes one or more keys.
func (c *Cache) Del(ctx context.Context, keys ...string) error {
	return c.client.Del(ctx, keys...).Err()
}

// Incr atomically increments the integer value stored at key, returning the
// value after the increment. Commonly used for rate limiting counters.
func (c *Cache) Incr(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, key).Result()
}

// Expire sets a TTL on an existing key.
func (c *Cache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return c.client.Expire(ctx, key, ttl).Err()
}

// HealthCheck reports whether Redis is reachable.
func (c *Cache) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return c.client.Ping(ctx).Err()
}

// Close gracefully closes the Redis client.
func (c *Cache) Close() error {
	return c.client.Close()
}
