package uiapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/saim-sahabir/ngatex/internal/config"
)

func (s *Server) handleListFeatures(w http.ResponseWriter, r *http.Request) {
	if s.registry == nil {
		respondJSON(w, http.StatusOK, []interface{}{})
		return
	}
	feats := s.registry.List()
	result := make([]map[string]interface{}, 0, len(feats))

	// Get active config if available for parameter context
	var activeCfg config.Config
	if s.configMgr != nil {
		activeCfg = s.configMgr.Get()
	}

	for _, f := range feats {
		item := map[string]interface{}{
			"name":    f.Name(),
			"enabled": f.Enabled(),
		}
		// Attach parameter details based on feature name
		switch f.Name() {
		case "rate_limit":
			item["config"] = activeCfg.Features.RateLimit
		case "circuit_breaker":
			item["config"] = activeCfg.Features.CircuitBreaker
		case "retry":
			item["config"] = activeCfg.Features.Retry
		case "timeout":
			item["config"] = activeCfg.Features.Timeout
		case "cors":
			item["config"] = activeCfg.Features.CORS
		case "compression":
			item["config"] = activeCfg.Features.Compression
		case "transform":
			item["config"] = activeCfg.Features.Transform
		}
		result = append(result, item)
	}
	respondJSON(w, http.StatusOK, result)
}

func (s *Server) handleEnableFeature(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if s.registry == nil {
		respondError(w, http.StatusNotFound, "no feature registry")
		return
	}
	if err := s.registry.Enable(name); err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	s.syncFeatureToggleConfig(name, true)
	respondJSON(w, http.StatusOK, map[string]string{"status": "enabled", "feature": name})
}

func (s *Server) handleDisableFeature(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if s.registry == nil {
		respondError(w, http.StatusNotFound, "no feature registry")
		return
	}
	if err := s.registry.Disable(name); err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	s.syncFeatureToggleConfig(name, false)
	respondJSON(w, http.StatusOK, map[string]string{"status": "disabled", "feature": name})
}

func (s *Server) handleConfigureFeature(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if s.registry == nil {
		respondError(w, http.StatusNotFound, "no feature registry")
		return
	}
	feat := s.registry.Get(name)
	if feat == nil {
		respondError(w, http.StatusNotFound, fmt.Sprintf("feature %q not found", name))
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondError(w, http.StatusBadRequest, "failed to read request body")
		return
	}
	if err := feat.Configure(json.RawMessage(body)); err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("invalid feature configuration: %v", err))
		return
	}

	// Also sync into config.Manager
	s.syncFeatureParamConfig(name, body)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "configured",
		"feature": name,
	})
}

func (s *Server) syncFeatureToggleConfig(name string, enabled bool) {
	if s.configMgr == nil {
		return
	}
	s.configMgr.SetRuntimeOverride(func(cfg *config.Config) {
		switch name {
		case "rate_limit":
			cfg.Features.RateLimit.Enabled = enabled
		case "circuit_breaker":
			cfg.Features.CircuitBreaker.Enabled = enabled
		case "retry":
			cfg.Features.Retry.Enabled = enabled
		case "timeout":
			cfg.Features.Timeout.Enabled = enabled
		case "cors":
			cfg.Features.CORS.Enabled = enabled
		case "compression":
			cfg.Features.Compression.Enabled = enabled
		case "transform":
			cfg.Features.Transform.Enabled = enabled
		}
	})
}

func (s *Server) syncFeatureParamConfig(name string, body []byte) {
	if s.configMgr == nil {
		return
	}
	s.configMgr.SetRuntimeOverride(func(cfg *config.Config) {
		switch name {
		case "rate_limit":
			var rl config.RateLimitConfig
			if err := json.Unmarshal(body, &rl); err == nil {
				cfg.Features.RateLimit = rl
			}
		case "circuit_breaker":
			var cb config.CircuitBreakerConfig
			if err := json.Unmarshal(body, &cb); err == nil {
				cfg.Features.CircuitBreaker = cb
			}
		case "retry":
			var r config.RetryConfig
			if err := json.Unmarshal(body, &r); err == nil {
				cfg.Features.Retry = r
			}
		case "timeout":
			var t config.TimeoutConfig
			if err := json.Unmarshal(body, &t); err == nil {
				cfg.Features.Timeout = t
			}
		case "cors":
			var c config.CORSConfig
			if err := json.Unmarshal(body, &c); err == nil {
				cfg.Features.CORS = c
			}
		case "compression":
			var comp config.CompressionConfig
			if err := json.Unmarshal(body, &comp); err == nil {
				cfg.Features.Compression = comp
			}
		case "transform":
			var tr config.TransformConfig
			if err := json.Unmarshal(body, &tr); err == nil {
				cfg.Features.Transform = tr
			}
		}
	})
}
