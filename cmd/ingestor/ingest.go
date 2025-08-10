package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/LokeshBoran/ingestion-service/internal/config"
	"github.com/LokeshBoran/ingestion-service/internal/httpclient"
	"github.com/LokeshBoran/ingestion-service/internal/metrics"
	"github.com/LokeshBoran/ingestion-service/internal/storage"
	"github.com/LokeshBoran/ingestion-service/internal/transform"
	"go.uber.org/zap"
)

// startIngestion starts a ticker to fetch, transform, and save data periodically.
func startIngestion(ctx context.Context, cfg *config.Config, httpc *httpclient.Client, store storage.Storage, logger *zap.Logger) {
	ticker := time.NewTicker(cfg.FlushInterval)
	defer ticker.Stop()
	source := "placeholder_api"
	url := "https://jsonplaceholder.typicode.com/posts"

	for {
		select {
		case <-ctx.Done():
			logger.Info("Ingestion loop exiting")
			return
		case <-ticker.C:
			logger.Info("Starting ingestion cycle")

			// Fetch data
			data, err := httpc.Get(ctx, url)
			if err != nil {
				logger.Error("HTTP fetch failed", zap.Error(err))
				continue
			}

			// Parse JSON
			var posts []transform.Post
			if err := json.Unmarshal(data, &posts); err != nil {
				logger.Error("JSON unmarshal failed", zap.Error(err))
				continue
			}

			// Transform
			records := transform.TransformPosts(posts, source)

			// Persist
			failed, err := store.Save(ctx, transform.ToRecordMap(records))
			if err != nil {
				logger.Error("Store.Save encountered errors", zap.Error(err), zap.Int("failed_count", len(failed)))
			}

			// Metrics
			for _, rec := range records {
				metrics.IngestedCounter.WithLabelValues(rec.Source).Inc()
			}

			logger.Info("Ingestion cycle complete", zap.Int("records", len(records)))
		}
	}
}
