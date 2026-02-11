package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saahi/url-shortener/internal/model"
)

// Repository implements storage.Repository using Postgres.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a new Postgres repository.
func NewRepository(ctx context.Context, dbURL string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Ping to verify connection
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return &Repository{pool: pool}, nil
}

// Close closes the database connection pool.
func (r *Repository) Close() {
	r.pool.Close()
}

// CreateURL stores a new URL mapping.
func (r *Repository) CreateURL(ctx context.Context, url *model.URL) error {
	query := `
		INSERT INTO urls (short_code, target_url, created_at, access_count)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	err := r.pool.QueryRow(ctx, query, url.ShortCode, url.TargetURL, time.Now(), 0).Scan(&url.ID)
	if err != nil {
		return fmt.Errorf("failed to create url: %w", err)
	}
	return nil
}

// GetURLByShortCode retrieves a URL by its short code.
func (r *Repository) GetURLByShortCode(ctx context.Context, shortCode string) (*model.URL, error) {
	query := `
		SELECT id, short_code, target_url, created_at, access_count, last_accessed_at
		FROM urls
		WHERE short_code = $1
	`
	var url model.URL
	err := r.pool.QueryRow(ctx, query, shortCode).Scan(
		&url.ID,
		&url.ShortCode,
		&url.TargetURL,
		&url.CreatedAt,
		&url.AccessCount,
		&url.LastAccessedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Return nil if not found
		}
		return nil, fmt.Errorf("failed to get url: %w", err)
	}
	return &url, nil
}

// IncrementAccessCount increments the access count and updates the last accessed time for a URL.
func (r *Repository) IncrementAccessCount(ctx context.Context, shortCode string) error {
	query := `
		UPDATE urls
		SET access_count = access_count + 1, last_accessed_at = $1
		WHERE short_code = $2
	`
	_, err := r.pool.Exec(ctx, query, time.Now(), shortCode)
	if err != nil {
		return fmt.Errorf("failed to increment access count: %w", err)
	}
	return nil
}
