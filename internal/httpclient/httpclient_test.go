package httpclient_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/LokeshBoran/ingestion-service/internal/httpclient"
)

func TestGetRetriesOnServerError(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 2 {
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"msg":"ok"}`))
	}))
	defer server.Close()

	cfg := httpclient.Config{MaxRetries: 3, BackoffFactor: 10 * time.Millisecond, BackoffMax: 50 * time.Millisecond, Timeout: 1 * time.Second}
	client := httpclient.New(cfg)

	data, err := client.Get(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if string(data) != `{"msg":"ok"}` {
		t.Errorf("unexpected body: %s", data)
	}
}

func TestGetFailsOnTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
	}))
	defer server.Close()

	cfg := httpclient.Config{MaxRetries: 1, BackoffFactor: 10 * time.Millisecond, BackoffMax: 10 * time.Millisecond, Timeout: 20 * time.Millisecond}
	client := httpclient.New(cfg)

	_, err := client.Get(context.Background(), server.URL)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}
