package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"

	"github.com/go-chi/cors"
	"github.com/space-aditya/go_todo/internal"

	"github.com/space-aditya/go_todo/internal/handler"
	"github.com/space-aditya/go_todo/internal/middleware"
	"github.com/space-aditya/go_todo/internal/store"
	"go.uber.org/zap"
)

func handlerToFunc(h http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
	}
}

func main() {
	// Initialize Zap logger based on environment
	var logger *zap.Logger
	if getEnv("APP_ENV", "") == "development" {
		logger = zap.Must(zap.NewDevelopment())
	} else {
		logger = zap.Must(zap.NewProduction())
	}
	defer logger.Sync()
	sugar := logger.Sugar()

	addr := getEnv("LISTEN_ADDR", ":3000")
	databaseURL := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/todos?sslmode=disable")

	// Open database connection
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		sugar.Fatalw("failed to open database", "error", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Run migrations
	if err := runMigrations(databaseURL); err != nil {
		sugar.Fatalw("migrations failed", "error", err)
	}

	// Inject the postgres store
	todoStore := store.NewPostgresStore(db)

	// Build handler with sugared logger
	h := handler.New(todoStore, sugar)

	// Create router
	r := chi.NewRouter()

	// ── CORS middleware ──────────────────────────────
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"}, // add more if needed
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // preflight cache duration
	}))

	// Middleware stack
	r.Use(chimw.RealIP)
	r.Use(chimw.RequestID)
	// Custom request logger using Zap
	r.Use(middleware.ZapRequestLogger(sugar))
	// Recovery that logs with Zap
	r.Use(middleware.ZapRecovery(sugar))
	r.Use(chimw.Timeout(30 * time.Second))

	h.RegisterRoutes(r)

	r.NotFound(handlerToFunc(internal.FrontendHandler()))

	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful start/stop
	go func() {
		sugar.Infow("server starting", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			sugar.Fatalw("server failed", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	sugar.Infow("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		sugar.Errorw("forced shutdown", "error", err)
	}
	sugar.Infow("server exited gracefully")
}

func runMigrations(databaseURL string) error {
	m, err := migrate.New("file://migrations", databaseURL)
	if err != nil {
		return fmt.Errorf("migrate setup: %w", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
