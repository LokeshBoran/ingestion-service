package httpclient_test

import (
	"context"
	"encoding/json"
	"errors"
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

func TestClient_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer srv.Close()

	client := httpclient.New(httpclient.Config{Timeout: 1 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	_, err := client.Get(ctx, srv.URL)
	if err == nil {
		t.Error("expected timeout error")
	}
}

func TestClient_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	}))
	defer srv.Close()

	client := httpclient.New(httpclient.Config{Timeout: 1 * time.Second})
	data, err := client.Get(context.Background(), srv.URL)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	var v map[string]interface{}
	err = json.Unmarshal(data, &v)
	if err == nil {
		t.Error("expected JSON unmarshal error")
	}
}

// Additional edge case: 4xx error should not retry and should return error
func TestGetStopsOnClientError(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer server.Close()

	cfg := httpclient.Config{MaxRetries: 3, BackoffFactor: 10 * time.Millisecond, BackoffMax: 50 * time.Millisecond, Timeout: 1 * time.Second}
	client := httpclient.New(cfg)

	_, err := client.Get(context.Background(), server.URL)
	if err == nil {
		t.Fatal("expected error on client error")
	}
	if calls != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

// Additional edge case: context cancellation
func TestGetContextCancelled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
	}))
	defer server.Close()

	cfg := httpclient.Config{MaxRetries: 2, BackoffFactor: 10 * time.Millisecond, BackoffMax: 10 * time.Millisecond, Timeout: 1 * time.Second}
	client := httpclient.New(cfg)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.Get(ctx, server.URL)
	if err == nil {
		t.Fatal("expected error due to context cancellation")
	}
	if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected context canceled or deadline exceeded, got %v", err)
	}
}
