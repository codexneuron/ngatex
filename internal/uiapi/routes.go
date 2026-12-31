package uiapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/saim-sahabir/ngatex/internal/config"
	"github.com/saim-sahabir/ngatex/internal/storage"
)

func (s *Server) handleListRoutes(w http.ResponseWriter, r *http.Request) {
	routes, err := s.store.ListRoutes(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	projectID := r.URL.Query().Get("project_id")
	if projectID != "" {
		filtered := []storage.RouteRecord{}
		for _, rt := range routes {
			if rt.ProjectID == projectID {
				filtered = append(filtered, rt)
			}
		}
		respondJSON(w, http.StatusOK, filtered)
		return
	}
	respondJSON(w, http.StatusOK, routes)
}

func (s *Server) handleGetRoute(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	route, err := s.store.GetRoute(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if route == nil {
		respondError(w, http.StatusNotFound, "route not found")
		return
	}
	respondJSON(w, http.StatusOK, route)
}

func (s *Server) handleCreateRoute(w http.ResponseWriter, r *http.Request) {
	var route storage.RouteRecord
	if err := json.NewDecoder(r.Body).Decode(&route); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	route.Path = strings.TrimSpace(route.Path)
	if route.Path != "" && !strings.HasPrefix(route.Path, "/") {
		route.Path = "/" + route.Path
	}
	if route.ID == "" || route.Path == "" || route.Upstream == "" {
		respondError(w, http.StatusBadRequest, "id, path, and upstream are required")
		return
	}
	if err := s.store.CreateRoute(r.Context(), &route); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeAudit(r, "route.create", "route:"+route.ID, fmt.Sprintf("Created route matched to path %s targeting upstream %s", route.Path, route.Upstream))
	_ = s.syncRoutesToConfig(r.Context())
	respondJSON(w, http.StatusCreated, route)
}

func (s *Server) handleUpdateRoute(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var route storage.RouteRecord
	if err := json.NewDecoder(r.Body).Decode(&route); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	route.ID = id
	route.Path = strings.TrimSpace(route.Path)
	if route.Path != "" && !strings.HasPrefix(route.Path, "/") {
		route.Path = "/" + route.Path
	}
	if err := s.store.UpdateRoute(r.Context(), &route); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeAudit(r, "route.update", "route:"+route.ID, fmt.Sprintf("Updated route matched to path %s targeting upstream %s", route.Path, route.Upstream))
	_ = s.syncRoutesToConfig(r.Context())
	respondJSON(w, http.StatusOK, route)
}

func (s *Server) handleDeleteRoute(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.store.DeleteRoute(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeAudit(r, "route.delete", "route:"+id, fmt.Sprintf("Deleted route %s", id))
	_ = s.syncRoutesToConfig(r.Context())
	respondJSON(w, http.StatusNoContent, nil)
}

func (s *Server) syncRoutesToConfig(ctx context.Context) error {
	if s.configMgr == nil || s.store == nil {
		return nil
	}
	dbRoutes, err := s.store.ListRoutes(ctx)
	if err != nil {
		return err
	}
	cfg := s.configMgr.Get()
	var newRoutes []config.RouteConfig
	for _, r := range dbRoutes {
		var methods []string
		if r.Methods != "" {
			parts := strings.Split(r.Methods, ",")
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if p != "" {
					methods = append(methods, p)
				}
			}
		}
		newRoutes = append(newRoutes, config.RouteConfig{
			ID:              r.ID,
			ProjectID:       r.ProjectID,
			Path:            r.Path,
			Methods:         methods,
			Upstream:        r.Upstream,
			StripPrefix:     r.StripPrefix,
			Version:         r.Version,
			TimeoutMs:       r.TimeoutMs,
			ManageRedirects: r.ManageRedirects,
			RateLimitRPS:    r.RateLimitRPS,
			RateLimitBurst:  r.RateLimitBurst,
		})
	}
	cfg.Routes = newRoutes
	return s.configMgr.Save(cfg)
}
