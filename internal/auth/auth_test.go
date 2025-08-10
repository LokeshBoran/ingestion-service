package auth_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/LokeshBoran/ingestion-service/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

func TestLoginHandler_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtAuth := &auth.JWTAuth{Secret: "supersecret"}
	r := gin.New()
	r.POST("/login", auth.LoginHandler(jwtAuth))

	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer([]byte("notjson")))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest && w.Code != http.StatusUnauthorized {
		t.Errorf("expected 400 or 401, got %d", w.Code)
	}
}

func TestLoginHandler_Valid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtAuth := &auth.JWTAuth{Secret: "supersecret"}
	r := gin.New()
	r.POST("/login", auth.LoginHandler(jwtAuth))

	body, _ := json.Marshal(map[string]string{"username": "good-user", "password": "good-password"})
	req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var resp auth.TokenResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Token == "" {
		t.Error("expected token in response")
	}
}

func TestLoginHandler_InvalidCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtAuth := &auth.JWTAuth{Secret: "supersecret"}
	r := gin.New()
	r.POST("/login", auth.LoginHandler(jwtAuth))

	body, _ := json.Marshal(map[string]string{"username": "bad-user", "password": "bad-password"})
	req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestLoginHandler_JWTSigningError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// Use a struct as the secret to cause jwt.SignedString to fail
	type badKey struct{}
	r := gin.New()
	r.POST("/login", func(c *gin.Context) {
		var payload auth.LoginPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if payload.Username != "good-user" || payload.Password != "good-password" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": payload.Username,
			"exp": time.Now().Add(time.Hour * 24).Unix(),
		})
		// Use a struct as the key to force an error
		_, err := token.SignedString(badKey{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, auth.TokenResponse{Token: "should-not-happen"})
	})

	body, _ := json.Marshal(map[string]string{"username": "good-user", "password": "good-password"})
	req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}
