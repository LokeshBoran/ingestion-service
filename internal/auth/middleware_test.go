package auth_test

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/yourusername/ingestor/internal/auth"
    "github.com/stretchr/testify/assert"
)

func setupRouter() *gin.Engine {
    jwtAuth := &auth.JWTAuth{Secret: "testsecret"}
    r := gin.New()
    r.Use(gin.WrapF(func(c *gin.Context) {}))
    r.GET("/", auth.BasicAuthMiddleware(jwtAuth))
    return r
}

func TestBasicAuthMiddleware_Success(t *testing.T) {
    r := setupRouter()
    req := httptest.NewRequest("GET", "/", nil)
    req.SetBasicAuth("youruser", "yourpass")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    assert.Equal(t, http.StatusOK, w.Code)
}

func TestBasicAuthMiddleware_Failure(t *testing.T) {
    r := setupRouter()
    req := httptest.NewRequest("GET", "/", nil)
    req.SetBasicAuth("wronguser", "wrongpass")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBasicAuthMiddleware_BearerToken_Success(t *testing.T) {
    r := setupRouter()
    req := httptest.NewRequest("GET", "/", nil)
    token := "Bearer " + "testtoken"
    req.Header.Set("Authorization", token)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    assert.Equal(t, http.StatusOK, w.Code)
}

func TestBasicAuthMiddleware_BearerToken_Failure(t *testing.T) {
    r := setupRouter()
    req := httptest.NewRequest("GET", "/", nil)
    req.Header.Set("Authorization", "Bearer invalidtoken")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    assert.Equal(t, http.StatusUnauthorized, w.Code)
}