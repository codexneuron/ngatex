// Package rbac implements the three-tier Role-Based Access Control engine.
// Tiers: SuperAdmin, Admin, Viewer.
package rbac

import (
	"net/http"
	"sync"

	"github.com/saim-sahabir/ngatex/internal/auth"
)

// Role represents an RBAC role.
type Role string

const (
	// RoleSuperAdmin has full access to all resources and operations.
	RoleSuperAdmin Role = "SuperAdmin"

	// RoleAdmin can manage routes, services, features, and users.
	RoleAdmin Role = "Admin"

	// RoleViewer has read-only access to all resources.
	RoleViewer Role = "Viewer"
)

// Permission represents an action that can be performed.
type Permission string

const (
	PermRead   Permission = "read"
	PermWrite  Permission = "write"
	PermDelete Permission = "delete"
	PermAdmin  Permission = "admin" // Manage users, RBAC, cluster
)

// RoleConfig represents the configuration layout for a role.
type RoleConfig struct {
	Name        string   `yaml:"name" json:"name"`
	Permissions []string `yaml:"permissions" json:"permissions"`
}

var (
	mu              sync.RWMutex
	rolePermissions = map[Role][]Permission{
		RoleSuperAdmin: {PermRead, PermWrite, PermDelete, PermAdmin},
		RoleAdmin:      {PermRead, PermWrite, PermDelete},
		RoleViewer:     {PermRead},
	}
)

// GetRolePermissions returns a copy of the current role-to-permission mapping.
func GetRolePermissions() map[Role][]Permission {
	mu.RLock()
	defer mu.RUnlock()
	res := make(map[Role][]Permission, len(rolePermissions))
	for k, v := range rolePermissions {
		res[k] = v
	}
	return res
}

// UpdateFromConfig updates the rolePermissions map with custom roles from the config.
func UpdateFromConfig(configRoles []RoleConfig) {
	mu.Lock()
	defer mu.Unlock()

	// Reset/Initialize with default permissions
	rolePermissions = map[Role][]Permission{
		RoleSuperAdmin: {PermRead, PermWrite, PermDelete, PermAdmin},
		RoleAdmin:      {PermRead, PermWrite, PermDelete},
		RoleViewer:     {PermRead},
	}

	for _, cr := range configRoles {
		var perms []Permission
		for _, p := range cr.Permissions {
			perms = append(perms, Permission(p))
		}
		rolePermissions[Role(cr.Name)] = perms
	}
}

// HasPermission checks if the given role has the specified permission.
func HasPermission(role Role, perm Permission) bool {
	mu.RLock()
	defer mu.RUnlock()
	perms, ok := rolePermissions[role]
	if !ok {
		return false
	}
	for _, p := range perms {
		if p == perm {
			return true
		}
	}
	return false
}

// ValidRole checks if the given string is a valid role.
func ValidRole(r string) bool {
	mu.RLock()
	defer mu.RUnlock()
	_, ok := rolePermissions[Role(r)]
	return ok
}

// Middleware returns an HTTP middleware that enforces the required permission.
// It reads the Identity from the request context (set by auth.Middleware)
// and checks if the user's role grants the required permission.
func Middleware(requiredPerm Permission) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identity := auth.IdentityFromContext(r.Context())
			if identity == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if !HasPermission(Role(identity.Role), requiredPerm) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
