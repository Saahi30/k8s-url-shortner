package shortener

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/saahi/url-shortener/internal/model"
)

// MockRepository
type MockRepository struct {
	urls map[string]*model.URL
}

func NewMockRepository() *MockRepository {
	return &MockRepository{urls: make(map[string]*model.URL)}
}

func (m *MockRepository) CreateURL(ctx context.Context, url *model.URL) error {
	if _, exists := m.urls[url.ShortCode]; exists {
		return errors.New("already exists")
	}
	m.urls[url.ShortCode] = url
	return nil
}

func (m *MockRepository) GetURLByShortCode(ctx context.Context, shortCode string) (*model.URL, error) {
	if url, exists := m.urls[shortCode]; exists {
		return url, nil
	}
	return nil, nil
}

func (m *MockRepository) IncrementAccessCount(ctx context.Context, shortCode string) error {
	if url, exists := m.urls[shortCode]; exists {
		url.AccessCount++
		return nil
	}
	return errors.New("not found")
}

// MockCache
type MockCache struct {
	data map[string]string
}

func NewMockCache() *MockCache {
	return &MockCache{data: make(map[string]string)}
}

func (m *MockCache) Set(ctx context.Context, shortCode string, targetURL string, ttl time.Duration) error {
	m.data["short:"+shortCode] = targetURL
	return nil
}

func (m *MockCache) Get(ctx context.Context, shortCode string) (string, error) {
	if val, ok := m.data["short:"+shortCode]; ok {
		return val, nil
	}
	return "", errors.New("not found")
}

func TestShortenURL(t *testing.T) {
	repo := NewMockRepository()
	cache := NewMockCache()
	svc := NewService(repo, cache)

	target := "https://example.com"
	url, err := svc.ShortenURL(context.Background(), target)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if url.ShortCode == "" {
		t.Fatal("Expected short code, got empty string")
	}
	if url.TargetURL != target {
		t.Fatalf("Expected target URL %s, got %s", target, url.TargetURL)
	}

	// Verify it's in repo
	saved, _ := repo.GetURLByShortCode(context.Background(), url.ShortCode)
	if saved == nil {
		t.Fatal("URL not saved in repository")
	}

	// Verify it's in cache
	cached, _ := cache.Get(context.Background(), url.ShortCode)
	if cached != target {
		t.Fatal("URL not saved in cache")
	}
}

func TestResolveURL(t *testing.T) {
	repo := NewMockRepository()
	cache := NewMockCache()
	svc := NewService(repo, cache)

	// Setup
	target := "https://google.com"
	url, _ := svc.ShortenURL(context.Background(), target)
	shortCode := url.ShortCode

	// Test Resolve (Hit Cache)
	resolved, err := svc.ResolveURL(context.Background(), shortCode)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if resolved != target {
		t.Fatalf("Expected %s, got %s", target, resolved)
	}

	// Test Resolve (Cache Miss, DB Hit)
	delete(cache.data, "short:"+shortCode)
	resolved, err = svc.ResolveURL(context.Background(), shortCode)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if resolved != target {
		t.Fatalf("Expected %s, got %s", target, resolved)
	}

	// Verify Cache Repopulated
	cached, _ := cache.Get(context.Background(), shortCode)
	if cached != target {
		t.Fatal("Cache not repopulated after DB hit")
	}
}
