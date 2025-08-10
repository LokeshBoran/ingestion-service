package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)


// @Summary      Health check
// @Description  Returns 200 if service is healthy
// @Tags         health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /healthz [get]
func GetHealthCheckHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}