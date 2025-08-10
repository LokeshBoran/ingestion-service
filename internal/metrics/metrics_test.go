package metrics_test

import (
	"testing"

	"github.com/LokeshBoran/ingestion-service/internal/metrics"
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
