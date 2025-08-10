package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/LokeshBoran/ingestion-service/internal/config"
	"github.com/LokeshBoran/ingestion-service/internal/storage"
	"github.com/LokeshBoran/ingestion-service/internal/transform"
	"go.uber.org/zap"
)

// --- Fakes for all error/success branches ---

type fakeStore struct {
	storage.Storage
	saveErr      error
	failedReturn []storage.Record
}

func (f *fakeStore) Save(ctx context.Context, records []storage.Record) ([]storage.Record, error) {
	return f.failedReturn, f.saveErr
}

type fakeClient struct {
	data []byte
	err  error
}

func (f *fakeClient) Get(ctx context.Context, url string) ([]byte, error) {
	return f.data, f.err
}

func TestStartIngestion_Cancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg := &config.Config{FlushInterval: 1 * time.Millisecond}
	cfg.Local.JSONDir = t.TempDir()
	httpc := &fakeClient{}
	store := &fakeStore{}
	logger := zap.NewNop()
	startIngestion(ctx, cfg, httpc, store, logger)
}

func TestStartIngestion_HTTPError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	cfg := &config.Config{FlushInterval: 1 * time.Millisecond}
	cfg.Local.JSONDir = t.TempDir()
	httpc := &fakeClient{err: errors.New("http fail")}
	store := &fakeStore{}
	logger := zap.NewNop()
	go startIngestion(ctx, cfg, httpc, store, logger)
	time.Sleep(10 * time.Millisecond)
}

func TestStartIngestion_JSONError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	cfg := &config.Config{FlushInterval: 1 * time.Millisecond}
	cfg.Local.JSONDir = t.TempDir()
	httpc := &fakeClient{data: []byte("not json")}
	store := &fakeStore{}
	logger := zap.NewNop()
	go startIngestion(ctx, cfg, httpc, store, logger)
	time.Sleep(10 * time.Millisecond)
}

func TestStartIngestion_SaveError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	cfg := &config.Config{FlushInterval: 1 * time.Millisecond}
	cfg.Local.JSONDir = t.TempDir()
	posts := []transform.Post{{ID: 1, Title: "foo", Body: "bar", UserID: 1}}
	data, _ := json.Marshal(posts)
	httpc := &fakeClient{data: data}
	store := &fakeStore{saveErr: errors.New("save fail")}
	logger := zap.NewNop()
	go startIngestion(ctx, cfg, httpc, store, logger)
	time.Sleep(10 * time.Millisecond)
}

func TestStartIngestion_SavePartialFail(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	cfg := &config.Config{FlushInterval: 1 * time.Millisecond}
	cfg.Local.JSONDir = t.TempDir()
	posts := []transform.Post{{ID: 1, Title: "foo", Body: "bar", UserID: 1}}
	data, _ := json.Marshal(posts)
	httpc := &fakeClient{data: data}
	store := &fakeStore{failedReturn: []storage.Record{{"fail": true}}}
	logger := zap.NewNop()
	go startIngestion(ctx, cfg, httpc, store, logger)
	time.Sleep(10 * time.Millisecond)
}

func TestStartIngestion_EmptyData(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	cfg := &config.Config{FlushInterval: 1 * time.Millisecond}
	cfg.Local.JSONDir = t.TempDir()
	httpc := &fakeClient{data: []byte("[]")}
	store := &fakeStore{}
	logger := zap.NewNop()
	go startIngestion(ctx, cfg, httpc, store, logger)
	time.Sleep(10 * time.Millisecond)
}

func TestStartIngestion_Success(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	cfg := &config.Config{FlushInterval: 1 * time.Millisecond}
	cfg.Local.JSONDir = t.TempDir()
	posts := []transform.Post{{ID: 1, Title: "foo", Body: "bar", UserID: 1}}
	data, _ := json.Marshal(posts)
	httpc := &fakeClient{data: data}
	store := &fakeStore{}
	logger := zap.NewNop()
	go startIngestion(ctx, cfg, httpc, store, logger)
	time.Sleep(10 * time.Millisecond)
}
