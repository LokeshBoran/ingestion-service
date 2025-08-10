package api_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/yourusername/ingestor/internal/api"
    "github.com/yourusername/ingestor/internal/auth"
    "github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
    jwtAuth := &auth.JWTAuth{Secret: "testsecret"}
    store := &fakeStore{}
    return api.NewRouter(store, jwtAuth)
}

type fakeStore struct{}

func (f *fakeStore) ReadAll() ([]map[string]interface{}, error) {
    return []map[string]interface{}{{"foo": "bar"}}, nil
}

func TestHealthz(t *testing.T) {
    r := setupRouter()
    req, _ := http.NewRequest("GET", "/healthz", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    if w.Code != http.StatusOK {
        t.Errorf("expected 200, got %d", w.Code)
    }
}

func TestLoginAndLogs(t *testing.T) {
    r := setupRouter()
    payload := map[string]string{"username": "user", "password": "pass"}
    body, _ := json.Marshal(payload)
    req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    if w.Code != http.StatusUnauthorized {
        t.Errorf("expected 401 for invalid creds, got %d", w.Code)
    }
}