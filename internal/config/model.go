// Package config implements configuration loading (YAML/JSON),
// hot reload via file watching, and the 4-tier priority resolution.
package config

import "github.com/saim-sahabir/ngatex/internal/auth/rbac"

// Config is the top-level gateway configuration.
type Config struct {
	Server    ServerConfig    `yaml:"server" json:"server"`
	Database  DatabaseConfig  `yaml:"database" json:"database"`
	Cache     CacheConfig     `yaml:"cache" json:"cache"`
	Routes    []RouteConfig   `yaml:"routes" json:"routes"`
	Services  []ServiceConfig `yaml:"services" json:"services"`
	Logging   LoggingConfig   `yaml:"logging" json:"logging"`
	TLS       TLSConfig       `yaml:"tls" json:"tls"`
	Discovery DiscoveryConfig `yaml:"discovery" json:"discovery"`
	Features  FeaturesConfig  `yaml:"features" json:"features"`
	Auth      AuthConfig      `yaml:"auth" json:"auth"`
	Roles     []rbac.RoleConfig `yaml:"roles,omitempty" json:"roles,omitempty"`
}

// ServerConfig holds server listener settings.
type ServerConfig struct {
	Host      string `yaml:"host" json:"host"`
	Port      int    `yaml:"port" json:"port"`
	Ports     []int  `yaml:"ports" json:"ports"` // Support multiple listening ports
	AdminPort int    `yaml:"admin_port" json:"admin_port"`
	// GracefulTimeout is the duration in seconds to wait for in-flight requests on shutdown.
	GracefulTimeout int `yaml:"graceful_timeout" json:"graceful_timeout"`
}

// DatabaseConfig holds database provider settings.
type DatabaseConfig struct {
	Driver string `yaml:"driver" json:"driver"` // sqlite | postgres | mysql | mssql
	DSN    string `yaml:"dsn" json:"dsn"`
}

// CacheConfig holds cache provider settings.
type CacheConfig struct {
	Driver   string `yaml:"driver" json:"driver"` // memory | redis
	RedisURL string `yaml:"redis_url,omitempty" json:"redis_url,omitempty"`
}

// RouteConfig holds a single route definition.
type RouteConfig struct {
	ID              string   `yaml:"id" json:"id"`
	ProjectID       string   `yaml:"project_id,omitempty" json:"project_id,omitempty"`
	Path            string   `yaml:"path" json:"path"`
	Methods         []string `yaml:"methods" json:"methods"`
	Upstream        string   `yaml:"upstream" json:"upstream"`
	StripPrefix     bool     `yaml:"strip_prefix" json:"strip_prefix"`
	Version         string   `yaml:"version,omitempty" json:"version,omitempty"`
	// TimeoutMs is the per-route upstream timeout in milliseconds. 0 = use global default.
	TimeoutMs       int      `yaml:"timeout_ms,omitempty" json:"timeout_ms,omitempty"`
	ManageRedirects bool     `yaml:"manage_redirects" json:"manage_redirects"`
	// RateLimitRPS is the per-route requests per second limit. 0 = use global setting.
	RateLimitRPS    int      `yaml:"rate_limit_rps,omitempty" json:"rate_limit_rps,omitempty"`
	// RateLimitBurst is the per-route burst size. 0 = use global setting.
	RateLimitBurst  int      `yaml:"rate_limit_burst,omitempty" json:"rate_limit_burst,omitempty"`
}

// ServiceConfig holds an upstream service definition.
type ServiceConfig struct {
	ID           string           `yaml:"id" json:"id"`
	ProjectID    string           `yaml:"project_id,omitempty" json:"project_id,omitempty"`
	Name         string           `yaml:"name" json:"name"`
	Endpoints    []EndpointConfig `yaml:"endpoints" json:"endpoints"`
	// LoadBalancer strategy: round_robin | least_connections | random | weighted
	LoadBalancer string           `yaml:"load_balancer" json:"load_balancer"`
}

// EndpointConfig holds a single upstream endpoint.
type EndpointConfig struct {
	Address string `yaml:"address" json:"address"`
	Port    int    `yaml:"port" json:"port"`
	Weight  int    `yaml:"weight,omitempty" json:"weight,omitempty"`
}

// LoggingConfig holds logging settings.
type LoggingConfig struct {
	Level  string `yaml:"level" json:"level"`   // debug | info | warn | error
	Format string `yaml:"format" json:"format"` // json | text
}

// TLSConfig holds TLS/certificate settings.
type TLSConfig struct {
	Enabled  bool   `yaml:"enabled" json:"enabled"`
	CertFile string `yaml:"cert_file,omitempty" json:"cert_file,omitempty"`
	KeyFile  string `yaml:"key_file,omitempty" json:"key_file,omitempty"`
	AutoCert bool   `yaml:"auto_cert,omitempty" json:"auto_cert,omitempty"`
}

// DiscoveryConfig holds service discovery settings.
type DiscoveryConfig struct {
	Driver string `yaml:"driver" json:"driver"` // static | consul | kubernetes | etcd
	// Address is the discovery backend address (e.g. Consul address).
	Address string `yaml:"address,omitempty" json:"address,omitempty"`
}

// FeaturesConfig holds settings for all gateway feature nodes.
type FeaturesConfig struct {
	RateLimit      RateLimitConfig      `yaml:"rate_limit" json:"rate_limit"`
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker" json:"circuit_breaker"`
	Retry          RetryConfig          `yaml:"retry" json:"retry"`
	Timeout        TimeoutConfig        `yaml:"timeout" json:"timeout"`
	CORS           CORSConfig           `yaml:"cors" json:"cors"`
	Compression    CompressionConfig    `yaml:"compression" json:"compression"`
	Transform      TransformConfig      `yaml:"transform" json:"transform"`
}

// RateLimitConfig holds rate limiting settings.
type RateLimitConfig struct {
	Enabled           bool `yaml:"enabled" json:"enabled"`
	RequestsPerSecond int  `yaml:"requests_per_second" json:"requests_per_second"`
	Burst             int  `yaml:"burst" json:"burst"`
	TrustProxy        bool `yaml:"trust_proxy" json:"trust_proxy"`
}

// CircuitBreakerConfig holds circuit breaker settings.
type CircuitBreakerConfig struct {
	Enabled   bool   `yaml:"enabled" json:"enabled"`
	Threshold int    `yaml:"threshold" json:"threshold"` // Failures before opening
	Timeout   string `yaml:"timeout" json:"timeout"`     // Duration string (e.g. "30s")
}

// RetryConfig holds retry policy settings.
type RetryConfig struct {
	Enabled    bool   `yaml:"enabled" json:"enabled"`
	MaxRetries int    `yaml:"max_retries" json:"max_retries"`
	Backoff    string `yaml:"backoff" json:"backoff"` // fixed | exponential
}

// TimeoutConfig holds global timeout settings.
type TimeoutConfig struct {
	Enabled   bool `yaml:"enabled" json:"enabled"`
	DefaultMs int  `yaml:"default_ms" json:"default_ms"` // Default upstream timeout in ms
}

// CORSConfig holds CORS settings.
type CORSConfig struct {
	Enabled        bool     `yaml:"enabled" json:"enabled"`
	AllowedOrigins []string `yaml:"allowed_origins" json:"allowed_origins"`
	AllowedMethods []string `yaml:"allowed_methods" json:"allowed_methods"`
	AllowedHeaders []string `yaml:"allowed_headers" json:"allowed_headers"`
	MaxAge         int      `yaml:"max_age" json:"max_age"` // Preflight cache duration in seconds
}

// CompressionConfig holds response compression settings.
type CompressionConfig struct {
	Enabled   bool `yaml:"enabled" json:"enabled"`
	MinLength int  `yaml:"min_length" json:"min_length"` // Minimum response size to compress
}

// TransformConfig holds request/response transform settings.
type TransformConfig struct {
	Enabled bool `yaml:"enabled" json:"enabled"`
}

// AuthConfig holds authentication settings.
type AuthConfig struct {
	// Providers lists the active authentication methods.
	JWT    JWTAuthConfig    `yaml:"jwt" json:"jwt"`
	OAuth2 OAuth2AuthConfig `yaml:"oauth2" json:"oauth2"`
	APIKey APIKeyAuthConfig `yaml:"api_key" json:"api_key"`
	MTLS   MTLSAuthConfig   `yaml:"mtls" json:"mtls"`
}

// JWTAuthConfig holds JWT authentication settings.
type JWTAuthConfig struct {
	Enabled   bool   `yaml:"enabled" json:"enabled"`
	Secret    string `yaml:"secret,omitempty" json:"secret,omitempty"`
	JWKSURL   string `yaml:"jwks_url,omitempty" json:"jwks_url,omitempty"`
	Issuer    string `yaml:"issuer,omitempty" json:"issuer,omitempty"`
	Algorithm string `yaml:"algorithm,omitempty" json:"algorithm,omitempty"` // RS256 | ES256 | HS256
}

// OAuth2AuthConfig holds OAuth2 settings.
type OAuth2AuthConfig struct {
	Enabled          bool   `yaml:"enabled" json:"enabled"`
	IntrospectionURL string `yaml:"introspection_url,omitempty" json:"introspection_url,omitempty"`
	ClientID         string `yaml:"client_id,omitempty" json:"client_id,omitempty"`
	ClientSecret     string `yaml:"client_secret,omitempty" json:"client_secret,omitempty"`
}

// APIKeyAuthConfig holds API key authentication settings.
type APIKeyAuthConfig struct {
	Enabled    bool   `yaml:"enabled" json:"enabled"`
	HeaderName string `yaml:"header_name" json:"header_name"` // Header to read the API key from
}

// MTLSAuthConfig holds mTLS settings.
type MTLSAuthConfig struct {
	Enabled  bool   `yaml:"enabled" json:"enabled"`
	CAFile   string `yaml:"ca_file,omitempty" json:"ca_file,omitempty"`
}
