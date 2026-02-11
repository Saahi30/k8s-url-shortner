package model

import "time"

// URL represents a shortened URL.
type URL struct {
	ID            int64     `json:"id"`
	ShortCode     string    `json:"short_code"`
	TargetURL     string    `json:"target_url"`
	CreatedAt     time.Time `json:"created_at"`
	AccessCount   int64     `json:"access_count"`
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty"`
}

// CreateURLRequest is the payload for creating a shortened URL.
type CreateURLRequest struct {
	TargetURL string `json:"target_url"`
}

// CreateURLResponse is the response payload for a created shortened URL.
type CreateURLResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
}
