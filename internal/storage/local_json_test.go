package storage_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/LokeshBoran/ingestion-service/internal/storage"
	"go.uber.org/zap"
)

func TestLocalJSONStorage_Save(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "logs*.json")
	if err != nil {
		t.Fatal(err)
	}
	path := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(path)

	logger, _ := zap.NewNop()
	store := storage.NewLocalJSONStorage(path, logger)
	records := []storage.Record{{"foo": "bar"}}

	failed, err := store.Save(context.Background(), records)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(failed) != 0 {
		t.Errorf("expected no failed records, got %d", len(failed))
	}

	// verify file content
	data, _ := os.ReadFile(path)
	var decoded []map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded[0]["foo"] != "bar" {
		t.Errorf("unexpected content: %+v", decoded)
	}
}

func TestLocalJSONStorage_SaveAndReadAll(t *testing.T) {
	dir := t.TempDir()
	logger := zap.NewNop()
	store := storage.NewLocalJSONStorage(dir, logger)

	records := []storage.Record{
		{"foo": "bar"},
		{"baz": "qux"},
	}
	_, err := store.Save(context.Background(), records)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Save another batch
	_, err = store.Save(context.Background(), []storage.Record{{"hello": "world"}})
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	all, err := store.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("expected 3 records, got %d", len(all))
	}
}
