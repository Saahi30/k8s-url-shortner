package storage

import (
	"context"

	"github.com/saahi/url-shortener/internal/model"
)

// Repository defines the interface for URL storage.
type Repository interface {
	// CreateURL stores a new URL mapping.
	CreateURL(ctx context.Context, url *model.URL) error

	// GetURLByShortCode retrieves a URL by its short code.
	GetURLByShortCode(ctx context.Context, shortCode string) (*model.URL, error)

	// IncrementAccessCount increments the access count and updates the last accessed time for a URL.
	IncrementAccessCount(ctx context.Context, shortCode string) error
}
