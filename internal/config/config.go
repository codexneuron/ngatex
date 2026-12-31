package config

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// Manager holds the active configuration and supports atomic reads.
// Configuration priority (highest to lowest):
//  1. Environment Variables (NGATEX_ prefix)
//  2. Runtime Overrides (Management UI / CLI --runtime)
//  3. Config File (YAML/JSON)
//  4. Defaults
type Manager struct {
	mu              sync.RWMutex
	active          Config
	runtimeOverride Config // Layer 2: Management UI / CLI --runtime writes
	fileConfig      Config // Layer 3: from file
	filePath        string
}

// NewManager creates a configuration manager and loads the initial config
// from the given file path, merging with defaults and environment overrides.
func NewManager(filePath string) (*Manager, error) {
	m := &Manager{
		filePath: filePath,
	}
	if err := m.Load(); err != nil {
		return nil, err
	}
	return m, nil
}

// Get returns a read-only copy of the active configuration.
func (m *Manager) Get() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.active
}

// Load reads the configuration file and resolves the 4-tier priority.
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Start with defaults (layer 4).
	cfg := Defaults()

	// Layer 3: merge config file on top of defaults.
	if m.filePath != "" {
		if err := EnsureConfigFile(m.filePath); err != nil {
			return fmt.Errorf("config: create default file %q: %w", m.filePath, err)
		}
		fileCfg, err := loadFile(m.filePath)
		if err != nil {
			return fmt.Errorf("config: load file %q: %w", m.filePath, err)
		}
		m.fileConfig = fileCfg
		mergeConfig(&cfg, &fileCfg)
	}

	// Layer 2: merge runtime overrides.
	mergeConfig(&cfg, &m.runtimeOverride)

	// Layer 1: apply environment variable overrides (highest priority).
	applyEnvOverrides(&cfg)

	m.active = cfg
	return nil
}

// SetRuntimeOverride applies a runtime override (Management UI or CLI --runtime)
// and re-resolves the configuration.
func (m *Manager) SetRuntimeOverride(apply func(cfg *Config)) {
	m.mu.Lock()
	apply(&m.runtimeOverride)
	m.mu.Unlock()
	// Re-resolve after override change (safe to call, acquires its own lock).
	_ = m.Load()
}

// Save updates active config, writes it to disk, and reloads.
func (m *Manager) Save(cfg Config) error {
	m.mu.Lock()
	m.active = cfg
	path := m.filePath
	m.mu.Unlock()

	if path != "" {
		if err := SaveConfig(path, cfg); err != nil {
			return err
		}
	}
	return m.Load()
}

// FilePath returns the configuration file path.
func (m *Manager) FilePath() string {
	return m.filePath
}

// SaveConfig serializes the given Config struct as YAML (or JSON if path ends with .json)
// and writes it to the specified file path.
func SaveConfig(path string, cfg Config) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create config dir: %w", err)
		}
	}

	var data []byte
	var err error

	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".json" {
		data, err = json.MarshalIndent(cfg, "", "  ")
	} else {
		data, err = yaml.Marshal(cfg)
	}
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write config file %q: %w", path, err)
	}

	return nil
}

// loadFile reads a YAML or JSON file and unmarshals it into a Config.
func loadFile(path string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read file: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("parse yaml: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("parse json: %w", err)
		}
	default:
		// Try YAML first, fall back to JSON.
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			if err2 := json.Unmarshal(data, &cfg); err2 != nil {
				return cfg, fmt.Errorf("unable to parse config as YAML (%v) or JSON (%v)", err, err2)
			}
		}
	}

	return cfg, nil
}

// mergeConfig overlays non-zero values from src onto dst.
// Only scalar fields with non-zero values are overwritten.
func mergeConfig(dst, src *Config) {
	// Server
	if src.Server.Host != "" {
		dst.Server.Host = src.Server.Host
	}
	if src.Server.Port != 0 {
		dst.Server.Port = src.Server.Port
	}
	if src.Server.AdminPort != 0 {
		dst.Server.AdminPort = src.Server.AdminPort
	}
	if src.Server.GracefulTimeout != 0 {
		dst.Server.GracefulTimeout = src.Server.GracefulTimeout
	}

	// Database
	if src.Database.Driver != "" {
		dst.Database.Driver = src.Database.Driver
	}
	if src.Database.DSN != "" {
		dst.Database.DSN = src.Database.DSN
	}

	// Cache
	if src.Cache.Driver != "" {
		dst.Cache.Driver = src.Cache.Driver
	}
	if src.Cache.RedisURL != "" {
		dst.Cache.RedisURL = src.Cache.RedisURL
	}

	// Logging
	if src.Logging.Level != "" {
		dst.Logging.Level = src.Logging.Level
	}
	if src.Logging.Format != "" {
		dst.Logging.Format = src.Logging.Format
	}

	// TLS
	if src.TLS.Enabled {
		dst.TLS.Enabled = true
	}
	if src.TLS.CertFile != "" {
		dst.TLS.CertFile = src.TLS.CertFile
	}
	if src.TLS.KeyFile != "" {
		dst.TLS.KeyFile = src.TLS.KeyFile
	}
	if src.TLS.AutoCert {
		dst.TLS.AutoCert = true
	}

	// Discovery
	if src.Discovery.Driver != "" {
		dst.Discovery.Driver = src.Discovery.Driver
	}
	if src.Discovery.Address != "" {
		dst.Discovery.Address = src.Discovery.Address
	}

	// Routes: replace entirely if provided
	if len(src.Routes) > 0 {
		dst.Routes = src.Routes
	}

	// Services: replace entirely if provided
	if len(src.Services) > 0 {
		dst.Services = src.Services
	}

	// Roles: replace entirely if provided
	if len(src.Roles) > 0 {
		dst.Roles = src.Roles
	}

	// Features — merge each sub-struct
	mergeRateLimit(&dst.Features.RateLimit, &src.Features.RateLimit)
	mergeCircuitBreaker(&dst.Features.CircuitBreaker, &src.Features.CircuitBreaker)
	mergeRetry(&dst.Features.Retry, &src.Features.Retry)
	mergeTimeout(&dst.Features.Timeout, &src.Features.Timeout)
	mergeCORS(&dst.Features.CORS, &src.Features.CORS)
	mergeCompression(&dst.Features.Compression, &src.Features.Compression)

	// Auth
	if src.Auth.JWT.Enabled {
		dst.Auth.JWT = src.Auth.JWT
	}
	if src.Auth.OAuth2.Enabled {
		dst.Auth.OAuth2 = src.Auth.OAuth2
	}
	if src.Auth.APIKey.Enabled {
		dst.Auth.APIKey = src.Auth.APIKey
	}
	if src.Auth.MTLS.Enabled {
		dst.Auth.MTLS = src.Auth.MTLS
	}
}

func mergeRateLimit(dst, src *RateLimitConfig) {
	if src.Enabled {
		dst.Enabled = true
	}
	if src.RequestsPerSecond != 0 {
		dst.RequestsPerSecond = src.RequestsPerSecond
	}
	if src.Burst != 0 {
		dst.Burst = src.Burst
	}
	if src.TrustProxy {
		dst.TrustProxy = true
	}
}

func mergeCircuitBreaker(dst, src *CircuitBreakerConfig) {
	if src.Enabled {
		dst.Enabled = true
	}
	if src.Threshold != 0 {
		dst.Threshold = src.Threshold
	}
	if src.Timeout != "" {
		dst.Timeout = src.Timeout
	}
}

func mergeRetry(dst, src *RetryConfig) {
	if src.Enabled {
		dst.Enabled = true
	}
	if src.MaxRetries != 0 {
		dst.MaxRetries = src.MaxRetries
	}
	if src.Backoff != "" {
		dst.Backoff = src.Backoff
	}
}

func mergeTimeout(dst, src *TimeoutConfig) {
	if src.Enabled {
		dst.Enabled = true
	}
	if src.DefaultMs != 0 {
		dst.DefaultMs = src.DefaultMs
	}
}

func mergeCORS(dst, src *CORSConfig) {
	if src.Enabled {
		dst.Enabled = true
	}
	if len(src.AllowedOrigins) > 0 {
		dst.AllowedOrigins = src.AllowedOrigins
	}
	if len(src.AllowedMethods) > 0 {
		dst.AllowedMethods = src.AllowedMethods
	}
	if len(src.AllowedHeaders) > 0 {
		dst.AllowedHeaders = src.AllowedHeaders
	}
	if src.MaxAge != 0 {
		dst.MaxAge = src.MaxAge
	}
}

func mergeCompression(dst, src *CompressionConfig) {
	if src.Enabled {
		dst.Enabled = true
	}
	if src.MinLength != 0 {
		dst.MinLength = src.MinLength
	}
}

// applyEnvOverrides reads NGATEX_* environment variables and overrides
// the matching config values. This is the highest priority layer.
func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("NGATEX_SERVER_HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v := os.Getenv("NGATEX_SERVER_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = port
		}
	}
	if v := os.Getenv("NGATEX_DATABASE_DRIVER"); v != "" {
		cfg.Database.Driver = v
	}
	if v := os.Getenv("NGATEX_DATABASE_DSN"); v != "" {
		cfg.Database.DSN = v
	}
	if v := os.Getenv("NGATEX_CACHE_DRIVER"); v != "" {
		cfg.Cache.Driver = v
	}
	if v := os.Getenv("NGATEX_CACHE_REDIS_URL"); v != "" {
		cfg.Cache.RedisURL = v
	}
	if v := os.Getenv("NGATEX_LOG_LEVEL"); v != "" {
		cfg.Logging.Level = v
	}
	if v := os.Getenv("NGATEX_LOG_FORMAT"); v != "" {
		cfg.Logging.Format = v
	}
}

// EnsureConfigFile checks if the target config file exists on disk.
// If it does not exist, it creates any missing parent directories and
// writes a clean default YAML configuration file.
func EnsureConfigFile(path string) error {
	if path == "" {
		return nil
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		dir := filepath.Dir(path)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return err
			}
		}
		defaultYAML := `# NGateX API Gateway Default Configuration
server:
  host: "0.0.0.0"
  port: 8080
  admin_port: 8081
  graceful_timeout: 15

database:
  driver: "sqlite"
  dsn: "ngatex.db"

cache:
  driver: "memory"

tls:
  enabled: false
  auto_cert: false

routes:
  - id: "demo-route"
    path: "/api/v1/demo/*"
    methods: ["GET", "POST"]
    upstream: "http://httpbin.org"
    strip_prefix: true
    version: "v1"

services:
  - id: "demo-service"
    name: "demo-backend"
    load_balancer: "round_robin"
    endpoints:
      - address: "httpbin.org"
        port: 80
`
		return os.WriteFile(path, []byte(defaultYAML), 0644)
	}
	return nil
}

// ValidatePort checks if a port is within the valid TCP port range (1-65535).
func ValidatePort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("port %d is out of valid range (1-65535)", port)
	}
	return nil
}

// ValidateServerPorts checks that gateway and admin ports are valid and not in conflict.
func ValidateServerPorts(gatewayPort, adminPort int) error {
	if err := ValidatePort(gatewayPort); err != nil {
		return fmt.Errorf("invalid public gateway port: %w", err)
	}
	if adminPort != 0 {
		if err := ValidatePort(adminPort); err != nil {
			return fmt.Errorf("invalid admin port: %w", err)
		}
		if gatewayPort == adminPort {
			return fmt.Errorf("gateway port and admin port cannot be the same (%d)", gatewayPort)
		}
	}
	return nil
}

// CheckPortAvailable tests whether a TCP port can be bound on the host.
func CheckPortAvailable(host string, port int) error {
	if err := ValidatePort(port); err != nil {
		return err
	}
	addr := fmt.Sprintf("%s:%d", host, port)
	if host == "" || host == "0.0.0.0" {
		addr = fmt.Sprintf(":%d", port)
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("port %d is not available: %w", port, err)
	}
	_ = l.Close()
	return nil
}

