package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// StorageReader defines read interface for /logs
type StorageReader interface {
	ReadAll() ([]map[string]interface{}, error)
}

// GetLogsHandler godoc
// @Summary      Get ingested logs
// @Description  Returns ingested logs with pagination and filtering
// @Tags         logs
// @Produce      json
// @Param        limit   query     int     false  "Limit"
// @Param        offset  query     int     false  "Offset"
// @Param        source  query     string  false  "Source"
// @Param        from    query     string  false  "From timestamp (RFC3339)"
// @Param        to      query     string  false  "To timestamp (RFC3339)"
// @Success      200     {array}   map[string]interface{}
// @Failure      401     {object}  map[string]string
// @Security     BasicAuth
// @Security     ApiKeyAuth
// @Router       /logs [get]
func GetLogsHandler(store StorageReader) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
		source := c.Query("source")
		fromStr := c.Query("from")
		toStr := c.Query("to")

		var from, to time.Time
		var err error
		if fromStr != "" {
			from, err = time.Parse(time.RFC3339, fromStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid from"})
				return
			}
		}
		if toStr != "" {
			to, err = time.Parse(time.RFC3339, toStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid to"})
				return
			}
		}

		logs, err := store.ReadAll()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Filtering
		filtered := make([]map[string]interface{}, 0, len(logs))
		for _, log := range logs {
			// Filter by source
			if source != "" && log["source"] != source {
				continue
			}
			// Filter by ingested_at
			ingestedAtRaw := log["ingested_at"]
			if (fromStr != "" || toStr != "") && ingestedAtRaw != nil {
				ingestedAtStr, ok := ingestedAtRaw.(string)
				if ok {
					ingestedAt, err := time.Parse(time.RFC3339, ingestedAtStr)
					if err == nil {
						if !from.IsZero() && ingestedAt.Before(from) {
							continue
						}
						if !to.IsZero() && ingestedAt.After(to) {
							continue
						}
					}
				}
			}
			filtered = append(filtered, log)
		}

		// Pagination
		total := len(filtered)
		if offset > total {
			offset = total
		}
		end := offset + limit
		if end > total {
			end = total
		}
		c.JSON(http.StatusOK, filtered[offset:end])
	}
}
