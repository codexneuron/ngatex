package uiapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/saim-sahabir/ngatex/internal/config"
	"github.com/saim-sahabir/ngatex/internal/storage"
)

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	if s.configMgr == nil {
		respondError(w, http.StatusNotFound, "config manager not available")
		return
	}
	cfg := s.configMgr.Get()
	respondJSON(w, http.StatusOK, cfg)
}

func (s *Server) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	if s.configMgr == nil {
		respondError(w, http.StatusNotFound, "config manager not available")
		return
	}
	var newCfg config.Config
	if err := json.NewDecoder(r.Body).Decode(&newCfg); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON configuration")
		return
	}

	currentCfg := s.configMgr.Get()
	currentEffectiveAdminPort := currentCfg.Server.AdminPort
	if currentEffectiveAdminPort == 0 {
		currentEffectiveAdminPort = currentCfg.Server.Port + 1
	}

	targetPort := currentCfg.Server.Port
	if newCfg.Server.Port != 0 {
		targetPort = newCfg.Server.Port
	}
	targetAdminPort := currentCfg.Server.AdminPort
	if newCfg.Server.AdminPort != 0 {
		targetAdminPort = newCfg.Server.AdminPort
	}
	targetEffectiveAdminPort := targetAdminPort
	if targetEffectiveAdminPort == 0 {
		targetEffectiveAdminPort = targetPort + 1
	}
	targetHost := currentCfg.Server.Host
	if newCfg.Server.Host != "" {
		targetHost = newCfg.Server.Host
	}

	// Validate server ports range & conflicts
	if err := config.ValidateServerPorts(targetPort, targetEffectiveAdminPort); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Check availability if gateway port changed
	if targetPort != currentCfg.Server.Port {
		if err := config.CheckPortAvailable(targetHost, targetPort); err != nil {
			respondError(w, http.StatusBadRequest, fmt.Sprintf("Gateway port %d unavailable: %v", targetPort, err))
			return
		}
	}
	// Check availability if effective admin port changed
	if targetEffectiveAdminPort != currentEffectiveAdminPort {
		if err := config.CheckPortAvailable(targetHost, targetEffectiveAdminPort); err != nil {
			respondError(w, http.StatusBadRequest, fmt.Sprintf("Admin port %d unavailable: %v", targetEffectiveAdminPort, err))
			return
		}
	}

	s.configMgr.SetRuntimeOverride(func(cfg *config.Config) {
		// Server Config
		if newCfg.Server.Host != "" {
			cfg.Server.Host = newCfg.Server.Host
		}
		if newCfg.Server.Port != 0 {
			cfg.Server.Port = newCfg.Server.Port
		}
		if newCfg.Server.AdminPort != 0 {
			cfg.Server.AdminPort = newCfg.Server.AdminPort
		}
		if newCfg.Server.GracefulTimeout != 0 {
			cfg.Server.GracefulTimeout = newCfg.Server.GracefulTimeout
		}

		// Database Config
		if newCfg.Database.Driver != "" {
			cfg.Database.Driver = newCfg.Database.Driver
		}
		if newCfg.Database.DSN != "" {
			cfg.Database.DSN = newCfg.Database.DSN
		}

		// Cache Config
		if newCfg.Cache.Driver != "" {
			cfg.Cache.Driver = newCfg.Cache.Driver
		}
		if newCfg.Cache.RedisURL != "" {
			cfg.Cache.RedisURL = newCfg.Cache.RedisURL
		}

		// Logging Config
		if newCfg.Logging.Level != "" {
			cfg.Logging.Level = newCfg.Logging.Level
		}
		if newCfg.Logging.Format != "" {
			cfg.Logging.Format = newCfg.Logging.Format
		}

		// TLS Config
		cfg.TLS = newCfg.TLS

		// Discovery Config
		if newCfg.Discovery.Driver != "" {
			cfg.Discovery.Driver = newCfg.Discovery.Driver
		}
		if newCfg.Discovery.Address != "" {
			cfg.Discovery.Address = newCfg.Discovery.Address
		}

		// Features Config
		if newCfg.Features.RateLimit.RequestsPerSecond > 0 || newCfg.Features.RateLimit.Enabled {
			cfg.Features.RateLimit = newCfg.Features.RateLimit
		}
		if newCfg.Features.CircuitBreaker.Threshold > 0 || newCfg.Features.CircuitBreaker.Enabled {
			cfg.Features.CircuitBreaker = newCfg.Features.CircuitBreaker
		}
		if newCfg.Features.Retry.MaxRetries > 0 || newCfg.Features.Retry.Enabled {
			cfg.Features.Retry = newCfg.Features.Retry
		}
		if newCfg.Features.Timeout.DefaultMs > 0 || newCfg.Features.Timeout.Enabled {
			cfg.Features.Timeout = newCfg.Features.Timeout
		}
		if len(newCfg.Features.CORS.AllowedOrigins) > 0 || newCfg.Features.CORS.Enabled {
			cfg.Features.CORS = newCfg.Features.CORS
		}
		if newCfg.Features.Compression.MinLength > 0 || newCfg.Features.Compression.Enabled {
			cfg.Features.Compression = newCfg.Features.Compression
		}
		cfg.Features.Transform = newCfg.Features.Transform

		// Auth Config
		if newCfg.Auth.JWT.Secret != "" || newCfg.Auth.JWT.Enabled {
			cfg.Auth.JWT = newCfg.Auth.JWT
		}
		if newCfg.Auth.OAuth2.ClientID != "" || newCfg.Auth.OAuth2.Enabled {
			cfg.Auth.OAuth2 = newCfg.Auth.OAuth2
		}
		if newCfg.Auth.APIKey.HeaderName != "" || newCfg.Auth.APIKey.Enabled {
			cfg.Auth.APIKey = newCfg.Auth.APIKey
		}
		if newCfg.Auth.MTLS.CAFile != "" || newCfg.Auth.MTLS.Enabled {
			cfg.Auth.MTLS = newCfg.Auth.MTLS
		}

		// Routes & Services if provided
		if len(newCfg.Routes) > 0 {
			cfg.Routes = newCfg.Routes
		}
		if len(newCfg.Services) > 0 {
			cfg.Services = newCfg.Services
		}
	})

	// Synchronize with feature node registry if present
	if s.registry != nil {
		activeCfg := s.configMgr.Get()
		if f := s.registry.Get("rate_limit"); f != nil {
			f.SetEnabled(activeCfg.Features.RateLimit.Enabled)
			b, _ := json.Marshal(activeCfg.Features.RateLimit)
			_ = f.Configure(json.RawMessage(b))
		}
		if f := s.registry.Get("circuit_breaker"); f != nil {
			f.SetEnabled(activeCfg.Features.CircuitBreaker.Enabled)
			b, _ := json.Marshal(activeCfg.Features.CircuitBreaker)
			_ = f.Configure(json.RawMessage(b))
		}
		if f := s.registry.Get("retry"); f != nil {
			f.SetEnabled(activeCfg.Features.Retry.Enabled)
			b, _ := json.Marshal(activeCfg.Features.Retry)
			_ = f.Configure(json.RawMessage(b))
		}
		if f := s.registry.Get("timeout"); f != nil {
			f.SetEnabled(activeCfg.Features.Timeout.Enabled)
			b, _ := json.Marshal(activeCfg.Features.Timeout)
			_ = f.Configure(json.RawMessage(b))
		}
		if f := s.registry.Get("cors"); f != nil {
			f.SetEnabled(activeCfg.Features.CORS.Enabled)
			b, _ := json.Marshal(activeCfg.Features.CORS)
			_ = f.Configure(json.RawMessage(b))
		}
		if f := s.registry.Get("compression"); f != nil {
			f.SetEnabled(activeCfg.Features.Compression.Enabled)
			b, _ := json.Marshal(activeCfg.Features.Compression)
			_ = f.Configure(json.RawMessage(b))
		}
		if f := s.registry.Get("transform"); f != nil {
			f.SetEnabled(activeCfg.Features.Transform.Enabled)
		}
	}

	activeCfg := s.configMgr.Get()
	_ = s.configMgr.Save(activeCfg)

	// Sync routes into SQLite storage if provided in update
	if len(newCfg.Routes) > 0 && s.store != nil {
		reqCtx := r.Context()
		for _, rt := range newCfg.Routes {
			rec := storage.RouteRecord{
				ID:              rt.ID,
				Path:            rt.Path,
				Methods:         strings.Join(rt.Methods, ","),
				Upstream:        rt.Upstream,
				StripPrefix:     rt.StripPrefix,
				Version:         rt.Version,
				TimeoutMs:       rt.TimeoutMs,
				ManageRedirects: rt.ManageRedirects,
			}
			if err := s.store.UpdateRoute(reqCtx, &rec); err != nil {
				_ = s.store.CreateRoute(reqCtx, &rec)
			}
		}
	}

	if s.onServerPortChange != nil && (targetPort != currentCfg.Server.Port || targetEffectiveAdminPort != currentEffectiveAdminPort || targetHost != currentCfg.Server.Host) {
		s.onServerPortChange(targetHost, targetPort, targetEffectiveAdminPort)
	}

	displayHost := activeCfg.Server.Host
	if displayHost == "" || displayHost == "0.0.0.0" {
		displayHost = "localhost"
	}
	effectiveAdmin := activeCfg.Server.AdminPort
	if effectiveAdmin == 0 {
		effectiveAdmin = activeCfg.Server.Port + 1
	}
	adminURL := fmt.Sprintf("http://%s:%d", displayHost, effectiveAdmin)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":     "updated",
		"message":    "Gateway configuration updated and hot-reloaded successfully",
		"config":     activeCfg,
		"admin_url":  adminURL,
		"admin_port": effectiveAdmin,
	})
}

func (s *Server) handleReloadConfig(w http.ResponseWriter, r *http.Request) {
	if s.configMgr == nil {
		respondError(w, http.StatusNotFound, "config manager not available")
		return
	}
	if err := s.configMgr.Load(); err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("hot reload failed: %v", err))
		return
	}
	cfg := s.configMgr.Get()
	_ = s.configMgr.Save(cfg)
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "reloaded",
		"message": "Gateway configuration successfully hot-reloaded",
		"config":  cfg,
	})
}

// PortValidationRequest specifies ports to validate.
type PortValidationRequest struct {
	Host      string `json:"host"`
	Port      int    `json:"port"`
	AdminPort int    `json:"admin_port"`
}

func (s *Server) handleValidatePort(w http.ResponseWriter, r *http.Request) {
	var req PortValidationRequest
	if r.Method == http.MethodPost {
		_ = json.NewDecoder(r.Body).Decode(&req)
	} else {
		q := r.URL.Query()
		req.Host = q.Get("host")
		if p := q.Get("port"); p != "" {
			req.Port, _ = strconv.Atoi(p)
		}
		if ap := q.Get("admin_port"); ap != "" {
			req.AdminPort, _ = strconv.Atoi(ap)
		}
	}

	var currentCfg config.Config
	if s.configMgr != nil {
		currentCfg = s.configMgr.Get()
	}

	if req.Host == "" {
		req.Host = currentCfg.Server.Host
		if req.Host == "" {
			req.Host = "0.0.0.0"
		}
	}

	// 1. Check range of Port
	if req.Port != 0 {
		if err := config.ValidatePort(req.Port); err != nil {
			respondJSON(w, http.StatusOK, map[string]interface{}{
				"valid":     false,
				"available": false,
				"error":     err.Error(),
			})
			return
		}
	}

	// 2. Check range of AdminPort
	if req.AdminPort != 0 {
		if err := config.ValidatePort(req.AdminPort); err != nil {
			respondJSON(w, http.StatusOK, map[string]interface{}{
				"valid":     false,
				"available": false,
				"error":     err.Error(),
			})
			return
		}
	}

	// 3. Check conflict between Port and AdminPort
	checkPort := req.Port
	if checkPort == 0 {
		checkPort = currentCfg.Server.Port
	}
	checkAdminPort := req.AdminPort
	if checkAdminPort == 0 {
		checkAdminPort = currentCfg.Server.AdminPort
		if checkAdminPort == 0 {
			checkAdminPort = checkPort + 1
		}
	}
	if checkPort != 0 && checkAdminPort != 0 && checkPort == checkAdminPort {
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"valid":     false,
			"available": false,
			"error":     fmt.Sprintf("Gateway port and admin port cannot be identical (%d)", checkPort),
		})
		return
	}

	// 4. Check availability for changed Port
	if req.Port != 0 && req.Port != currentCfg.Server.Port {
		if err := config.CheckPortAvailable(req.Host, req.Port); err != nil {
			respondJSON(w, http.StatusOK, map[string]interface{}{
				"valid":     false,
				"available": false,
				"error":     fmt.Sprintf("Gateway port %d unavailable: %v", req.Port, err),
			})
			return
		}
	}

	// 5. Check availability for changed AdminPort
	currentEffectiveAdminPort := currentCfg.Server.AdminPort
	if currentEffectiveAdminPort == 0 {
		currentEffectiveAdminPort = currentCfg.Server.Port + 1
	}

	if req.AdminPort != 0 && req.AdminPort != currentEffectiveAdminPort {
		if err := config.CheckPortAvailable(req.Host, req.AdminPort); err != nil {
			respondJSON(w, http.StatusOK, map[string]interface{}{
				"valid":     false,
				"available": false,
				"error":     fmt.Sprintf("Admin port %d unavailable: %v", req.AdminPort, err),
			})
			return
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"valid":     true,
		"available": true,
		"message":   "Port configuration is valid and available",
	})
}

