package shortener

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"time"

	"github.com/saahi/url-shortener/internal/model"
	"github.com/saahi/url-shortener/internal/storage"
)

// ServiceImpl implements the Service interface.
type ServiceImpl struct {
	repo  storage.Repository
	cache storage.Cache
}

// NewService creates a new Shortener service.
func NewService(repo storage.Repository, cache storage.Cache) *ServiceImpl {
	return &ServiceImpl{
		repo:  repo,
		cache: cache,
	}
}

// ShortenURL generates a short code for a target URL and stores it.
func (s *ServiceImpl) ShortenURL(ctx context.Context, targetURL string) (*model.URL, error) {
	shortCode, err := generateShortCode()
	if err != nil {
		return nil, fmt.Errorf("failed to generate short code: %w", err)
	}

	url := &model.URL{
		ShortCode: shortCode,
		TargetURL: targetURL,
	}

	if err := s.repo.CreateURL(ctx, url); err != nil {
		return nil, fmt.Errorf("failed to store url: %w", err)
	}

	// Cache the new URL immediately for faster subsequent reads
	if s.cache != nil {
		if err := s.cache.Set(ctx, shortCode, targetURL, 24*time.Hour); err != nil {
			log.Printf("Failed to cache new URL: %v", err)
			// Non-critical error, proceed
		}
	}

	return url, nil
}

// ResolveURL resolves a short code to the original URL and tracks access.
func (s *ServiceImpl) ResolveURL(ctx context.Context, shortCode string) (string, error) {
	// 1. Check Cache
	if s.cache != nil {
		val, err := s.cache.Get(ctx, shortCode)
		if err == nil && val != "" {
			// Cache Hit
			// Async update access count to avoid latency
			go func() {
				// Create a new context for the background operation
				ctx := context.Background()
				if err := s.repo.IncrementAccessCount(ctx, shortCode); err != nil {
					log.Printf("Failed to increment access count: %v", err)
				}
			}()
			return val, nil
		}
	}

	// 2. Check Database
	url, err := s.repo.GetURLByShortCode(ctx, shortCode)
	if err != nil {
		return "", fmt.Errorf("failed to get url from repo: %w", err)
	}
	if url == nil {
		return "", fmt.Errorf("url not found")
	}

	// 3. Update Cache (Cache-Aside)
	if s.cache != nil {
		if err := s.cache.Set(ctx, shortCode, url.TargetURL, 24*time.Hour); err != nil {
			log.Printf("Failed to populate cache: %v", err)
		}
	}

	// 4. Update Access Count
	// Since we hit the DB, we might as well do it here or async. 
	// To keep response fast, async is better.
	go func() {
		ctx := context.Background()
		if err := s.repo.IncrementAccessCount(ctx, shortCode); err != nil {
			log.Printf("Failed to increment access count: %v", err)
		}
	}()

	return url.TargetURL, nil
}

// generateShortCode generates a random 6-character string.
func generateShortCode() (string, error) {
	b := make([]byte, 4) // 4 bytes * 8 bits = 32 bits. 0-255 each.
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	// encoding raw bytes to base64url
	return base64.RawURLEncoding.EncodeToString(b), nil
}
