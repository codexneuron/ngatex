package uiapi

import (
	"encoding/json"
	"net/http"

	"github.com/saim-sahabir/ngatex/internal/monitoring"
)

// handleTraces returns in-memory traces as JSON.
func (s *Server) handleTraces(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	traces := monitoring.GlobalExporter.GetTraces()
	json.NewEncoder(w).Encode(traces)
}

// handleMetricsSummary returns a JSON summary of metrics (requests, errors, avg latency).
func (s *Server) handleMetricsSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	summary := monitoring.GlobalRequestRegistry.GetSummary()
	json.NewEncoder(w).Encode(summary)
}
