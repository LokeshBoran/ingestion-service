package api

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

// StorageReader defines read interface for /logs
type StorageReader interface {
    ReadAll() ([]map[string]interface{}, error)
}

// GetLogsHandler returns handler for GET /logs
func GetLogsHandler(store StorageReader) gin.HandlerFunc {
    return func(c *gin.Context) {
        logs, err := store.ReadAll()
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
        c.JSON(http.StatusOK, logs)
    }
}