package uiapi

import (
	"fmt"
	"net/http"
	"time"
)

// handleHealth returns basic health status (unauthenticated).
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

// handleStatus returns detailed runtime server status and endpoint info.
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	_ = r.Context()
	status := map[string]interface{}{
		"status":  "running",
		"time":    time.Now().UTC().Format(time.RFC3339),
		"version": "0.1.0-dev",
	}
	if s.configMgr != nil {
		cfg := s.configMgr.Get()
		adminPort := cfg.Server.Port + 1
		if cfg.Server.AdminPort != 0 {
			adminPort = cfg.Server.AdminPort
		}
		host := cfg.Server.Host
		displayHost := host
		if host == "" || host == "0.0.0.0" {
			displayHost = "localhost"
		}
		publicURL := fmt.Sprintf("http://%s:%d", displayHost, cfg.Server.Port)
		adminURL := fmt.Sprintf("http://%s:%d", displayHost, adminPort)

		status["public_url"] = publicURL
		status["admin_url"] = adminURL
		status["server"] = map[string]interface{}{
			"host":       cfg.Server.Host,
			"port":       cfg.Server.Port,
			"admin_port": adminPort,
			"public_url": publicURL,
			"admin_url":  adminURL,
		}
		status["database"] = cfg.Database.Driver
		status["cache"] = cfg.Cache.Driver
		status["routes"] = len(cfg.Routes)
	}
	respondJSON(w, http.StatusOK, status)
}

// handleRestartSystem handles a request to reload configuration and restart gateway components.
func (s *Server) handleRestartSystem(w http.ResponseWriter, r *http.Request) {
	if s.configMgr != nil {
		if err := s.configMgr.Load(); err != nil {
			respondError(w, http.StatusInternalServerError, fmt.Sprintf("restart failed to reload config: %v", err))
			return
		}
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "restarted",
		"message": "NGateX gateway server restarted & reloaded configuration successfully",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}
