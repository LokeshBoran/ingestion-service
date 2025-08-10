package transform_test

import (
    "testing"
    "time"

    "github.com/yourusername/ingestor/internal/transform"
)

func TestToRecordMap(t *testing.T) {
    now := time.Now().UTC()
    records := []transform.Record{
        {Post: transform.Post{UserID: 1, ID: 2, Title: "t", Body: "b"}, IngestedAt: now, Source: "src"},
    }
    maps := transform.ToRecordMap(records)
    if len(maps) != 1 {
        t.Fatalf("expected 1 map, got %d", len(maps))
    }
    m := maps[0]
    if m["post"] == nil || m["ingested_at"] == nil || m["source"] != "src" {
        t.Errorf("unexpected map content: %v", m)
    }
}