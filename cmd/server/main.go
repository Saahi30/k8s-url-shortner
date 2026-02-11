package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/saahi/url-shortener/internal/api"
	"github.com/saahi/url-shortener/internal/shortener"
	"github.com/saahi/url-shortener/internal/storage"
	"github.com/saahi/url-shortener/internal/storage/postgres"
	"github.com/saahi/url-shortener/internal/storage/redis"
)

func main() {
	// Configuration
	port := getEnv("PORT", "8080")
	dbURL := getEnv("DATABASE_URL", "")
	redisAddr := getEnv("REDIS_ADDR", "")
	redisPassword := getEnv("REDIS_PASSWORD", "")

	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Storage: Postgres
	repo, err := postgres.NewRepository(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer repo.Close()

	// Storage: Redis (Optional)
	var cache storage.Cache
	if redisAddr != "" {
		rCache := redis.NewRedisCache(redisAddr, redisPassword)
		defer rCache.Close()
		cache = rCache
		log.Println("Redis cache enabled")
	} else {
		log.Println("Redis cache disabled")
	}

	// Service
	svc := shortener.NewService(repo, cache)

	// API Handler
	handler := api.NewHandler(svc)
	router := api.NewRouter(handler)

	// Server
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Graceful Shutdown
	go func() {
		log.Printf("Starting server on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
