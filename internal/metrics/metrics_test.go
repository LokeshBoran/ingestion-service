package metrics_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/LokeshBoran/ingestion-service/internal/metrics"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestIngestedCounter(t *testing.T) {
	metrics.Init()
	metrics.IngestedCounter.WithLabelValues("src").Add(5)
	val := testutil.ToFloat64(metrics.IngestedCounter.WithLabelValues("src"))
	if val != 5 {
		t.Errorf("expected 5, got %v", val)
	}
}

func TestInit_Idempotent(t *testing.T) {
	// Should not panic if called multiple times
	metrics.Init()
	metrics.Init()
}

func TestPrometheusMiddleware_MetricsEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(metrics.PrometheusMiddleware())
	r.GET("/metrics", func(c *gin.Context) {}) // dummy, will be overridden

	req, _ := http.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if w.Body.Len() == 0 {
		t.Error("expected metrics output")
	}
}

func TestPrometheusMiddleware_PassThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(metrics.PrometheusMiddleware())
	r.GET("/other", func(c *gin.Context) {
		c.String(200, "ok")
	})

	req, _ := http.NewRequest("GET", "/other", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if w.Body.String() != "ok" {
		t.Errorf("expected 'ok', got %q", w.Body.String())
	}
}
