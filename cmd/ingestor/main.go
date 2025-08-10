package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/LokeshBoran/ingestion-service/internal/api"
	"github.com/LokeshBoran/ingestion-service/internal/auth"
	"github.com/LokeshBoran/ingestion-service/internal/config"
	"github.com/LokeshBoran/ingestion-service/internal/httpclient"
	"github.com/LokeshBoran/ingestion-service/internal/metrics"
	"github.com/LokeshBoran/ingestion-service/internal/storage"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	metrics.Init()

	httpc := httpclient.New(cfg.HTTPClient)

	var store storage.Storage
	switch cfg.Storage.Mode {
	case "s3":
		store = storage.NewS3Storage(cfg.S3, logger)
	default:
		store = storage.NewLocalJSONStorage(cfg.Local.JSONPath, logger)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go startIngestion(ctx, cfg, httpc, store, logger)

	jwtAuth := &auth.JWTAuth{Secret: cfg.Auth.JWTSecret}
	router := api.NewRouter(store, jwtAuth)
	srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.HTTP.Port), Handler: router}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("API server failed", zap.Error(err))
		}
	}()

	<-ctx.Done()
	logger.Info("Shutting down service...")

	time.Sleep(2 * time.Second)
}
