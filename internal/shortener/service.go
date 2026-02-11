package shortener

import (
	"context"

	"github.com/saahi/url-shortener/internal/model"
)

// Service defines the interface for the URL shortening business logic.
type Service interface {
	// ShortenURL generates a short code for a target URL and stores it.
	ShortenURL(ctx context.Context, targetURL string) (*model.URL, error)

	// ResolveURL resolves a short code to the original URL and tracks access.
	ResolveURL(ctx context.Context, shortCode string) (string, error)

    // GetStats retrieves stats for a short code (optional based on requirements, but good to have interface).
    // GetStats(ctx context.Context, shortCode string) (*model.URL, error)
}
