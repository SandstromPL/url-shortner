package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"scaleurl/internal/cache"
	"scaleurl/internal/db"
	"scaleurl/internal/handlers"
	"scaleurl/internal/middleware"
)

func main() {
	// Load .env file (only needed for local dev — Railway/Render inject vars directly)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found — using system environment variables")
	}

	// ---- Connect to PostgreSQL ----
	if err := db.Connect(); err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}
	log.Println("✅ Connected to PostgreSQL")

	// ---- Run migrations ----
	if err := db.RunMigrations(); err != nil {
		log.Fatalf("Migrations failed: %v", err)
	}
	log.Println("✅ Migrations applied")

	// ---- Connect to Redis ----
	if err := cache.Connect(); err != nil {
		log.Fatalf("Redis connection failed: %v", err)
	}
	log.Println("✅ Connected to Redis")

	// ---- Start server ----
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           buildRouter(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("🚀 ScaleURL server running on http://localhost:%s", port)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-sigCtx.Done()
	log.Println("Shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	if err := cache.Close(); err != nil {
		log.Printf("Redis close error: %v", err)
	}
	db.Close()

	log.Println("ScaleURL shutdown complete")
}

func buildRouter() http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30 * time.Second))

	r.Get("/health", handlers.Health)
	r.Get("/ready", handlers.Ready)

	r.Post("/auth/register", handlers.Register)
	r.Post("/auth/login", handlers.Login)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Authenticate)

		r.With(middleware.RateLimit).Post("/api/shorten", handlers.Shorten)
		r.Get("/api/links", handlers.ListLinks)
		r.Delete("/api/links/{id}", handlers.DeleteLink)
		r.Get("/api/analytics/{id}", handlers.Analytics)
	})

	r.Get("/{code}", handlers.Redirect)

	return r
}
