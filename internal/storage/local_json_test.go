package storage_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/LokeshBoran/ingestion-service/internal/storage"
	"go.uber.org/zap"
)

func TestLocalJSONStorage_Save(t *testing.T) {
	logger := zap.NewNop()
	dir := t.TempDir()
	store := storage.NewLocalJSONStorage(dir, logger)
	records := []storage.Record{{"foo": "bar"}}

	failed, err := store.Save(context.Background(), records)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(failed) != 0 {
		t.Errorf("expected no failed records, got %d", len(failed))
	}

	// verify file content
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("failed to read dir: %v", err)
	}
	if len(files) == 0 {
		t.Fatalf("no files found in dir")
	}
	var found bool
	for _, file := range files {
		if filepath.Ext(file.Name()) == ".json" {
			fpath := filepath.Join(dir, file.Name())
			f, err := os.Open(fpath)
			if err != nil {
				t.Fatalf("failed to open file: %v", err)
			}
			defer f.Close()
			dec := json.NewDecoder(f)
			for dec.More() {
				var decoded map[string]interface{}
				if err := dec.Decode(&decoded); err != nil {
					t.Fatalf("unmarshal failed: %v", err)
				}
				if decoded["foo"] != "bar" {
					t.Errorf("unexpected content: %+v", decoded)
				}
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("no json records found")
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

func TestLocalJSONStorage_Save_Error(t *testing.T) {
	logger := zap.NewNop()
	store := storage.NewLocalJSONStorage("/root/forbidden", logger)
	_, err := store.Save(context.Background(), []storage.Record{{"foo": "bar"}})
	if err == nil {
		t.Error("expected error for unwritable dir")
	}
}
