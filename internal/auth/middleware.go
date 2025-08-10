package auth

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v4"
)

// BasicAuthMiddleware checks HTTP Basic or Bearer JWT
func BasicAuthMiddleware(jwtAuth *JWTAuth) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if strings.HasPrefix(authHeader, "Bearer ") {
            tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
            token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
                return []byte(jwtAuth.Secret), nil
            })
            if err == nil && token.Valid {
                c.Next()
                return
            }
        }
        user, pass, ok := c.Request.BasicAuth()
        if ok && user == gin.GetString("BASIC_USER") && pass == gin.GetString("BASIC_PASS") {
            c.Next()
            return
        }
        c.Header("WWW-Authenticate", "Basic realm=\"Restricted\"")
        c.AbortWithStatus(http.StatusUnauthorized)
    }
}