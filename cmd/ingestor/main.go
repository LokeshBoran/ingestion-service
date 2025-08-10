package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/LokeshBoran/ingestion-service/internal/api"
	"github.com/LokeshBoran/ingestion-service/internal/auth"
	"github.com/LokeshBoran/ingestion-service/internal/config"
	"github.com/LokeshBoran/ingestion-service/internal/httpclient"
	"github.com/LokeshBoran/ingestion-service/internal/metrics"
	"github.com/LokeshBoran/ingestion-service/internal/storage"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	_ = godotenv.Load() // loads .env file if present

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	if cfg.Storage.Mode == "s3" && cfg.S3.Bucket == "" {
		panic("S3_BUCKET is required in s3 mode")
	}

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	metrics.Init()

	httpc := httpclient.New(httpclient.Config{
		MaxRetries:    cfg.HTTPClient.MaxRetries,
		BackoffFactor: cfg.HTTPClient.BackoffFactor,
		BackoffMax:    cfg.HTTPClient.BackoffMax,
		Timeout:       cfg.HTTPClient.Timeout,
	})

	var store storage.Storage
	var storeReader api.StorageReader
	var checkpointer storage.Checkpointer
	switch cfg.Storage.Mode {
	case "s3":
		s3Store := storage.NewS3Storage(storage.S3Config{
			Bucket: cfg.S3.Bucket,
			Region: cfg.S3.Region,
		}, logger)
		store = s3Store
		storeReader = s3Store
		// For S3, you may want to store checkpoint elsewhere
		checkpointer = storage.NewFileCheckpointer("/tmp/s3_checkpoint.txt")
	default:
		localStore := storage.NewLocalJSONStorage(cfg.Local.JSONDir, logger)
		store = localStore
		storeReader = localStore
		checkpointPath := filepath.Join(cfg.Local.JSONDir, "checkpoint.txt")
		checkpointer = storage.NewFileCheckpointer(checkpointPath)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go startIngestion(ctx, cfg, httpc, store, logger)

	jwtAuth := &auth.JWTAuth{Secret: cfg.Auth.JWTSecret}
	router := api.NewRouter(storeReader, jwtAuth, checkpointer, cfg.Auth.BasicUser, cfg.Auth.BasicPass)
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
