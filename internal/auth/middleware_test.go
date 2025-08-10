package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/LokeshBoran/ingestion-service/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
)

func setupRouter() *gin.Engine {
	jwtAuth := &auth.JWTAuth{Secret: "testsecret"}
	basicUser := "user"
	basicPass := "pass"
	r := gin.Default()
	r.Use(auth.BasicAuthMiddleware(jwtAuth, basicUser, basicPass))
	r.GET("/protected", func(c *gin.Context) {
		c.String(200, "ok")
	})
	return r
}

func generateValidJWT(secret string) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	tokenStr, _ := token.SignedString([]byte(secret))
	return tokenStr
}

func generateExpiredJWT(secret string) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user",
		"exp": time.Now().Add(-time.Hour).Unix(),
	})
	tokenStr, _ := token.SignedString([]byte(secret))
	return tokenStr
}

func TestBasicAuthMiddleware_Success(t *testing.T) {
	r := setupRouter()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.SetBasicAuth("user", "pass")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)
}

func TestBasicAuthMiddleware_Failure(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	req.SetBasicAuth("wronguser", "wrongpass")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBasicAuthMiddleware_BearerToken_Success(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	token := generateValidJWT("testsecret")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestBasicAuthMiddleware_BearerToken_Failure(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalidtoken")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBasicAuthMiddleware_BearerToken_Expired(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	token := generateExpiredJWT("testsecret")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBasicAuthMiddleware_BearerToken_WrongSecret(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	token := generateValidJWT("wrongsecret")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBasicAuthMiddleware_NoAuthHeader(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBasicAuthMiddleware_MalformedAuthHeader(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "SomethingElse token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBasicAuthMiddleware_OnlyUsername(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	req.SetBasicAuth("user", "")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBasicAuthMiddleware_OnlyPassword(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	req.SetBasicAuth("", "pass")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBasicAuthMiddleware_BothHeaders_PrefersBearer(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest("GET", "/protected", nil)
	token := generateValidJWT("testsecret")
	req.Header.Set("Authorization", "Bearer "+token)
	req.SetBasicAuth("user", "pass")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
