package storage_test

import (
    "context"
    "os"
    "testing"

    "github.com/yourusername/ingestor/internal/storage"
    "go.uber.org/zap"
    "github.com/stretchr/testify/assert"
)

func TestSQLiteStorage_SaveAndRead(t *testing.T) {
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

    got, err := store.ReadAll()
    if err != nil {
        t.Fatalf("read error: %v", err)
    }
    if len(got) != 1 || got[0]["foo"] != "bar" {
        t.Errorf("unexpected read: %v", got)
    }
}