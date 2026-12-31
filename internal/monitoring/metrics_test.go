package monitoring

import (
	"strings"
	"testing"
	"time"
)

func TestMetricsRegistry(t *testing.T) {
	r := NewRequestMetricsRegistry()

	r.RecordRequest("test-route", "GET", 200, 150*time.Millisecond)
	r.RecordRequest("test-route", "GET", 200, 250*time.Millisecond)
	r.RecordRequest("test-route", "POST", 500, 500*time.Millisecond)

	summary := r.GetSummary()
	if summary.TotalRequests != 3 {
		t.Fatalf("expected 3 total requests, got %d", summary.TotalRequests)
	}
	if summary.TotalErrors != 1 {
		t.Fatalf("expected 1 error, got %d", summary.TotalErrors)
	}
	if summary.Status2xxCount != 2 {
		t.Errorf("expected 2 success requests, got %d", summary.Status2xxCount)
	}
	if summary.Status4xxCount != 0 {
		t.Errorf("expected 0 client errors, got %d", summary.Status4xxCount)
	}
	if summary.Status5xxCount != 1 {
		t.Errorf("expected 1 server error, got %d", summary.Status5xxCount)
	}
	// Avg latency: (0.150 + 0.250 + 0.500) / 3 = 0.900 / 3 = 300ms
	if summary.AvgLatencyMs < 299 || summary.AvgLatencyMs > 301 {
		t.Fatalf("expected average latency ~300ms, got %f", summary.AvgLatencyMs)
	}

	prometheusOutput := r.FormatPrometheus()
	if !strings.Contains(prometheusOutput, `ngatex_http_requests_total{route_id="test-route",method="GET",status="200"} 2`) {
		t.Errorf("expected GET requests count 2 in Prometheus format, got:\n%s", prometheusOutput)
	}
	if !strings.Contains(prometheusOutput, `ngatex_http_requests_total{route_id="test-route",method="POST",status="500"} 1`) {
		t.Errorf("expected POST requests count 1 in Prometheus format, got:\n%s", prometheusOutput)
	}
}
