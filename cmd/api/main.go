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

	"besocrates-api/internal/config"
	"besocrates-api/internal/handler"
	"besocrates-api/internal/repository"
	"besocrates-api/internal/service"
	"besocrates-api/seed"
)

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.RandomSecret {
		slog.Warn("TOKEN_SECRET не задан")
	}
	h, err := newHandler(cfg)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() {
		slog.Info("сервер запущен", "addr", cfg.Addr, "data", cfg.DataFile, "static", cfg.StaticDir)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("останавливаюсь")
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

// newHandler собирает приложение
func newHandler(cfg config.Config) (http.Handler, error) {
	repo, err := repository.OpenFile(cfg.DataFile, seed.Quotes)
	if err != nil {
		return nil, err
	}
	return handler.NewRouter(
		service.NewQuoteService(repo),
		service.NewAuthService(service.Credentials{User: cfg.AdminUser, Password: cfg.AdminPass}, cfg.TokenSecret, cfg.TokenTTL),
		handler.Options{StaticDir: cfg.StaticDir, CORSOrigin: cfg.CORSOrigin, TrustProxy: cfg.TrustProxy},
	), nil
}
