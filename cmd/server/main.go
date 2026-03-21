package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/org/athlon/internal/config"
	"github.com/org/athlon/internal/drive"
	"github.com/org/athlon/internal/handler"
	"github.com/org/athlon/internal/middleware"
	"github.com/org/athlon/internal/repository"
	"github.com/org/athlon/internal/service"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	slog.Info("starting server", "port", cfg.Port, "env", cfg.Env)

	ctx := context.Background()

	// Run migrations
	if err := config.RunMigrations(cfg.DatabaseURL, cfg.Env); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	// Create DB pool
	pool, err := config.NewPool(ctx, cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Initialize Firebase Auth client
	authClient, err := config.NewFirebaseApp(ctx, cfg.FirebaseProjectID)
	if err != nil {
		slog.Error("failed to initialize Firebase", "error", err)
		os.Exit(1)
	}

	// Repositories
	fsRepo := repository.NewFundingSourceRepository(pool)
	projRepo := repository.NewProjectRepository(pool)
	sportRepo := repository.NewSportRepository(pool)
	athleteRepo := repository.NewAthleteRepository(pool)
	eventRepo := repository.NewEventRepository(pool)
	mediaRepo := repository.NewMediaRepository(pool)

	// Initialize Google Drive Client
	driveClient, err := drive.NewClient(ctx)
	if err != nil {
		slog.Warn("failed to initialize Google Drive client; Drive features will be unavailable", "error", err)
	}

	// Services
	fsSvc := service.NewFundingSourceService(fsRepo)
	projSvc := service.NewProjectService(projRepo)
	sportSvc := service.NewSportService(sportRepo)
	athleteSvc := service.NewAthleteService(athleteRepo)
	eventSvc := service.NewEventService(eventRepo)
	mediaSvc := service.NewMediaService(mediaRepo, projRepo, driveClient)

	// Router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(middleware.RequestSizeLimit)
	r.Use(middleware.CORS(cfg))

	// Public routes
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"env":    cfg.Env,
		})
	})

	// Protected API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.Authenticate(authClient))

		r.Mount("/funding-sources", handler.NewFundingSourceHandler(fsSvc).Router())
		r.Mount("/projects", handler.NewProjectHandler(projSvc).Router())
		r.Mount("/sports", handler.NewSportHandler(sportSvc).Router())
		r.Mount("/athletes", handler.NewAthleteHandler(athleteSvc).Router())
		r.Mount("/events", handler.NewEventHandler(eventSvc).Router())
		r.Mount("/media", handler.NewMediaHandler(mediaSvc).Router())
	})

	// HTTP server with graceful shutdown
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	slog.Info("shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped")
}
