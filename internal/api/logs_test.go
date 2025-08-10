package api

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/LokeshBoran/ingestion-service/internal/auth"
	"github.com/gin-gonic/gin"
)

// Minimal fake store for testing
type fakeStore struct{}

func (f *fakeStore) ReadAll() ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{"foo": "bar", "source": "test", "ingested_at": "2025-08-10T19:00:00Z"},
	}, nil
}

type errorStore struct{}

func (e *errorStore) ReadAll() ([]map[string]interface{}, error) {
	return nil, errors.New("fail")
}

func setupRouter() *gin.Engine {
	jwtAuth := &auth.JWTAuth{Secret: "testsecret"}
	basicUser := "user"
	basicPass := "pass"
	r := gin.New()
	protected := r.Group("/")
	protected.Use(auth.BasicAuthMiddleware(jwtAuth, basicUser, basicPass))
	protected.GET("/logs", GetLogsHandler(&fakeStore{}))
	return r
}

func TestLogs_InvalidLimitOffset(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/logs?limit=bad&offset=bad", nil)
	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass"))
	req.Header.Set("Authorization", authHeader)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestLogs_InvalidFromTo(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/logs?from=badtime", nil)
	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass"))
	req.Header.Set("Authorization", authHeader)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestLogs_StoreError(t *testing.T) {
	jwtAuth := &auth.JWTAuth{Secret: "testsecret"}
	basicUser := "user"
	basicPass := "pass"
	r := gin.New()
	protected := r.Group("/")
	protected.Use(auth.BasicAuthMiddleware(jwtAuth, basicUser, basicPass))
	protected.GET("/logs", GetLogsHandler(&errorStore{}))

	req := httptest.NewRequest("GET", "/logs", nil)
	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass"))
	req.Header.Set("Authorization", authHeader)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

type fakeStoreEmpty struct{}

func (f *fakeStoreEmpty) ReadAll() ([]map[string]interface{}, error) {
	return []map[string]interface{}{}, nil
}

func TestLogs_EmptyResult(t *testing.T) {
	jwtAuth := &auth.JWTAuth{Secret: "testsecret"}
	basicUser := "user"
	basicPass := "pass"
	r := gin.New()
	protected := r.Group("/")
	protected.Use(auth.BasicAuthMiddleware(jwtAuth, basicUser, basicPass))
	protected.GET("/logs", GetLogsHandler(&fakeStoreEmpty{}))

	req := httptest.NewRequest("GET", "/logs", nil)
	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass"))
	req.Header.Set("Authorization", authHeader)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}
