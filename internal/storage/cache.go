package storage

import (
	"context"
	"time"
)

// Cache defines the interface for URL caching.
type Cache interface {
	// Set stores a URL mapping in the cache with a TTL.
	Set(ctx context.Context, shortCode string, targetURL string, ttl time.Duration) error

	// Get retrieves a URL mapping from the cache.
	Get(ctx context.Context, shortCode string) (string, error)
}
