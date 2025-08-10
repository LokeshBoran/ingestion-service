package storage_test

import (
	"context"
	"os"
	"testing"

	storagepkg "github.com/LokeshBoran/ingestion-service/internal/storage"
	"go.uber.org/zap"
)

func TestSQLiteStorage_SaveAndRead(t *testing.T) {
	// Assuming SQLiteStorage implements storage.Storage and storage.StorageReader
	path := "test_ingest.db"
	os.Remove(path)
	defer os.Remove(path)

	logger := zap.NewNop()
	store, err := storagepkg.NewSQLiteStorage(path, logger)
	if err != nil {
		t.Fatalf("failed to create sqlite storage: %v", err)
	}

	recs := []storagepkg.Record{{
		"post":        "bar",
		"ingested_at": "2025-08-10T19:00:00Z",
		"source":      "test",
	}}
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
	if len(got) != 1 {
		t.Errorf("expected 1 record, got %d", len(got))
	}
	if got[0]["post"] != "bar" {
		t.Errorf("expected post 'bar', got %v", got[0]["post"])
	}
	if got[0]["source"] != "test" {
		t.Errorf("expected source 'test', got %v", got[0]["source"])
	}
	if got[0]["ingested_at"] != "2025-08-10T19:00:00Z" {
		t.Errorf("expected ingested_at '2025-08-10T19:00:00Z', got %v", got[0]["ingested_at"])
	}
}

func TestSQLiteStorage_ReadAll_Empty(t *testing.T) {
	path := "test_ingest_empty.db"
	os.Remove(path)
	defer os.Remove(path)

	logger := zap.NewNop()
	store, err := storagepkg.NewSQLiteStorage(path, logger)
	if err != nil {
		t.Fatalf("failed to create sqlite storage: %v", err)
	}

	got, err := store.ReadAll()
	if err != nil {
		t.Fatalf("read error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected 0 records, got %d", len(got))
	}
}

func TestNewSQLiteStorage_BadPath(t *testing.T) {
	_, err := storagepkg.NewSQLiteStorage("/bad/path/doesnotexist.db", zap.NewNop())
	if err == nil {
		t.Error("expected error for bad path")
	}
}

func TestSQLiteStorage_Save_Error(t *testing.T) {
	_, err := storagepkg.NewSQLiteStorage("/bad/path/doesnotexist.db", zap.NewNop())
	if err == nil {
		t.Error("expected error for bad path")
	}
}

func TestSQLiteStorage_Save_ErrorOnInsert(t *testing.T) {
	path := "test_ingest_bad.db"
	os.Remove(path)
	defer os.Remove(path)

	logger := zap.NewNop()
	store, err := storagepkg.NewSQLiteStorage(path, logger)
	if err != nil {
		t.Fatalf("failed to create sqlite storage: %v", err)
	}

	// Use a value that cannot be marshaled to JSON to force an error
	recs := []storagepkg.Record{{
		"post":        make(chan int), // channels cannot be marshaled
		"ingested_at": "2025-08-10T19:00:00Z",
		"source":      "test",
	}}
	failed, err := store.Save(context.Background(), recs)
	if err == nil && len(failed) == 0 {
		t.Errorf("expected at least one failed record or error, got none")
	}
}
