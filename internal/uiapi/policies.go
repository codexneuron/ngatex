package uiapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/saim-sahabir/ngatex/internal/config"
	"github.com/saim-sahabir/ngatex/internal/monitoring"
)

func (s *Server) handleGetPolicies(w http.ResponseWriter, r *http.Request) {
	cfg := config.Config{}
	if s.configMgr != nil {
		cfg = s.configMgr.Get()
	}
	policies := map[string]interface{}{
		"tls": map[string]interface{}{
			"enabled":   cfg.TLS.Enabled,
			"auto_cert": cfg.TLS.AutoCert,
			"cert_file": cfg.TLS.CertFile,
			"key_file":  cfg.TLS.KeyFile,
		},
		"auth": map[string]interface{}{
			"jwt":       cfg.Auth.JWT,
			"oauth2":    cfg.Auth.OAuth2,
			"api_key":   cfg.Auth.APIKey,
			"mtls":      cfg.Auth.MTLS,
		},
		"rbac": map[string]interface{}{
			"enabled": true,
			"roles":   []string{"SuperAdmin", "Admin", "Viewer"},
		},
	}
	respondJSON(w, http.StatusOK, policies)
}

func (s *Server) handleGetRateLimits(w http.ResponseWriter, r *http.Request) {
	var featStatus map[string]interface{}
	var rlConfig config.RateLimitConfig

	if s.configMgr != nil {
		rlConfig = s.configMgr.Get().Features.RateLimit
	}

	enabled := rlConfig.Enabled
	if s.registry != nil {
		if f := s.registry.Get("rate_limit"); f != nil {
			enabled = f.Enabled()
		}
	}

	featStatus = map[string]interface{}{
		"name":                "rate_limit",
		"enabled":             enabled,
		"requests_per_second": rlConfig.RequestsPerSecond,
		"burst":               rlConfig.Burst,
	}
	respondJSON(w, http.StatusOK, featStatus)
}

func (s *Server) handleGetCircuitBreakers(w http.ResponseWriter, r *http.Request) {
	var featStatus map[string]interface{}
	var cbConfig config.CircuitBreakerConfig

	if s.configMgr != nil {
		cbConfig = s.configMgr.Get().Features.CircuitBreaker
	}

	enabled := cbConfig.Enabled
	if s.registry != nil {
		if f := s.registry.Get("circuit_breaker"); f != nil {
			enabled = f.Enabled()
		}
	}

	featStatus = map[string]interface{}{
		"name":      "circuit_breaker",
		"enabled":   enabled,
		"threshold": cbConfig.Threshold,
		"timeout":   cbConfig.Timeout,
	}
	respondJSON(w, http.StatusOK, featStatus)
}

func (s *Server) handleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	routesCount := 0
	if s.configMgr != nil {
		routesCount = len(s.configMgr.Get().Routes)
	}
	summary := monitoring.GlobalRequestRegistry.GetSummary()
	successRate := 100.0
	if summary.TotalRequests > 0 {
		successRate = float64(summary.TotalRequests-summary.TotalErrors) / float64(summary.TotalRequests) * 100.0
	}
	analytics := map[string]interface{}{
		"total_requests":   summary.TotalRequests,
		"active_routes":    routesCount,
		"success_rate_pct": successRate,
		"uptime_seconds":   int64(time.Since(StartTime).Seconds()),
		"status_2xx":       summary.Status2xxCount,
		"status_4xx":       summary.Status4xxCount,
		"status_5xx":       summary.Status5xxCount,
	}
	respondJSON(w, http.StatusOK, analytics)
}

func (s *Server) handleGetCluster(w http.ResponseWriter, r *http.Request) {
	host := "0.0.0.0"
	port := 8080
	if s.configMgr != nil {
		cfg := s.configMgr.Get()
		if cfg.Server.Host != "" {
			host = cfg.Server.Host
		}
		if cfg.Server.Port != 0 {
			port = cfg.Server.Port
		}
	}
	cluster := map[string]interface{}{
		"mode": "single_node",
		"nodes": []map[string]interface{}{
			{
				"node_id": "node-master-1",
				"address": fmt.Sprintf("%s:%d", host, port),
				"role":    "master",
				"status":  "healthy",
			},
		},
	}
	respondJSON(w, http.StatusOK, cluster)
}

func (s *Server) handleGetPlugins(w http.ResponseWriter, r *http.Request) {
	var list []map[string]interface{}
	list = append(list, map[string]interface{}{
		"name":        "prometheus_metrics",
		"version":     "1.0.0",
		"description": "Exposes Prometheus telemetry metrics at /api/metrics",
		"enabled":     true,
	})
	if s.registry != nil {
		for _, f := range s.registry.List() {
			list = append(list, map[string]interface{}{
				"name":        f.Name() + "_node",
				"version":     "1.0.0",
				"description": f.Name() + " middleware node",
				"enabled":     f.Enabled(),
			})
		}
	}
	respondJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetCertificates(w http.ResponseWriter, r *http.Request) {
	tlsCfg := config.TLSConfig{}
	if s.configMgr != nil {
		tlsCfg = s.configMgr.Get().TLS
	}
	respondJSON(w, http.StatusOK, tlsCfg)
}

func (s *Server) handleUpdatePolicies(w http.ResponseWriter, r *http.Request) {
	if s.configMgr == nil {
		respondError(w, http.StatusInternalServerError, "config manager not available")
		return
	}
	var req struct {
		TLS  *config.TLSConfig  `json:"tls"`
		Auth *config.AuthConfig `json:"auth"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	cfg := s.configMgr.Get()
	if req.TLS != nil {
		cfg.TLS = *req.TLS
	}
	if req.Auth != nil {
		cfg.Auth = *req.Auth
	}

	if err := s.configMgr.Save(cfg); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Policies updated successfully"})
}

func (s *Server) handleUpdateRateLimits(w http.ResponseWriter, r *http.Request) {
	if s.configMgr == nil {
		respondError(w, http.StatusInternalServerError, "config manager not available")
		return
	}
	var req struct {
		Enabled           bool `json:"enabled"`
		RequestsPerSecond int  `json:"requests_per_second"`
		Burst             int  `json:"burst"`
		TrustProxy        bool `json:"trust_proxy"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	cfg := s.configMgr.Get()
	cfg.Features.RateLimit.Enabled = req.Enabled
	cfg.Features.RateLimit.RequestsPerSecond = req.RequestsPerSecond
	cfg.Features.RateLimit.Burst = req.Burst
	cfg.Features.RateLimit.TrustProxy = req.TrustProxy

	if err := s.configMgr.Save(cfg); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if s.registry != nil {
		if f := s.registry.Get("rate_limit"); f != nil {
			f.SetEnabled(req.Enabled)
			b, _ := json.Marshal(cfg.Features.RateLimit)
			_ = f.Configure(b)
		}
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Rate limits updated successfully"})
}

func (s *Server) handleUpdateCircuitBreakers(w http.ResponseWriter, r *http.Request) {
	if s.configMgr == nil {
		respondError(w, http.StatusInternalServerError, "config manager not available")
		return
	}
	var req struct {
		Enabled   bool   `json:"enabled"`
		Threshold int    `json:"threshold"`
		Timeout   string `json:"timeout"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	cfg := s.configMgr.Get()
	cfg.Features.CircuitBreaker.Enabled = req.Enabled
	cfg.Features.CircuitBreaker.Threshold = req.Threshold
	cfg.Features.CircuitBreaker.Timeout = req.Timeout

	if err := s.configMgr.Save(cfg); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if s.registry != nil {
		if f := s.registry.Get("circuit_breaker"); f != nil {
			f.SetEnabled(req.Enabled)
			b, _ := json.Marshal(cfg.Features.CircuitBreaker)
			_ = f.Configure(b)
		}
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Circuit breakers updated successfully"})
}

func (s *Server) handleUpdateCertificates(w http.ResponseWriter, r *http.Request) {
	if s.configMgr == nil {
		respondError(w, http.StatusInternalServerError, "config manager not available")
		return
	}
	var req config.TLSConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	cfg := s.configMgr.Get()
	cfg.TLS = req

	if err := s.configMgr.Save(cfg); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Certificates updated successfully"})
}
