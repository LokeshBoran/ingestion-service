package storage_test

import (
	"context"
	"os"
	"testing"

	"github.com/LokeshBoran/ingestion-service/internal/storage"
	"go.uber.org/zap"
)

func TestSQLiteStorage_SaveAndRead(t *testing.T) {
	// Assuming SQLiteStorage implements storage.Storage and storage.StorageReader
	path := "test_ingest.db"
	os.Remove(path)
	defer os.Remove(path)

	logger := zap.NewNop()
	store, err := storage.NewSQLiteStorage(path, logger)
	if err != nil {
		t.Fatalf("failed to create sqlite storage: %v", err)
	}

	recs := []storage.Record{{"foo": "bar"}}
	failed, err := store.Save(context.Background(), recs)
	if err != nil {
		t.Fatalf("save error: %v", err)
	}
	if len(failed) != 0 {
		t.Errorf("unexpected failed: %v", failed)
	}

	reader, ok := store.(storage.StorageReader)
	if !ok {
		t.Fatal("store does not implement StorageReader")
	}
	got, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("read error: %v", err)
	}
	if len(got) != 1 || got[0]["foo"] != "bar" {
		t.Errorf("unexpected read: %v", got)
	}
}
