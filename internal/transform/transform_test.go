package transform_test

import (
	"testing"
	"time"

	"github.com/LokeshBoran/ingestion-service/internal/transform"
)

func TestTransformPosts(t *testing.T) {
	posts := []transform.Post{
		{UserID: 1, ID: 10, Title: "foo", Body: "bar"},
	}
	source := "placeholder_api"
	records := transform.TransformPosts(posts, source)

	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	rec := records[0]
	if rec.Post.ID != 10 || rec.Post.UserID != 1 {
		t.Errorf("post data mismatch: %+v", rec.Post)
	}
	if rec.Source != source {
		t.Errorf("expected source %s, got %s", source, rec.Source)
	}
	if time.Since(rec.IngestedAt) > time.Second {
		t.Errorf("ingested_at not set correctly: %v", rec.IngestedAt)
	}
}

func TestTransformPosts_EmptyInput(t *testing.T) {
	records := transform.TransformPosts([]transform.Post{}, "src")
	if len(records) != 0 {
		t.Errorf("expected 0 records, got %d", len(records))
	}
}

func TestTransformPosts_Multiple(t *testing.T) {
	posts := []transform.Post{
		{UserID: 1, ID: 1, Title: "a", Body: "b"},
		{UserID: 2, ID: 2, Title: "c", Body: "d"},
	}
	source := "src"
	records := transform.TransformPosts(posts, source)
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}
	if records[0].Post.ID != 1 || records[1].Post.ID != 2 {
		t.Errorf("unexpected post IDs: %+v", records)
	}
	if records[0].Source != source || records[1].Source != source {
		t.Errorf("unexpected source: %+v", records)
	}
	if records[0].IngestedAt.IsZero() || records[1].IngestedAt.IsZero() {
		t.Errorf("ingested_at not set")
	}
}

func TestTransformPosts_IngestedAtIsUTC(t *testing.T) {
	posts := []transform.Post{{UserID: 1, ID: 1, Title: "foo", Body: "bar"}}
	records := transform.TransformPosts(posts, "src")
	if !records[0].IngestedAt.Equal(records[0].IngestedAt.UTC()) {
		t.Errorf("ingested_at should be UTC, got %v", records[0].IngestedAt)
	}
}
