package transform

import "github.com/yourusername/ingestor/internal/storage"

// ToRecordMap converts []Record to []storage.Record (map)
func ToRecordMap(records []Record) []storage.Record {
    out := make([]storage.Record, len(records))
    for i, r := range records {
        m := storage.Record{
            "post":        r.Post,
            "ingested_at": r.IngestedAt,
            "source":      r.Source,
        }
        out[i] = m
    }
    return out
}