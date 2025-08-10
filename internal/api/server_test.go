package api_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/LokeshBoran/ingestion-service/internal/api"
	"github.com/LokeshBoran/ingestion-service/internal/auth"
	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	jwtAuth := &auth.JWTAuth{Secret: "testsecret"}
	store := &fakeStore{}
	checkpointer := &fakeCheckpointer{}
	basicUser := "user"
	basicPass := "pass"
	return api.NewRouter(store, jwtAuth, checkpointer, basicUser, basicPass)
}

type fakeStore struct{}

func (f *fakeStore) ReadAll() ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{"foo": "bar", "source": "test", "ingested_at": "2025-08-10T19:00:00Z"},
		{"foo": "baz", "source": "test2", "ingested_at": "2025-08-10T20:00:00Z"},
	}, nil
}

type fakeCheckpointer struct{}

func (f *fakeCheckpointer) SaveCheckpoint(ts int64) error  { return nil }
func (f *fakeCheckpointer) LoadCheckpoint() (int64, error) { return 123, nil }

func TestHealthz(t *testing.T) {
	r := setupRouter()
	req, _ := http.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if resp["status"] != "ok" {
		t.Errorf("expected status ok, got %v", resp["status"])
	}
}

func TestLogin_InvalidCreds(t *testing.T) {
	r := setupRouter()
	payload := map[string]string{"username": "user", "password": "wrongpass"}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for invalid creds, got %d", w.Code)
	}
}

func TestLogs_RequiresAuth(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/logs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for no auth, got %d", w.Code)
	}
}

func TestLogs_BasicAuth_Success(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/logs?limit=1&offset=0&source=test2", nil)
	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass"))
	req.Header.Set("Authorization", authHeader)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var logs []map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &logs); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	// Should return only the second record with source "test2"
	if len(logs) != 1 || logs[0]["foo"] != "baz" {
		t.Errorf("unexpected logs: %+v", logs)
	}
}

func TestCheckpoint_BasicAuth_Success(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/checkpoint", nil)
	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass"))
	req.Header.Set("Authorization", authHeader)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if resp["checkpoint"] != float64(123) {
		t.Errorf("expected checkpoint 123, got %v", resp["checkpoint"])
	}
}
