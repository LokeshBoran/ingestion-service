package transform_test

import (
    "testing"
    "time"

    "github.com/yourusername/ingestor/internal/transform"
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