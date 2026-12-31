package uiapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/saim-sahabir/ngatex/internal/auth"
	"github.com/saim-sahabir/ngatex/internal/cache"
	"github.com/saim-sahabir/ngatex/internal/config"
	"github.com/saim-sahabir/ngatex/internal/gateway/features"
	"github.com/saim-sahabir/ngatex/internal/gateway/features/ratelimit"
	"github.com/saim-sahabir/ngatex/internal/storage"
)

func setupTestServer(t *testing.T) *Server {
	t.Helper()

	ctx := context.Background()

	// In-memory SQLite store.
	store := storage.NewSQLiteProvider()
	if err := store.Init(ctx, storage.Config{DSN: ":memory:"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	// Memory cache.
	cacheP, _ := cache.NewMemoryProvider()
	t.Cleanup(func() { cacheP.Close() })

	// Config manager.
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	configYAML := "server:\n  port: 8080\ndatabase:\n  driver: sqlite\n  dsn: \":memory:\"\n"
	os.WriteFile(cfgPath, []byte(configYAML), 0644)
	cfgMgr, err := config.NewManager(cfgPath)
	if err != nil {
		t.Fatalf("failed to create config manager in test setup: %v", err)
	}

	// Feature registry.
	reg := features.NewRegistry()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	return NewServer(ServerConfig{
		Store:     store,
		Cache:     cacheP,
		ConfigMgr: cfgMgr,
		Registry:  reg,
		AuthChain: nil, // No auth for tests.
		Logger:    logger,
	})
}

func TestHealthEndpoint(t *testing.T) {
	srv := setupTestServer(t)

	req := httptest.NewRequest("GET", "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var body map[string]string
	json.NewDecoder(rec.Body).Decode(&body)
	if body["status"] != "healthy" {
		t.Errorf("expected healthy, got %s", body["status"])
	}
}

func TestRouteCRUDAPI(t *testing.T) {
	srv := setupTestServer(t)

	// Create.
	routeJSON := `{"id":"r1","path":"/api/*","methods":"GET,POST","upstream":"http://localhost:3000"}`
	req := httptest.NewRequest("POST", "/api/v1/routes", bytes.NewBufferString(routeJSON))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("create: expected 201, got %d, body: %s", rec.Code, rec.Body.String())
	}

	// List.
	req = httptest.NewRequest("GET", "/api/v1/routes", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("list: expected 200, got %d", rec.Code)
	}
	var routes []storage.RouteRecord
	json.NewDecoder(rec.Body).Decode(&routes)
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}

	// Get by ID.
	req = httptest.NewRequest("GET", "/api/v1/routes/r1", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("get: expected 200, got %d", rec.Code)
	}

	// Update.
	updateJSON := `{"path":"/v2/*","upstream":"http://localhost:4000","methods":"GET"}`
	req = httptest.NewRequest("PUT", "/api/v1/routes/r1", bytes.NewBufferString(updateJSON))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("update: expected 200, got %d", rec.Code)
	}

	// Delete.
	req = httptest.NewRequest("DELETE", "/api/v1/routes/r1", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("delete: expected 204, got %d", rec.Code)
	}

	// Get after delete → 404.
	req = httptest.NewRequest("GET", "/api/v1/routes/r1", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("get after delete: expected 404, got %d", rec.Code)
	}
}

func TestServiceCRUDAPI(t *testing.T) {
	srv := setupTestServer(t)

	svcJSON := `{"id":"svc1","name":"backend","endpoints":"[]","load_balancer":"round_robin"}`
	req := httptest.NewRequest("POST", "/api/v1/services", bytes.NewBufferString(svcJSON))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("create service: expected 201, got %d, body: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest("GET", "/api/v1/services", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("list services: expected 200, got %d", rec.Code)
	}
}

func TestFeatureListAPI(t *testing.T) {
	srv := setupTestServer(t)

	// Register a feature in registry
	srv.registry.Register(ratelimit.New(10, 20))

	// List
	req := httptest.NewRequest("GET", "/api/v1/features", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// Disable
	req = httptest.NewRequest("PUT", "/api/v1/features/rate_limit/disable", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("disable feature expected 200, got %d", rec.Code)
	}

	// Enable
	req = httptest.NewRequest("PUT", "/api/v1/features/rate_limit/enable", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("enable feature expected 200, got %d", rec.Code)
	}

	// Configure
	configJSON := `{"requests_per_second": 50, "burst": 100}`
	req = httptest.NewRequest("PUT", "/api/v1/features/rate_limit/config", bytes.NewBufferString(configJSON))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("configure feature expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestConfigAPI(t *testing.T) {
	srv := setupTestServer(t)

	// GET
	req := httptest.NewRequest("GET", "/api/v1/config", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// PUT update server config
	updateJSON := `{"server":{"host":"127.0.0.1","port":9090}}`
	req = httptest.NewRequest("PUT", "/api/v1/config", bytes.NewBufferString(updateJSON))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("update config expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	// POST reload
	req = httptest.NewRequest("POST", "/api/v1/config/reload", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("reload config expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestStatusAPI(t *testing.T) {
	srv := setupTestServer(t)

	req := httptest.NewRequest("GET", "/api/v1/status", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var status map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&status)
	if status["status"] != "running" {
		t.Errorf("expected status running, got %v", status["status"])
	}
}

func TestAuditLogAPI(t *testing.T) {
	srv := setupTestServer(t)

	// Insert an audit log first.
	srv.store.InsertAuditLog(context.Background(), &storage.AuditLogEntry{
		ID:     "log1",
		Actor:  "admin",
		Action: "test",
	})

	req := httptest.NewRequest("GET", "/api/v1/audit", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

func TestNotFound(t *testing.T) {
	srv := setupTestServer(t)

	req := httptest.NewRequest("GET", "/api/v1/routes/nonexistent", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestSetupAndAuthAPI(t *testing.T) {
	srv := setupTestServer(t)

	// 1. Check setup status (should be true initially)
	req := httptest.NewRequest("GET", "/api/v1/setup/status", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var res map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&res)
	if res["setup_required"] != true {
		t.Errorf("expected setup_required: true, got %v", res["setup_required"])
	}

	// 2. Perform initial setup
	setupBody := `{"username":"admin","password":"secretpassword"}`
	req = httptest.NewRequest("POST", "/api/v1/setup", bytes.NewBufferString(setupBody))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup failed, expected 201, got %d, body: %s", rec.Code, rec.Body.String())
	}
	var setupRes map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&setupRes)
	token, _ := setupRes["token"].(string)
	if token == "" {
		t.Errorf("expected token in setup response")
	}

	// 3. Setup status should now be false
	req = httptest.NewRequest("GET", "/api/v1/setup/status", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var res2 map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&res2)
	if res2["setup_required"] != false {
		t.Errorf("expected setup_required: false after setup, got %v", res2["setup_required"])
	}

	// 4. Test Login
	loginBody := `{"username":"admin","password":"secretpassword"}`
	req = httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBufferString(loginBody))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed, expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	// 5. Test Invalid Login
	badLogin := `{"username":"admin","password":"wrongpassword"}`
	req = httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBufferString(badLogin))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for wrong password, got %d", rec.Code)
	}
}

func TestFullConfigAndUpdateAllSections(t *testing.T) {
	srv := setupTestServer(t)

	fullUpdateJSON := `{
		"server": {"host": "0.0.0.0", "port": 8080, "admin_port": 8081, "graceful_timeout": 15},
		"database": {"driver": "sqlite", "dsn": "test.db"},
		"cache": {"driver": "memory", "redis_url": "redis://localhost:6379"},
		"logging": {"level": "debug", "format": "json"},
		"tls": {"enabled": true, "auto_cert": false, "cert_file": "cert.pem", "key_file": "key.pem"},
		"discovery": {"driver": "consul", "address": "127.0.0.1:8500"},
		"features": {
			"rate_limit": {"enabled": true, "requests_per_second": 150, "burst": 300},
			"circuit_breaker": {"enabled": true, "threshold": 10, "timeout": "45s"}
		},
		"auth": {
			"jwt": {"enabled": true, "secret": "my-secret", "algorithm": "HS256"},
			"api_key": {"enabled": true, "header_name": "X-Custom-Key"}
		}
	}`

	req := httptest.NewRequest("PUT", "/api/v1/config", bytes.NewBufferString(fullUpdateJSON))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	// Verify updated state via GET /api/v1/config
	req = httptest.NewRequest("GET", "/api/v1/config", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var cfg config.Config
	json.NewDecoder(rec.Body).Decode(&cfg)

	if cfg.Logging.Level != "debug" {
		t.Errorf("expected log level debug, got %s", cfg.Logging.Level)
	}
	if cfg.TLS.Enabled != true || cfg.TLS.CertFile != "cert.pem" {
		t.Errorf("expected TLS enabled with cert.pem, got %+v", cfg.TLS)
	}
	if cfg.Features.RateLimit.RequestsPerSecond != 150 {
		t.Errorf("expected rate_limit rps 150, got %d", cfg.Features.RateLimit.RequestsPerSecond)
	}
	if cfg.Auth.APIKey.HeaderName != "X-Custom-Key" {
		t.Errorf("expected api_key header X-Custom-Key, got %s", cfg.Auth.APIKey.HeaderName)
	}
}

func TestPoliciesAndCertificatesEndpoints(t *testing.T) {
	srv := setupTestServer(t)

	req := httptest.NewRequest("GET", "/api/v1/policies", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("policies: expected 200, got %d", rec.Code)
	}

	req = httptest.NewRequest("GET", "/api/v1/certificates", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("certificates: expected 200, got %d", rec.Code)
	}
}

func TestValidatePortEndpoint(t *testing.T) {
	srv := setupTestServer(t)

	// Valid port check
	req := httptest.NewRequest("GET", "/api/v1/config/validate-port?port=9999&admin_port=9998", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var res map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&res)
	if res["valid"] != true {
		t.Errorf("expected valid: true, got %v", res)
	}

	// Invalid port check (out of range)
	req = httptest.NewRequest("GET", "/api/v1/config/validate-port?port=99999", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resInvalid map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resInvalid)
	if resInvalid["valid"] != false {
		t.Errorf("expected valid: false for out of range port, got %v", resInvalid)
	}

	// Identical ports check
	req = httptest.NewRequest("GET", "/api/v1/config/validate-port?port=8080&admin_port=8080", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var resConflict map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resConflict)
	if resConflict["valid"] != false {
		t.Errorf("expected valid: false for identical ports, got %v", resConflict)
	}
}

func TestRestartSystemEndpoint(t *testing.T) {
	srv := setupTestServer(t)

	req := httptest.NewRequest("POST", "/api/v1/system/restart", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for system restart, got %d", rec.Code)
	}
	var res map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&res)
	if res["status"] != "restarted" {
		t.Errorf("expected status: restarted, got %v", res["status"])
	}
}

func TestObservabilityEndpoints(t *testing.T) {
	srv := setupTestServer(t)

	// Test GET traces
	req := httptest.NewRequest("GET", "/api/traces", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for GET traces, got %d", rec.Code)
	}

	// Test GET metrics summary
	req = httptest.NewRequest("GET", "/api/metrics/summary", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for GET metrics summary, got %d", rec.Code)
	}
}

func TestUserValidation(t *testing.T) {
	srv := setupTestServer(t)

	// Setup status is true first
	req := httptest.NewRequest("GET", "/api/v1/setup/status", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var statusRes map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&statusRes)
	if statusRes["setup_required"] != true {
		t.Errorf("expected setup_required to be true, got %v", statusRes)
	}

	// Setup with invalid username
	setupJSON := `{"username":"a","password":"validpassword"}`
	req = httptest.NewRequest("POST", "/api/v1/setup", bytes.NewBufferString(setupJSON))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for short username setup, got %d", rec.Code)
	}

	// Setup with invalid password
	setupJSON = `{"username":"validuser","password":"123"}`
	req = httptest.NewRequest("POST", "/api/v1/setup", bytes.NewBufferString(setupJSON))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for short password setup, got %d", rec.Code)
	}

	// Successful setup
	setupJSON = `{"username":"superadmin","password":"supersecretpassword"}`
	req = httptest.NewRequest("POST", "/api/v1/setup", bytes.NewBufferString(setupJSON))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("expected 201 for valid setup, got %d", rec.Code)
	}

	// Create user with invalid role
	userJSON := `{"username":"regularuser","password_hash":"validpassword","role":"InvalidRole"}`
	req = httptest.NewRequest("POST", "/api/v1/users", bytes.NewBufferString(userJSON))
	ctx := auth.WithIdentity(req.Context(), &auth.Identity{
		ID:       "admin-1",
		Username: "admin",
		Role:     "SuperAdmin",
	})
	req = req.WithContext(ctx)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid role, got %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestBackupAndRestore(t *testing.T) {
	srv := setupTestServer(t)

	// List backups initially empty
	req := httptest.NewRequest("GET", "/api/v1/backup", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// Create backup
	req = httptest.NewRequest("POST", "/api/v1/backup/create", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body: %s", rec.Code, rec.Body.String())
	}
	var res map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&res)
	filename := res["filename"].(string)

	// List backups should contain created backup
	req = httptest.NewRequest("GET", "/api/v1/backup", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var list []map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&list)
	if len(list) != 1 {
		t.Errorf("expected 1 backup, got %d", len(list))
	}

	// Restore backup
	req = httptest.NewRequest("POST", "/api/v1/backup/restore/"+filename, nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 for restore, got %d", rec.Code)
	}

	// Delete backup
	req = httptest.NewRequest("DELETE", "/api/v1/backup/"+filename, nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 for delete, got %d", rec.Code)
	}

	// Clean up any files left in case delete failed
	_ = os.Remove(filename)
}

func TestPoliciesUpdate(t *testing.T) {
	srv := setupTestServer(t)

	// Update policies
	policyJSON := `{"tls":{"enabled":true,"cert_file":"mycert.pem","key_file":"mykey.pem","auto_cert":false},"auth":{"jwt":{"enabled":true,"secret":"newjwtsecret"}}}`
	req := httptest.NewRequest("PUT", "/api/v1/policies", bytes.NewBufferString(policyJSON))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	// Verify policies updated in config manager
	cfg := srv.configMgr.Get()
	if !cfg.TLS.Enabled || cfg.TLS.CertFile != "mycert.pem" {
		t.Errorf("expected TLS to be enabled and cert_file mycert.pem, got %v", cfg.TLS)
	}
	if !cfg.Auth.JWT.Enabled || cfg.Auth.JWT.Secret != "newjwtsecret" {
		t.Errorf("expected JWT enabled and secret newjwtsecret, got %v", cfg.Auth.JWT)
	}

	// Update rate limits
	rlJSON := `{"enabled":true,"requests_per_second":123,"burst":456,"trust_proxy":true}`
	req = httptest.NewRequest("PUT", "/api/v1/ratelimits", bytes.NewBufferString(rlJSON))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	cfg = srv.configMgr.Get()
	if cfg.Features.RateLimit.RequestsPerSecond != 123 || cfg.Features.RateLimit.Burst != 456 || !cfg.Features.RateLimit.TrustProxy {
		t.Errorf("expected rate limits to be updated, got %v", cfg.Features.RateLimit)
	}
}




