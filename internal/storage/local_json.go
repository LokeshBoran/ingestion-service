package storage

import (
	"context"
	"encoding/json"
	"os"
	"sync"

	"go.uber.org/zap"
)

// LocalJSONStorage writes records to a local JSON file (append-only)
type LocalJSONStorage struct {
	path   string
	logger *zap.Logger
	mu     sync.Mutex
}

// NewLocalJSONStorage constructs a LocalJSONStorage
func NewLocalJSONStorage(path string, logger *zap.Logger) Storage {
	return &LocalJSONStorage{path: path, logger: logger}
}

// Save persists records to the local JSON file
func (s *LocalJSONStorage) Save(ctx context.Context, records []Record) ([]Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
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

// ReadAll reads all records from the local JSON file
func (s *LocalJSONStorage) ReadAll() ([]map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.Open(s.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var results []map[string]interface{}
	dec := json.NewDecoder(f)
	for {
		var m map[string]interface{}
		if err := dec.Decode(&m); err != nil {
			if err.Error() == "EOF" {
				break
			}
			return results, err
		}
		results = append(results, m)
	}
	return results, nil
}
