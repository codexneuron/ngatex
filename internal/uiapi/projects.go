package uiapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/saim-sahabir/ngatex/internal/storage"
)

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := s.store.ListProjects(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, projects)
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	project, err := s.store.GetProject(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if project == nil {
		respondError(w, http.StatusNotFound, "project not found")
		return
	}
	respondJSON(w, http.StatusOK, project)
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var project storage.ProjectRecord
	if err := json.NewDecoder(r.Body).Decode(&project); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	project.ID = strings.TrimSpace(project.ID)
	project.Name = strings.TrimSpace(project.Name)
	if project.ID == "" || project.Name == "" {
		respondError(w, http.StatusBadRequest, "id and name are required")
		return
	}
	if err := s.store.CreateProject(r.Context(), &project); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeAudit(r, "project.create", "project:"+project.ID, fmt.Sprintf("Created project workspace %s (%s)", project.Name, project.ID))
	respondJSON(w, http.StatusCreated, project)
}

func (s *Server) handleUpdateProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var project storage.ProjectRecord
	if err := json.NewDecoder(r.Body).Decode(&project); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	project.ID = id
	project.Name = strings.TrimSpace(project.Name)
	if project.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if err := s.store.UpdateProject(r.Context(), &project); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeAudit(r, "project.update", "project:"+id, fmt.Sprintf("Updated project workspace name to %s", project.Name))
	respondJSON(w, http.StatusOK, project)
}

func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "default" {
		respondError(w, http.StatusBadRequest, "cannot delete default project")
		return
	}
	if err := s.store.DeleteProject(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeAudit(r, "project.delete", "project:"+id, fmt.Sprintf("Deleted project workspace %s", id))
	respondJSON(w, http.StatusOK, map[string]string{"message": "project deleted"})
}
