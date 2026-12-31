package uiapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/saim-sahabir/ngatex/internal/auth/rbac"
)

// handleListRoles returns all roles and their permissions.
func (s *Server) handleListRoles(w http.ResponseWriter, r *http.Request) {
	rolesMap := rbac.GetRolePermissions()
	var list []rbac.RoleConfig
	for role, perms := range rolesMap {
		var permStrs []string
		for _, p := range perms {
			permStrs = append(permStrs, string(p))
		}
		list = append(list, rbac.RoleConfig{
			Name:        string(role),
			Permissions: permStrs,
		})
	}
	respondJSON(w, http.StatusOK, list)
}

// handleSaveRole updates or creates a role.
func (s *Server) handleSaveRole(w http.ResponseWriter, r *http.Request) {
	var req rbac.RoleConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "role name is required")
		return
	}

	roleName := req.Name

	// Load configuration
	cfg := s.configMgr.Get()

	// Find if role exists
	found := false
	for i, r := range cfg.Roles {
		if strings.EqualFold(r.Name, roleName) {
			cfg.Roles[i].Permissions = req.Permissions
			found = true
			break
		}
	}

	if !found {
		cfg.Roles = append(cfg.Roles, req)
	}

	// Save configuration (triggers hot reload)
	if err := s.configMgr.Save(cfg); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Immediately sync RBAC in-memory state so the list endpoint is up to date
	rbac.UpdateFromConfig(cfg.Roles)

	s.writeAudit(r, "role.save", "role:"+roleName, "Saved role permissions: "+strings.Join(req.Permissions, ", "))
	respondJSON(w, http.StatusOK, map[string]string{"status": "success"})
}

// handleDeleteRole deletes a role.
func (s *Server) handleDeleteRole(w http.ResponseWriter, r *http.Request) {
	roleName := chi.URLParam(r, "name")
	if roleName == "" {
		respondError(w, http.StatusBadRequest, "role name is required")
		return
	}

	// Protect default roles from being deleted
	if roleName == "SuperAdmin" || roleName == "Admin" || roleName == "Viewer" {
		respondError(w, http.StatusForbidden, "cannot delete system default roles")
		return
	}

	// Load configuration
	cfg := s.configMgr.Get()

	// Remove from cfg.Roles
	newRoles := []rbac.RoleConfig{}
	found := false
	for _, r := range cfg.Roles {
		if strings.EqualFold(r.Name, roleName) {
			found = true
			continue
		}
		newRoles = append(newRoles, r)
	}

	if !found {
		respondError(w, http.StatusNotFound, "role not found")
		return
	}

	cfg.Roles = newRoles

	// Save configuration (triggers hot reload)
	if err := s.configMgr.Save(cfg); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Immediately sync RBAC in-memory state
	rbac.UpdateFromConfig(cfg.Roles)

	s.writeAudit(r, "role.delete", "role:"+roleName, "Deleted role")
	respondJSON(w, http.StatusOK, map[string]string{"status": "success"})
}
