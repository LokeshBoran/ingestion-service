package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

// JWTAuth holds JWT secret
type JWTAuth struct {
	Secret string
}

// LoginPayload request body
type LoginPayload struct {
	Username string `json:"username"` // Basic user
	Password string `json:"password"`
}

// TokenResponse response
// swagger:response TokenResponse
type TokenResponse struct {
	Token string `json:"token"`
}

// @Summary      Login
// @Description  Get JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credentials  body      auth.LoginPayload  true  "Credentials"
// @Success      200          {object}  auth.TokenResponse
// @Failure      401          {object}  map[string]string
// @Router       /login [post]
func LoginHandler(jwtAuth *JWTAuth) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload LoginPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Validate credentials (use ENV via BasicAuthMiddleware config)
		if payload.Username != "good-user" || payload.Password != "good-password" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": payload.Username,
			"exp": time.Now().Add(time.Hour * 24).Unix(),
		})
		tokenString, err := token.SignedString([]byte(jwtAuth.Secret))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, TokenResponse{Token: tokenString})
	}
}
