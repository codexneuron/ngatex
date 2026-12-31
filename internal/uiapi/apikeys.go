package uiapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/saim-sahabir/ngatex/internal/storage"
)

func (s *Server) handleListAPIKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := s.store.ListAPIKeys(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	projectID := r.URL.Query().Get("project_id")
	if projectID != "" {
		filtered := []storage.APIKeyRecord{}
		for _, k := range keys {
			if k.ProjectID == projectID {
				filtered = append(filtered, k)
			}
		}
		respondJSON(w, http.StatusOK, filtered)
		return
	}
	respondJSON(w, http.StatusOK, keys)
}

func (s *Server) handleCreateAPIKey(w http.ResponseWriter, r *http.Request) {
	var key storage.APIKeyRecord
	if err := json.NewDecoder(r.Body).Decode(&key); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if key.ID == "" {
		key.ID = fmt.Sprintf("ak-%d", time.Now().UnixNano())
	}
	if err := s.store.CreateAPIKey(r.Context(), &key); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, key)
}

func (s *Server) handleRevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.store.RevokeAPIKey(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}
