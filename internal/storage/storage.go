package storage

import (
	"context"
)

// Record represents a generic data record for ingestion
// after transformation (including ingested_at, source)
// we can use `map[string]interface{}` or define a struct

type Record map[string]interface{}

// Storage defines methods to persist records.
// Save returns failed records and/or an error
// so callers can retry only failures

type Storage interface {
	Save(ctx context.Context, records []Record) ([]Record, error)
	ReadAll() ([]map[string]interface{}, error)
}
