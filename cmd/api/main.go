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

	"github.com/wishlist/api/internal/apidocs"
	"github.com/wishlist/api/internal/config"
	"github.com/wishlist/api/internal/handler"
	"github.com/wishlist/api/internal/repository"
	"github.com/wishlist/api/internal/service"
	"github.com/wishlist/api/internal/token"
	"github.com/wishlist/api/internal/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	// --- config + logger ---
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	setupLogger(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// --- migrations ---
	slog.Info("applying migrations")
	if err := repository.Migrate(cfg.DSN()); err != nil {
		return err
	}

	// --- db pool ---
	pool, err := repository.NewPool(ctx, cfg.DSN())
	if err != nil {
		return err
	}
	defer pool.Close()

	// --- wiring ---
	userRepo := repository.NewUserRepository(pool)
	wishlistRepo := repository.NewWishlistRepository(pool)
	itemRepo := repository.NewItemRepository(pool)

	tokenMgr := token.NewManager(cfg.JWTSecret, cfg.JWTTTL)
	authSvc := service.NewAuthService(userRepo, tokenMgr)
	wishlistSvc := service.NewWishlistService(wishlistRepo, itemRepo)
	publicSvc := service.NewPublicService(wishlistRepo, itemRepo)

	router := (&handler.Router{
		Auth:     handler.NewAuthHandler(authSvc),
		Wishlist: handler.NewWishlistHandler(wishlistSvc, cfg.PublicBaseURL),
		Public:   handler.NewPublicHandler(publicSvc),
		Token:    tokenMgr,
		WebFS:    web.FS(),
		OpenAPI:  apidocs.OpenAPI(),
	}).Build()

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      router,
		ReadTimeout:  cfg.HTTPReadTimeout,
		WriteTimeout: cfg.HTTPWriteTimeout,
		IdleTimeout:  60 * time.Second,
	}

	// --- start ---
	errCh := make(chan error, 1)
	go func() {
		slog.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// --- wait for signal or server error ---
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("shutdown signal received, draining")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTPShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "err", err)
		return err
	}
	slog.Info("bye")
	return nil
}

func setupLogger(level string) {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})))
}
