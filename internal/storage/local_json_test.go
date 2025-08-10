package storage_test

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"os"
	"testing"

	"github.com/LokeshBoran/ingestion-service/internal/storage"
	"go.uber.org/zap"
)

func TestLocalJSONStorage_Save(t *testing.T) {
	tmpFile, err := ioutil.TempFile("", "logs*.json")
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
	data, _ := ioutil.ReadFile(path)
	var decoded []map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded[0]["foo"] != "bar" {
		t.Errorf("unexpected content: %+v", decoded)
	}
}
