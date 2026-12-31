package rbac

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/saim-sahabir/ngatex/internal/auth"
)

func TestRoleConstants(t *testing.T) {
	if RoleSuperAdmin != "SuperAdmin" {
		t.Errorf("expected SuperAdmin, got %s", RoleSuperAdmin)
	}
	if RoleAdmin != "Admin" {
		t.Errorf("expected Admin, got %s", RoleAdmin)
	}
	if RoleViewer != "Viewer" {
		t.Errorf("expected Viewer, got %s", RoleViewer)
	}
}

func TestHasPermission(t *testing.T) {
	tests := []struct {
		role Role
		perm Permission
		want bool
	}{
		{RoleSuperAdmin, PermRead, true},
		{RoleSuperAdmin, PermWrite, true},
		{RoleSuperAdmin, PermDelete, true},
		{RoleSuperAdmin, PermAdmin, true},
		{RoleAdmin, PermRead, true},
		{RoleAdmin, PermWrite, true},
		{RoleAdmin, PermDelete, true},
		{RoleAdmin, PermAdmin, false},
		{RoleViewer, PermRead, true},
		{RoleViewer, PermWrite, false},
		{RoleViewer, PermDelete, false},
		{RoleViewer, PermAdmin, false},
		{Role("Unknown"), PermRead, false},
	}

	for _, tc := range tests {
		t.Run(string(tc.role)+"/"+string(tc.perm), func(t *testing.T) {
			got := HasPermission(tc.role, tc.perm)
			if got != tc.want {
				t.Errorf("HasPermission(%s, %s) = %v, want %v", tc.role, tc.perm, got, tc.want)
			}
		})
	}
}

func TestValidRole(t *testing.T) {
	if !ValidRole("SuperAdmin") {
		t.Error("SuperAdmin should be valid")
	}
	if !ValidRole("Admin") {
		t.Error("Admin should be valid")
	}
	if !ValidRole("Viewer") {
		t.Error("Viewer should be valid")
	}
	if ValidRole("Hacker") {
		t.Error("Hacker should not be valid")
	}
}

func TestRBACMiddlewareAllowed(t *testing.T) {
	mw := Middleware(PermWrite)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Admin has write permission.
	id := &auth.Identity{ID: "u1", Role: "Admin"}
	ctx := auth.WithIdentity(context.Background(), id)
	req := httptest.NewRequest("POST", "/", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 for Admin with write, got %d", rec.Code)
	}
}

func TestRBACMiddlewareForbidden(t *testing.T) {
	mw := Middleware(PermWrite)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Viewer does NOT have write permission → 403.
	id := &auth.Identity{ID: "u2", Role: "Viewer"}
	ctx := auth.WithIdentity(context.Background(), id)
	req := httptest.NewRequest("POST", "/", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403 for Viewer with write, got %d", rec.Code)
	}
}

func TestRBACMiddlewareNoIdentity(t *testing.T) {
	mw := Middleware(PermRead)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// No identity in context → 401.
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for no identity, got %d", rec.Code)
	}
}

func TestRBACAdminPermission(t *testing.T) {
	// Only SuperAdmin has PermAdmin.
	mw := Middleware(PermAdmin)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// SuperAdmin → allowed.
	id := &auth.Identity{ID: "u1", Role: "SuperAdmin"}
	ctx := auth.WithIdentity(context.Background(), id)
	req := httptest.NewRequest("POST", "/", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 for SuperAdmin with admin perm, got %d", rec.Code)
	}

	// Admin → forbidden.
	id2 := &auth.Identity{ID: "u2", Role: "Admin"}
	ctx2 := auth.WithIdentity(context.Background(), id2)
	req2 := httptest.NewRequest("POST", "/", nil).WithContext(ctx2)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusForbidden {
		t.Errorf("expected 403 for Admin with admin perm, got %d", rec2.Code)
	}
}
