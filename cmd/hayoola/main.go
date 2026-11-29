package main

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"hayoola/internal/api"
	"hayoola/internal/config"
	"hayoola/internal/database"
	"hayoola/internal/knowledge"
	"hayoola/internal/models"
	"hayoola/internal/services"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if e := run(logger); e != nil {
		logger.Error("server stopped", "error", e)
		os.Exit(1)
	}
}
func run(logger *slog.Logger) error {
	cfg, e := config.Load()
	if e != nil {
		return e
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	poolCfg, e := pgxpool.ParseConfig(cfg.DatabaseURL)
	if e != nil {
		return e
	}
	poolCfg.MaxConns = cfg.MaxConnections
	poolCfg.MinConns = 0
	poolCfg.MaxConnIdleTime = 5 * time.Minute
	pool, e := pgxpool.NewWithConfig(ctx, poolCfg)
	if e != nil {
		return e
	}
	defer pool.Close()
	pingCtx, c := context.WithTimeout(ctx, 10*time.Second)
	defer c()
	if e = pool.Ping(pingCtx); e != nil {
		return e
	}
	if e = database.Migrate(cfg.DatabaseURL, "migrations/go"); e != nil {
		return e
	}
	provider := models.NewOllama(cfg.OllamaURL, cfg.ChatModel, cfg.EmbeddingModel, cfg.RequestTimeout)
	svc := &services.Service{Repo: &knowledge.Repository{Pool: pool}, Provider: provider, Config: cfg}
	srv := &http.Server{Addr: cfg.HTTPAddress, Handler: (&api.Handler{Service: svc, Logger: logger}).Routes(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	logger.Info("Hayoola listening", "address", cfg.HTTPAddress)
	e = srv.ListenAndServe()
	if errors.Is(e, http.ErrServerClosed) {
		return nil
	}
	return e
}
