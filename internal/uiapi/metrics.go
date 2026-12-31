package uiapi

import (
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/saim-sahabir/ngatex/internal/monitoring"
)

var StartTime = time.Now()

// handleMetrics returns Prometheus-compatible metrics.
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	uptime := time.Since(StartTime).Seconds()

	fmt.Fprintf(w, "# HELP ngatex_uptime_seconds Gateway uptime in seconds\n")
	fmt.Fprintf(w, "# TYPE ngatex_uptime_seconds gauge\n")
	fmt.Fprintf(w, "ngatex_uptime_seconds %.2f\n\n", uptime)

	fmt.Fprintf(w, "# HELP ngatex_goroutines Number of active goroutines\n")
	fmt.Fprintf(w, "# TYPE ngatex_goroutines gauge\n")
	fmt.Fprintf(w, "ngatex_goroutines %d\n\n", runtime.NumGoroutine())

	fmt.Fprintf(w, "# HELP ngatex_memory_alloc_bytes Current memory allocation\n")
	fmt.Fprintf(w, "# TYPE ngatex_memory_alloc_bytes gauge\n")
	fmt.Fprintf(w, "ngatex_memory_alloc_bytes %d\n\n", m.Alloc)

	fmt.Fprintf(w, "# HELP ngatex_memory_sys_bytes Total system memory\n")
	fmt.Fprintf(w, "# TYPE ngatex_memory_sys_bytes gauge\n")
	fmt.Fprintf(w, "ngatex_memory_sys_bytes %d\n\n", m.Sys)

	fmt.Fprintf(w, "# HELP ngatex_gc_total Total GC cycles\n")
	fmt.Fprintf(w, "# TYPE ngatex_gc_total counter\n")
	fmt.Fprintf(w, "ngatex_gc_total %d\n\n", m.NumGC)

	// Route/feature counts from registry.
	if s.configMgr != nil {
		cfg := s.configMgr.Get()
		fmt.Fprintf(w, "# HELP ngatex_routes_total Number of configured routes\n")
		fmt.Fprintf(w, "# TYPE ngatex_routes_total gauge\n")
		fmt.Fprintf(w, "ngatex_routes_total %d\n\n", len(cfg.Routes))
	}
	if s.registry != nil {
		feats := s.registry.List()
		enabled := 0
		for _, f := range feats {
			if f.Enabled() {
				enabled++
			}
		}
		fmt.Fprintf(w, "# HELP ngatex_features_enabled Number of enabled features\n")
		fmt.Fprintf(w, "# TYPE ngatex_features_enabled gauge\n")
		fmt.Fprintf(w, "ngatex_features_enabled %d\n\n", enabled)
	}

	// Add HTTP request counts and latency statistics.
	fmt.Fprint(w, monitoring.GlobalRequestRegistry.FormatPrometheus())
}
