package metrics

import (
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	IngestedCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ingestor_ingested_total",
			Help: "Total number of records ingested",
		},
		[]string{"source"},
	)
	registerOnce sync.Once
)

// Init registers metrics (idempotent)
func Init() {
	registerOnce.Do(func() {
		prometheus.MustRegister(IngestedCounter)
	})
}

// PrometheusMiddleware exposes /metrics endpoint
func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/metrics" {
			promhttp.Handler().ServeHTTP(c.Writer, c.Request)
			c.Abort()
			return
		}
		c.Next()
	}
}
