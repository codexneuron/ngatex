package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaults(t *testing.T) {
	cfg := Defaults()

	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected default host 0.0.0.0, got %s", cfg.Server.Host)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Database.Driver != "sqlite" {
		t.Errorf("expected default db driver sqlite, got %s", cfg.Database.Driver)
	}
	if cfg.Cache.Driver != "memory" {
		t.Errorf("expected default cache driver memory, got %s", cfg.Cache.Driver)
	}
	if cfg.Logging.Level != "info" {
		t.Errorf("expected default log level info, got %s", cfg.Logging.Level)
	}
	if cfg.Features.RateLimit.RequestsPerSecond != 100 {
		t.Errorf("expected default rate limit 100 rps, got %d", cfg.Features.RateLimit.RequestsPerSecond)
	}
	if cfg.Features.RateLimit.Burst != 200 {
		t.Errorf("expected default burst 200, got %d", cfg.Features.RateLimit.Burst)
	}
	if cfg.Features.Timeout.DefaultMs != 30000 {
		t.Errorf("expected default timeout 30000ms, got %d", cfg.Features.Timeout.DefaultMs)
	}
}

func TestLoadYAMLConfig(t *testing.T) {
	// Write a temporary YAML config.
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	yamlContent := `
server:
  host: "127.0.0.1"
  port: 9090
database:
  driver: "postgres"
  dsn: "postgres://localhost/ngatex"
cache:
  driver: "redis"
  redis_url: "redis://localhost:6379"
logging:
  level: "debug"
  format: "text"
routes:
  - id: "test-route"
    path: "/api/*"
    methods: ["GET", "POST"]
    upstream: "http://localhost:3000"
    strip_prefix: true
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	mgr, err := NewManager(cfgPath)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	cfg := mgr.Get()

	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %s", cfg.Server.Host)
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}
	if cfg.Database.Driver != "postgres" {
		t.Errorf("expected driver postgres, got %s", cfg.Database.Driver)
	}
	if cfg.Cache.Driver != "redis" {
		t.Errorf("expected cache redis, got %s", cfg.Cache.Driver)
	}
	if cfg.Logging.Level != "debug" {
		t.Errorf("expected log level debug, got %s", cfg.Logging.Level)
	}
	if len(cfg.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(cfg.Routes))
	}
	if cfg.Routes[0].ID != "test-route" {
		t.Errorf("expected route id test-route, got %s", cfg.Routes[0].ID)
	}
	if cfg.Routes[0].Upstream != "http://localhost:3000" {
		t.Errorf("expected upstream http://localhost:3000, got %s", cfg.Routes[0].Upstream)
	}
	if !cfg.Routes[0].StripPrefix {
		t.Error("expected strip_prefix to be true")
	}
}

func TestLoadJSONConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")

	jsonContent := `{
		"server": {"host": "0.0.0.0", "port": 7070},
		"database": {"driver": "mysql"},
		"routes": [
			{"id": "json-route", "path": "/v1/*", "upstream": "http://backend:8080"}
		]
	}`
	if err := os.WriteFile(cfgPath, []byte(jsonContent), 0644); err != nil {
		t.Fatal(err)
	}

	mgr, err := NewManager(cfgPath)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	cfg := mgr.Get()
	if cfg.Server.Port != 7070 {
		t.Errorf("expected port 7070, got %d", cfg.Server.Port)
	}
	if cfg.Database.Driver != "mysql" {
		t.Errorf("expected driver mysql, got %s", cfg.Database.Driver)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].ID != "json-route" {
		t.Errorf("unexpected routes: %+v", cfg.Routes)
	}
}

func TestEnvVarOverride(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	yamlContent := `
server:
  host: "127.0.0.1"
  port: 8080
database:
  driver: "sqlite"
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Set env vars (highest priority).
	t.Setenv("NGATEX_SERVER_PORT", "4444")
	t.Setenv("NGATEX_DATABASE_DRIVER", "postgres")

	mgr, err := NewManager(cfgPath)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	cfg := mgr.Get()
	if cfg.Server.Port != 4444 {
		t.Errorf("expected env override port 4444, got %d", cfg.Server.Port)
	}
	if cfg.Database.Driver != "postgres" {
		t.Errorf("expected env override driver postgres, got %s", cfg.Database.Driver)
	}
}

func TestRuntimeOverride(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	yamlContent := `
server:
  port: 8080
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	mgr, err := NewManager(cfgPath)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	// Apply runtime override.
	mgr.SetRuntimeOverride(func(cfg *Config) {
		cfg.Server.Port = 9999
	})

	cfg := mgr.Get()
	if cfg.Server.Port != 9999 {
		t.Errorf("expected runtime override port 9999, got %d", cfg.Server.Port)
	}
}

func TestConfigPriority(t *testing.T) {
	// Verify: Env Vars > Runtime Override > Config File > Defaults
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	yamlContent := `
server:
  host: "file-host"
  port: 1111
database:
  driver: "mysql"
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Env var overrides database driver.
	t.Setenv("NGATEX_DATABASE_DRIVER", "mssql")

	mgr, err := NewManager(cfgPath)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	// Runtime override changes the port.
	mgr.SetRuntimeOverride(func(cfg *Config) {
		cfg.Server.Port = 2222
	})

	cfg := mgr.Get()

	// Host comes from config file (no env var, no runtime override).
	if cfg.Server.Host != "file-host" {
		t.Errorf("expected host from file, got %s", cfg.Server.Host)
	}
	// Port comes from runtime override.
	if cfg.Server.Port != 2222 {
		t.Errorf("expected port from runtime override (2222), got %d", cfg.Server.Port)
	}
	// Database driver comes from env var (highest priority).
	if cfg.Database.Driver != "mssql" {
		t.Errorf("expected driver from env var (mssql), got %s", cfg.Database.Driver)
	}
	// Cache driver comes from defaults (not set anywhere else).
	if cfg.Cache.Driver != "memory" {
		t.Errorf("expected cache driver from defaults (memory), got %s", cfg.Cache.Driver)
	}
}

func TestHotReload(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	initialYAML := `
server:
  port: 8080
routes:
  - id: "route-1"
    path: "/api/*"
    upstream: "http://localhost:3000"
`
	if err := os.WriteFile(cfgPath, []byte(initialYAML), 0644); err != nil {
		t.Fatal(err)
	}

	mgr, err := NewManager(cfgPath)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	cfg := mgr.Get()
	if len(cfg.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(cfg.Routes))
	}

	// Simulate config file change.
	updatedYAML := `
server:
  port: 9090
routes:
  - id: "route-1"
    path: "/api/*"
    upstream: "http://localhost:3000"
  - id: "route-2"
    path: "/v2/*"
    upstream: "http://localhost:4000"
`
	if err := os.WriteFile(cfgPath, []byte(updatedYAML), 0644); err != nil {
		t.Fatal(err)
	}

	// Manually trigger reload (the watcher does this automatically).
	if err := mgr.Load(); err != nil {
		t.Fatalf("reload failed: %v", err)
	}

	cfg = mgr.Get()
	if cfg.Server.Port != 9090 {
		t.Errorf("expected reloaded port 9090, got %d", cfg.Server.Port)
	}
	if len(cfg.Routes) != 2 {
		t.Fatalf("expected 2 routes after reload, got %d", len(cfg.Routes))
	}
	if cfg.Routes[1].ID != "route-2" {
		t.Errorf("expected second route id route-2, got %s", cfg.Routes[1].ID)
	}
}

func TestPortValidation(t *testing.T) {
	// Test ValidatePort
	if err := ValidatePort(8080); err != nil {
		t.Errorf("expected 8080 to be valid, got: %v", err)
	}
	if err := ValidatePort(0); err == nil {
		t.Error("expected port 0 to be invalid")
	}
	if err := ValidatePort(70000); err == nil {
		t.Error("expected port 70000 to be invalid")
	}

	// Test ValidateServerPorts
	if err := ValidateServerPorts(8080, 8081); err != nil {
		t.Errorf("expected 8080 and 8081 to be valid server ports: %v", err)
	}
	if err := ValidateServerPorts(8080, 8080); err == nil {
		t.Error("expected identical gateway and admin ports to fail validation")
	}
	if err := ValidateServerPorts(-1, 8081); err == nil {
		t.Error("expected negative gateway port to fail validation")
	}

	// Test CheckPortAvailable for unused high port
	if err := CheckPortAvailable("127.0.0.1", 59876); err != nil {
		t.Errorf("expected port 59876 to be available, got: %v", err)
	}
}

