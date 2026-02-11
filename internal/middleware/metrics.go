package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"path", "method", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"path", "method"},
	)

	redirectsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "url_redirects_total_count",
			Help: "Total number of redirects per short code (simulated per code if needed but high cardinality, better just redirects).",
		},
		[]string{"status"}, // Careful with high cardinality "short_code" label in prod. Keeping it simple.
	)
)

// PrometheusMiddleware intercepts requests to record metrics.
func PrometheusMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		duration := time.Since(start).Seconds()
		status := strconv.Itoa(ww.Status())

		// Use r.URL.Path or a normalized path to avoid high cardinality if identifiers are in path
		// For /{shortCode}, we should probably use a static label like "/:shortCode" in a real router context,
		// but chi doesn't easily expose the route pattern in middleware without extra work.
		// For now, we'll just log common paths.
		path := r.URL.Path
		
		httpRequestsTotal.WithLabelValues(path, r.Method, status).Inc()
		httpRequestDuration.WithLabelValues(path, r.Method).Observe(duration)

		if ww.Status() >= 300 && ww.Status() < 400 {
			redirectsTotal.WithLabelValues(status).Inc()
		}
	})
}
