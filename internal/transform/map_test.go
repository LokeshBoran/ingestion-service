package transform

import (
	"testing"
	"time"
)

func TestToRecordMap(t *testing.T) {
	now := time.Now().UTC()
	records := []Record{
		{Post: Post{ID: 1, Title: "foo"}, Source: "test", IngestedAt: now},
	}
	maps := ToRecordMap(records)
	if len(maps) != 1 {
		t.Fatalf("expected 1, got %d", len(maps))
	}
	post, ok := maps[0]["post"].(Post)
	if !ok {
		t.Fatalf("expected post to be of type Post, got %T", maps[0]["post"])
	}
	if post.ID != 1 {
		t.Errorf("expected post ID 1, got %v", post.ID)
	}
	if maps[0]["source"] != "test" {
		t.Errorf("expected source 'test', got %v", maps[0]["source"])
	}
	if maps[0]["ingested_at"] != now.Format("2006-01-02T15:04:05Z07:00") {
		t.Errorf("expected ingested_at %v, got %v", now.Format("2006-01-02T15:04:05Z07:00"), maps[0]["ingested_at"])
	}
}

// Additional edge case: empty input
func TestToRecordMap_Empty(t *testing.T) {
	maps := ToRecordMap([]Record{})
	if len(maps) != 0 {
		t.Errorf("expected 0, got %d", len(maps))
	}
}

// Additional edge case: multiple records
func TestToRecordMap_Multiple(t *testing.T) {
	now := time.Now().UTC()
	records := []Record{
		{Post: Post{ID: 1, Title: "foo"}, Source: "test1", IngestedAt: now},
		{Post: Post{ID: 2, Title: "bar"}, Source: "test2", IngestedAt: now},
	}
	maps := ToRecordMap(records)
	if len(maps) != 2 {
		t.Fatalf("expected 2, got %d", len(maps))
	}
	if maps[1]["source"] != "test2" {
		t.Errorf("expected source 'test2', got %v", maps[1]["source"])
	}
}
