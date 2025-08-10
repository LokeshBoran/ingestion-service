package storage

import (
	"os"
	"testing"
)

func TestFileCheckpointer(t *testing.T) {
	path := "test_checkpoint.txt"
	defer os.Remove(path)
	c := NewFileCheckpointer(path)
	err := c.SaveCheckpoint(12345)
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}
	ts, err := c.LoadCheckpoint()
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if ts != 12345 {
		t.Errorf("expected 12345, got %d", ts)
	}
}

func TestFileCheckpointer_LoadCheckpoint_FileNotFound(t *testing.T) {
	c := NewFileCheckpointer("doesnotexist.txt")
	ts, err := c.LoadCheckpoint()
	if err != nil {
		t.Fatalf("unexpected error for missing file: %v", err)
	}
	if ts != 0 {
		t.Errorf("expected 0 for missing file, got %d", ts)
	}
}

func TestFileCheckpointer_LoadCheckpoint_ParseError(t *testing.T) {
	path := "bad_checkpoint.txt"
	os.WriteFile(path, []byte("notanumber"), 0644)
	defer os.Remove(path)
	c := NewFileCheckpointer(path)
	_, err := c.LoadCheckpoint()
	if err == nil {
		t.Error("expected parse error")
	}
}
