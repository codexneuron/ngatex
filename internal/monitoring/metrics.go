package monitoring

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// MetricKey uniquely identifies request metrics partitions.
type MetricKey struct {
	RouteID string
	Method  string
	Status  string
}

// RequestMetricsRegistry handles in-memory Prometheus-compatible tracking
// without external prometheus client dependencies.
type RequestMetricsRegistry struct {
	mu           sync.RWMutex
	counts       map[MetricKey]*int64
	latencyCount map[MetricKey]*int64
	latencySum   map[MetricKey]*float64
}

// GlobalRequestRegistry is the default global metrics registry.
var GlobalRequestRegistry = NewRequestMetricsRegistry()

// NewRequestMetricsRegistry creates a new request metrics registry.
func NewRequestMetricsRegistry() *RequestMetricsRegistry {
	return &RequestMetricsRegistry{
		counts:       make(map[MetricKey]*int64),
		latencyCount: make(map[MetricKey]*int64),
		latencySum:   make(map[MetricKey]*float64),
	}
}

// RecordRequest stores count and latency statistics.
func (r *RequestMetricsRegistry) RecordRequest(routeID, method string, statusCode int, duration time.Duration) {
	status := fmt.Sprintf("%d", statusCode)
	key := MetricKey{
		RouteID: routeID,
		Method:  strings.ToUpper(method),
		Status:  status,
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Count
	if _, ok := r.counts[key]; !ok {
		var c int64
		r.counts[key] = &c
	}
	atomic.AddInt64(r.counts[key], 1)

	// Latency
	if _, ok := r.latencyCount[key]; !ok {
		var lc int64
		r.latencyCount[key] = &lc
	}
	atomic.AddInt64(r.latencyCount[key], 1)

	if _, ok := r.latencySum[key]; !ok {
		var ls float64
		r.latencySum[key] = &ls
	}
	*r.latencySum[key] += duration.Seconds()
}

// FormatPrometheus returns the metrics formatted in Prometheus text format.
func (r *RequestMetricsRegistry) FormatPrometheus() string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var sb strings.Builder

	// Header and Help for requests total
	sb.WriteString("# HELP ngatex_http_requests_total Total number of HTTP requests processed by NGateX\n")
	sb.WriteString("# TYPE ngatex_http_requests_total counter\n")
	for key, val := range r.counts {
		sb.WriteString(fmt.Sprintf("ngatex_http_requests_total{route_id=\"%s\",method=\"%s\",status=\"%s\"} %d\n",
			key.RouteID, key.Method, key.Status, atomic.LoadInt64(val)))
	}
	sb.WriteString("\n")

	// Header and Help for latency duration seconds sum
	sb.WriteString("# HELP ngatex_http_request_duration_seconds_sum Sum of HTTP request durations in seconds\n")
	sb.WriteString("# TYPE ngatex_http_request_duration_seconds_sum counter\n")
	for key, val := range r.latencySum {
		sb.WriteString(fmt.Sprintf("ngatex_http_request_duration_seconds_sum{route_id=\"%s\",method=\"%s\",status=\"%s\"} %.6f\n",
			key.RouteID, key.Method, key.Status, *val))
	}
	sb.WriteString("\n")

	// Header and Help for latency duration seconds count
	sb.WriteString("# HELP ngatex_http_request_duration_seconds_count Count of HTTP request durations\n")
	sb.WriteString("# TYPE ngatex_http_request_duration_seconds_count counter\n")
	for key, val := range r.latencyCount {
		sb.WriteString(fmt.Sprintf("ngatex_http_request_duration_seconds_count{route_id=\"%s\",method=\"%s\",status=\"%s\"} %d\n",
			key.RouteID, key.Method, key.Status, atomic.LoadInt64(val)))
	}
	sb.WriteString("\n")

	return sb.String()
}

// SummaryStats calculates aggregate statistics.
type SummaryStats struct {
	TotalRequests  int64   `json:"total_requests"`
	TotalErrors    int64   `json:"total_errors"`
	AvgLatencyMs   float64 `json:"avg_latency_ms"`
	Status2xxCount int64   `json:"status_2xx"`
	Status4xxCount int64   `json:"status_4xx"`
	Status5xxCount int64   `json:"status_5xx"`
}

// GetSummary returns an aggregated summary of the requests recorded.
func (r *RequestMetricsRegistry) GetSummary() SummaryStats {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var totalRequests int64
	var totalErrors int64
	var count2xx int64
	var count4xx int64
	var count5xx int64
	var totalCount int64
	var totalSum float64

	for key, val := range r.counts {
		c := atomic.LoadInt64(val)
		totalRequests += c
		if strings.HasPrefix(key.Status, "4") {
			count4xx += c
			totalErrors += c
		} else if strings.HasPrefix(key.Status, "5") {
			count5xx += c
			totalErrors += c
		} else {
			count2xx += c
		}
	}

	for _, val := range r.latencyCount {
		totalCount += atomic.LoadInt64(val)
	}
	for _, val := range r.latencySum {
		totalSum += *val
	}

	var avgMs float64
	if totalCount > 0 {
		avgMs = (totalSum / float64(totalCount)) * 1000.0
	}

	return SummaryStats{
		TotalRequests:  totalRequests,
		TotalErrors:    totalErrors,
		AvgLatencyMs:   avgMs,
		Status2xxCount: count2xx,
		Status4xxCount: count4xx,
		Status5xxCount: count5xx,
	}
}
