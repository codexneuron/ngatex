package uiapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/saim-sahabir/ngatex/internal/config"
	"github.com/saim-sahabir/ngatex/internal/storage"
)

func (s *Server) handleListServices(w http.ResponseWriter, r *http.Request) {
	services, err := s.store.ListServices(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	projectID := r.URL.Query().Get("project_id")
	if projectID != "" {
		filtered := []storage.ServiceRecord{}
		for _, svc := range services {
			if svc.ProjectID == projectID {
				filtered = append(filtered, svc)
			}
		}
		respondJSON(w, http.StatusOK, filtered)
		return
	}
	respondJSON(w, http.StatusOK, services)
}

func (s *Server) handleGetService(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	svc, err := s.store.GetService(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if svc == nil {
		respondError(w, http.StatusNotFound, "service not found")
		return
	}
	respondJSON(w, http.StatusOK, svc)
}

func (s *Server) handleCreateService(w http.ResponseWriter, r *http.Request) {
	var svc storage.ServiceRecord
	if err := json.NewDecoder(r.Body).Decode(&svc); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if svc.ID == "" || svc.Name == "" {
		respondError(w, http.StatusBadRequest, "id and name are required")
		return
	}
	if err := s.store.CreateService(r.Context(), &svc); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeAudit(r, "service.create", "service:"+svc.ID, fmt.Sprintf("Created upstream service %s with name %s", svc.ID, svc.Name))
	_ = s.syncServicesToConfig(r.Context())
	respondJSON(w, http.StatusCreated, svc)
}

func (s *Server) handleUpdateService(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var svc storage.ServiceRecord
	if err := json.NewDecoder(r.Body).Decode(&svc); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	svc.ID = id
	if err := s.store.UpdateService(r.Context(), &svc); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeAudit(r, "service.update", "service:"+svc.ID, fmt.Sprintf("Updated upstream service %s with name %s", svc.ID, svc.Name))
	_ = s.syncServicesToConfig(r.Context())
	respondJSON(w, http.StatusOK, svc)
}

func (s *Server) handleDeleteService(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.store.DeleteService(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeAudit(r, "service.delete", "service:"+id, fmt.Sprintf("Deleted upstream service %s", id))
	_ = s.syncServicesToConfig(r.Context())
	respondJSON(w, http.StatusNoContent, nil)
}

func (s *Server) syncServicesToConfig(ctx context.Context) error {
	if s.configMgr == nil || s.store == nil {
		return nil
	}
	dbServices, err := s.store.ListServices(ctx)
	if err != nil {
		return err
	}
	cfg := s.configMgr.Get()
	var newServices []config.ServiceConfig
	for _, svc := range dbServices {
		var endpoints []config.EndpointConfig
		if svc.Endpoints != "" {
			_ = json.Unmarshal([]byte(svc.Endpoints), &endpoints)
		}
		newServices = append(newServices, config.ServiceConfig{
			ID:           svc.ID,
			ProjectID:    svc.ProjectID,
			Name:         svc.Name,
			LoadBalancer: svc.LoadBalancer,
			Endpoints:    endpoints,
		})
	}
	cfg.Services = newServices
	return s.configMgr.Save(cfg)
}
