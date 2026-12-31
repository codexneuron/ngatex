package storage

import (
	"context"
	"testing"
)

// TestSQLiteRouteCRUD tests the full route lifecycle on SQLite.
func TestSQLiteRouteCRUD(t *testing.T) {
	ctx := context.Background()
	p := NewSQLiteProvider()

	if err := p.Init(ctx, Config{Driver: "sqlite", DSN: ":memory:"}); err != nil {
		t.Fatalf("init: %v", err)
	}
	defer p.Close()

	// Create.
	route := &RouteRecord{
		ID:              "r1",
		Path:            "/api/*",
		Methods:         "GET,POST",
		Upstream:        "http://localhost:3000",
		ManageRedirects: true,
	}
	if err := p.CreateRoute(ctx, route); err != nil {
		t.Fatalf("create route: %v", err)
	}

	// List.
	routes, err := p.ListRoutes(ctx)
	if err != nil {
		t.Fatalf("list routes: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}
	if routes[0].ID != "r1" {
		t.Errorf("expected ID r1, got %s", routes[0].ID)
	}
	if !routes[0].ManageRedirects {
		t.Errorf("expected ManageRedirects true, got false")
	}

	// Get.
	got, err := p.GetRoute(ctx, "r1")
	if err != nil {
		t.Fatalf("get route: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil route")
	}
	if got.Upstream != "http://localhost:3000" {
		t.Errorf("expected upstream http://localhost:3000, got %s", got.Upstream)
	}
	if !got.ManageRedirects {
		t.Errorf("expected ManageRedirects true, got false")
	}

	// Update.
	got.Upstream = "http://localhost:4000"
	got.ManageRedirects = false
	if err := p.UpdateRoute(ctx, got); err != nil {
		t.Fatalf("update route: %v", err)
	}
	updated, _ := p.GetRoute(ctx, "r1")
	if updated.Upstream != "http://localhost:4000" {
		t.Errorf("expected updated upstream, got %s", updated.Upstream)
	}
	if updated.ManageRedirects {
		t.Errorf("expected updated ManageRedirects false, got true")
	}

	// Delete.
	if err := p.DeleteRoute(ctx, "r1"); err != nil {
		t.Fatalf("delete route: %v", err)
	}
	deleted, _ := p.GetRoute(ctx, "r1")
	if deleted != nil {
		t.Error("expected nil after delete")
	}
}

// TestSQLiteServiceCRUD tests service CRUD operations.
func TestSQLiteServiceCRUD(t *testing.T) {
	ctx := context.Background()
	p := NewSQLiteProvider()
	if err := p.Init(ctx, Config{DSN: ":memory:"}); err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	svc := &ServiceRecord{
		ID:           "svc1",
		Name:         "backend-api",
		Endpoints:    `[{"address":"10.0.0.1","port":8080}]`,
		LoadBalancer: "round_robin",
	}
	if err := p.CreateService(ctx, svc); err != nil {
		t.Fatal(err)
	}

	services, _ := p.ListServices(ctx)
	if len(services) != 1 || services[0].Name != "backend-api" {
		t.Errorf("unexpected services: %+v", services)
	}

	got, _ := p.GetService(ctx, "svc1")
	if got == nil || got.LoadBalancer != "round_robin" {
		t.Error("unexpected service get result")
	}

	got.LoadBalancer = "least_connections"
	p.UpdateService(ctx, got)
	updated, _ := p.GetService(ctx, "svc1")
	if updated.LoadBalancer != "least_connections" {
		t.Error("update failed")
	}

	p.DeleteService(ctx, "svc1")
	deleted, _ := p.GetService(ctx, "svc1")
	if deleted != nil {
		t.Error("expected nil after delete")
	}
}

// TestSQLiteUserCRUD tests user CRUD operations.
func TestSQLiteUserCRUD(t *testing.T) {
	ctx := context.Background()
	p := NewSQLiteProvider()
	if err := p.Init(ctx, Config{DSN: ":memory:"}); err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	user := &UserRecord{
		ID:           "u1",
		Username:     "admin",
		PasswordHash: "hashed_pw",
		Role:         "SuperAdmin",
	}
	if err := p.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}

	byUsername, _ := p.GetUserByUsername(ctx, "admin")
	if byUsername == nil || byUsername.Role != "SuperAdmin" {
		t.Error("get by username failed")
	}

	users, _ := p.ListUsers(ctx)
	if len(users) != 1 {
		t.Errorf("expected 1 user, got %d", len(users))
	}

	byUsername.Role = "Admin"
	p.UpdateUser(ctx, byUsername)
	updated, _ := p.GetUser(ctx, "u1")
	if updated.Role != "Admin" {
		t.Error("update failed")
	}

	p.DeleteUser(ctx, "u1")
	deleted, _ := p.GetUser(ctx, "u1")
	if deleted != nil {
		t.Error("expected nil after delete")
	}
}

// TestSQLiteAPIKeyCRUD tests API key operations.
func TestSQLiteAPIKeyCRUD(t *testing.T) {
	ctx := context.Background()
	p := NewSQLiteProvider()
	if err := p.Init(ctx, Config{DSN: ":memory:"}); err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	// Create a user first (foreign key).
	p.CreateUser(ctx, &UserRecord{ID: "u1", Username: "testuser", PasswordHash: "hash", Role: "Admin"})

	apiKey := &APIKeyRecord{
		ID:     "ak1",
		Key:    "secret-key-123",
		Name:   "test-key",
		UserID: "u1",
	}
	if err := p.CreateAPIKey(ctx, apiKey); err != nil {
		t.Fatal(err)
	}

	got, _ := p.GetAPIKeyByKey(ctx, "secret-key-123")
	if got == nil || got.Name != "test-key" {
		t.Error("get by key failed")
	}
	if got.Revoked {
		t.Error("expected not revoked")
	}

	keys, _ := p.ListAPIKeys(ctx)
	if len(keys) != 1 {
		t.Errorf("expected 1 key, got %d", len(keys))
	}

	p.RevokeAPIKey(ctx, "ak1")
	revoked, _ := p.GetAPIKeyByKey(ctx, "secret-key-123")
	if !revoked.Revoked {
		t.Error("expected revoked after revoke")
	}
}

// TestSQLiteAuditLog tests audit log operations.
func TestSQLiteAuditLog(t *testing.T) {
	ctx := context.Background()
	p := NewSQLiteProvider()
	if err := p.Init(ctx, Config{DSN: ":memory:"}); err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	entry := &AuditLogEntry{
		ID:       "log1",
		Actor:    "admin",
		Action:   "route.create",
		Resource: "route:r1",
		Detail:   `{"path":"/api/*"}`,
		IP:       "127.0.0.1",
	}
	if err := p.InsertAuditLog(ctx, entry); err != nil {
		t.Fatal(err)
	}

	logs, _ := p.ListAuditLogs(ctx, 10)
	if len(logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(logs))
	}
	if logs[0].Action != "route.create" {
		t.Errorf("expected action route.create, got %s", logs[0].Action)
	}
}

// TestStorageFactory tests the provider factory function.
func TestStorageFactory(t *testing.T) {
	tests := []struct {
		driver  string
		wantErr bool
	}{
		{"sqlite", false},
		{"postgres", false},
		{"mysql", false},
		{"mssql", false},
		{"unknown", true},
	}

	for _, tc := range tests {
		t.Run(tc.driver, func(t *testing.T) {
			p, err := NewProvider(tc.driver)
			if tc.wantErr {
				if err == nil {
					t.Error("expected error for unknown driver")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if p == nil {
					t.Error("expected non-nil provider")
				}
			}
		})
	}
}

// TestProviderSwitching verifies that switching drivers gives different implementations.
func TestProviderSwitching(t *testing.T) {
	sqliteP, _ := NewProvider("sqlite")
	pgP, _ := NewProvider("postgres")

	if _, ok := sqliteP.(*SQLiteProvider); !ok {
		t.Error("expected SQLiteProvider for sqlite driver")
	}
	if _, ok := pgP.(*PostgresProvider); !ok {
		t.Error("expected PostgresProvider for postgres driver")
	}
}
