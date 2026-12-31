package client

import (
	"time"
)

// HealthStatus represents the health check response.
type HealthStatus struct {
	Status string `json:"status"`
	Time   string `json:"time"`
}

// SystemStatus represents detailed runtime status of the gateway.
type SystemStatus struct {
	Status    string                 `json:"status"`
	Time      string                 `json:"time"`
	Version   string                 `json:"version"`
	PublicURL string                 `json:"public_url,omitempty"`
	AdminURL  string                 `json:"admin_url,omitempty"`
	Server    map[string]interface{} `json:"server,omitempty"`
	Database  string                 `json:"database,omitempty"`
	Cache     string                 `json:"cache,omitempty"`
	Routes    int                    `json:"routes,omitempty"`
}

// MetricsSummary represents aggregate runtime metrics.
type MetricsSummary struct {
	TotalRequests int64   `json:"total_requests"`
	ActiveConns   int64   `json:"active_connections"`
	ErrorCount    int64   `json:"error_count"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
	P95LatencyMs  float64 `json:"p95_latency_ms"`
	P99LatencyMs  float64 `json:"p99_latency_ms"`
	UptimeSeconds int64   `json:"uptime_seconds"`
}

// Route represents a proxy route in NGateX.
type Route struct {
	ID              string    `json:"id"`
	ProjectID       string    `json:"project_id,omitempty"`
	Path            string    `json:"path"`
	Methods         string    `json:"methods"` // Comma-separated or JSON list
	Upstream        string    `json:"upstream"`
	StripPrefix     bool      `json:"strip_prefix"`
	Version         string    `json:"version,omitempty"`
	TimeoutMs       int       `json:"timeout_ms,omitempty"`
	ManageRedirects bool      `json:"manage_redirects,omitempty"`
	RateLimitRPS    int       `json:"rate_limit_rps,omitempty"`
	RateLimitBurst  int       `json:"rate_limit_burst,omitempty"`
	CreatedAt       time.Time `json:"created_at,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`
}

// Service represents an upstream backend service.
type Service struct {
	ID           string    `json:"id"`
	ProjectID    string    `json:"project_id,omitempty"`
	Name         string    `json:"name"`
	Endpoints    string    `json:"endpoints"` // JSON-encoded string
	LoadBalancer string    `json:"load_balancer,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
	UpdatedAt    time.Time `json:"updated_at,omitempty"`
}

// Endpoint represents a single backend host:port.
type Endpoint struct {
	Address string `json:"address"`
	Port    int    `json:"port"`
	Weight  int    `json:"weight,omitempty"`
}

// User represents a gateway management user.
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"password_hash,omitempty"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
	UpdatedAt    time.Time `json:"updated_at,omitempty"`
}

// CreateUserRequest payload for user creation.
type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// UpdateUserRequest payload for updating a user.
type UpdateUserRequest struct {
	Password string `json:"password,omitempty"`
	Role     string `json:"role,omitempty"`
}

// LoginRequest credentials.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse response.
type LoginResponse struct {
	Token    string                 `json:"token"`
	Status   string                 `json:"status,omitempty"`
	Message  string                 `json:"message,omitempty"`
	Username string                 `json:"username,omitempty"`
	Role     string                 `json:"role,omitempty"`
	User     map[string]interface{} `json:"user,omitempty"`
}

// RoleInfo represents a role definition.
type RoleInfo struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

// APIKey represents an API key record.
type APIKey struct {
	ID        string    `json:"id"`
	Key       string    `json:"key,omitempty"`
	Role      string    `json:"role"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// CreateAPIKeyRequest payload.
type CreateAPIKeyRequest struct {
	Role      string `json:"role"`
	ExpiresIn string `json:"expires_in,omitempty"` // e.g. "720h"
}

// Project represents a workspace project namespace.
type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

// FeatureStatus represents a registered feature node.
type FeatureStatus struct {
	Name        string                 `json:"name"`
	Enabled     bool                   `json:"enabled"`
	Description string                 `json:"description,omitempty"`
	Config      map[string]interface{} `json:"config,omitempty"`
}

// AuditLogEntry represents an audit trail record.
type AuditLogEntry struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	Detail    string    `json:"detail"`
	IP        string    `json:"ip"`
}

// AuditLogFilter specifies filter criteria for audit logs.
type AuditLogFilter struct {
	Limit  int    `json:"limit,omitempty"`
	Action string `json:"action,omitempty"`
	Actor  string `json:"actor,omitempty"`
}

// BackupEntry represents a saved backup snapshot.
type BackupEntry struct {
	Filename  string    `json:"filename"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}
