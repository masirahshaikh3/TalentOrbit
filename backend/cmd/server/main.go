// Command server runs the TalentOrbit REST API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/config"
	"talentorbit/backend/internal/cvfiles"
	"talentorbit/backend/internal/migrate"
	"talentorbit/backend/internal/server"
	"talentorbit/backend/internal/store"
)

// version is stamped at build time:
//
//	go build -ldflags "-X main.version=v0.1.0" ./backend/cmd/server
var version = "dev"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ----------------------------------------------------------- database ---
	db, err := store.New(ctx, cfg.StoreConfig())
	if err != nil {
		logger.Error("database connection failed",
			slog.String("error", err.Error()),
			slog.String("hint", "start PostgreSQL and check DATABASE_URL"))
		os.Exit(1)
	}
	defer db.Close()

	if cfg.AutoMigrate {
		applied, err := migrate.New(db.Pool(), cfg.MigrationsDir).Up(ctx)
		if err != nil {
			logger.Error("database migration failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
		if len(applied) > 0 {
			logger.Info("database migrations applied", slog.Any("versions", applied))
		}
	}

	// ------------------------------------------------------- authentication --
	tokens := auth.NewManager(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)

	// ------------------------------------------------------------- uploads --
	files, err := cvfiles.New(cfg.UploadDir)
	if err != nil {
		logger.Error("upload directory unavailable", slog.String("error", err.Error()))
		os.Exit(1)
	}

	handler := server.NewRouter(server.RouterOptions{
		Config:   cfg,
		Logger:   logger,
		Version:  version,
		Store:    db,
		Domain:   db,
		Files:    files,
		Tokens:   tokens,
		Database: db,
	})

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Graceful shutdown: stop accepting connections, drain in-flight requests.
	go func() {
		<-ctx.Done()
		logger.Info("shutdown signal received, draining connections",
			slog.String("addr", cfg.Addr()),
			slog.Duration("timeout", cfg.ShutdownTimeout),
		)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed, forcing close",
				slog.String("error", err.Error()))
			_ = srv.Close()
		}
	}()

	logger.Info("talentorbit-api listening",
		slog.String("addr", cfg.Addr()),
		slog.String("environment", cfg.AppEnv),
		slog.String("version", version),
		slog.Any("cors_origins", cfg.CORSAllowedOrigins),
		slog.Bool("auto_migrate", cfg.AutoMigrate),
		slog.Duration("access_token_ttl", cfg.AccessTokenTTL),
	)

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	logger.Info("server stopped cleanly")
}
