package api

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"
	"github.com/saahi/url-shortener/internal/model"
	"github.com/saahi/url-shortener/internal/shortener"
)

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	svc shortener.Service
}

// NewHandler creates a new Handler.
func NewHandler(svc shortener.Service) *Handler {
	return &Handler{svc: svc}
}

// ShortenURL handles requests to create a short URL.
func (h *Handler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	var req model.CreateURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.TargetURL == "" {
		http.Error(w, "Target URL is required", http.StatusBadRequest)
		return
	}

	// Basic URL validation
	if _, err := url.ParseRequestURI(req.TargetURL); err != nil {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	url, err := h.svc.ShortenURL(r.Context(), req.TargetURL)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Construct full short URL (host from request if possible or configured base)
	// For simplicity, we just return the relative path or construct base if needed.
	// The requirement said "http://short.local/abc123"
	// We'll hardcode the scheme/host for now based on requirement or use request host.
	shortURL := fmt.Sprintf("http://%s/%s", r.Host, url.ShortCode)

	resp := model.CreateURLResponse{
		ShortCode: url.ShortCode,
		ShortURL:  shortURL,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// ResolveURL handles requests to resolve a short URL.
func (h *Handler) ResolveURL(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	if shortCode == "" {
		http.Error(w, "Short code is required", http.StatusBadRequest)
		return
	}

	targetURL, err := h.svc.ResolveURL(r.Context(), shortCode)
	if err != nil {
		// Differentiate not found vs internal error if possible
		// Simplified here
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "not_found"})
		return
	}

	http.Redirect(w, r, targetURL, http.StatusFound)
}

import "fmt"
