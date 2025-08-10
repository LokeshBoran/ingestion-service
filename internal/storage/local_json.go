package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"
)

// LocalJSONStorage writes records to a local JSON file (append-only)
type LocalJSONStorage struct {
	dir    string
	logger *zap.Logger
	mu     sync.Mutex
}

// NewLocalJSONStorage constructs a LocalJSONStorage
func NewLocalJSONStorage(dir string, logger *zap.Logger) Storage {
	return &LocalJSONStorage{dir: dir, logger: logger}
}

// Save persists records to a new JSON file in the directory
func (s *LocalJSONStorage) Save(ctx context.Context, records []Record) ([]Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Ensure directory exists
	if err := os.MkdirAll(s.dir, 0755); err != nil {
		return records, err
	}

	filename := fmt.Sprintf("ingest_%d.json", time.Now().UnixNano())
	fullpath := filepath.Join(s.dir, filename)
	f, err := os.Create(fullpath)
	if err != nil {
		return records, err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	for _, r := range records {
		if err := enc.Encode(r); err != nil {
			s.logger.Error("failed to encode record", zap.Error(err))
			return []Record{r}, err
		}
	}
	return nil, nil
}

// ReadAll reads all records from all JSON files in the directory
func (s *LocalJSONStorage) ReadAll() ([]map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var results []map[string]interface{}
	files, err := filepath.Glob(filepath.Join(s.dir, "*.json"))
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		f, err := os.Open(file)
		if err != nil {
			s.logger.Error("failed to open file", zap.String("file", file), zap.Error(err))
			continue
		}
		dec := json.NewDecoder(f)
		for {
			var m map[string]interface{}
			if err := dec.Decode(&m); err != nil {
				if err == io.EOF {
					break
				}
				s.logger.Error("failed to decode record", zap.String("file", file), zap.Error(err))
				break
			}
			results = append(results, m)
		}
		f.Close()
	}
	return results, nil
}
