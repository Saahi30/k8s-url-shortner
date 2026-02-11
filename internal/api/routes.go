package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	customMiddleware "github.com/saahi/url-shortener/internal/middleware"
)

// NewRouter configures the API router.
func NewRouter(h *Handler) *chi.Mux {
	r := chi.NewRouter()

	// Default middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	
	// Custom Prometheus Middleware
	r.Use(customMiddleware.PrometheusMiddleware)

	// API Routes
	r.Post("/shorten", h.ShortenURL)
	r.Get("/{shortCode}", h.ResolveURL)
	
	// Metrics endpoint
	r.Handle("/metrics", promhttp.Handler())
	
	// Health check
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	return r
}

import "net/http"
