package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache implementation.
type RedisCache struct {
	client *redis.Client
}

// NewRedisCache creates a new Redis cache.
func NewRedisCache(addr, password string) *RedisCache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password, // no password set
		DB:       0,        // use default DB
	})

	return &RedisCache{client: rdb}
}

// Set stores a URL mapping in the cache with a TTL.
func (c *RedisCache) Set(ctx context.Context, shortCode string, targetURL string, ttl time.Duration) error {
	err := c.client.Set(ctx, "short:"+shortCode, targetURL, ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}
	return nil
}

// Get retrieves a URL mapping from the cache.
func (c *RedisCache) Get(ctx context.Context, shortCode string) (string, error) {
	val, err := c.client.Get(ctx, "short:"+shortCode).Result()
	if err == redis.Nil {
		return "", nil // cache miss, specific handling if desired, currently returning empty string
	} else if err != nil {
		return "", fmt.Errorf("failed to get from cache: %w", err)
	}
	return val, nil
}

// Close closes the Redis connection.
func (c *RedisCache) Close() error {
	return c.client.Close()
}
