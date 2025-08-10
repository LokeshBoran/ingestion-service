package config

import (
	"os"
	"testing"
)

func TestLoad_Success(t *testing.T) {
	os.Setenv("BATCH_SIZE", "123")
	os.Setenv("BASIC_USER", "user")
	os.Setenv("BASIC_PASS", "pass")
	os.Setenv("JWT_SECRET", "secret")
	os.Setenv("FLUSH_INTERVAL", "30s")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.BatchSize != 123 {
		t.Errorf("expected batch size 123, got %d", cfg.BatchSize)
	}
}

func TestLoad_Error(t *testing.T) {
	os.Setenv("BATCH_SIZE", "notanint")
	os.Setenv("BASIC_USER", "user")
	os.Setenv("BASIC_PASS", "pass")
	os.Setenv("JWT_SECRET", "secret")
	os.Setenv("FLUSH_INTERVAL", "30s")
	_, err := Load()
	if err == nil {
		t.Error("expected error for invalid env var")
	}
	os.Setenv("BATCH_SIZE", "100") // reset
}
