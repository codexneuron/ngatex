// Package storage defines the database provider interface and implementations.
// All persistent data (routes, services, users, API keys, audit logs) is
// accessed through this interface, enabling backend-agnostic storage.
package storage

import (
	"context"
	"time"
)

// Config holds database connection configuration.
type Config struct {
	Driver string
	DSN    string
}

// Provider defines the interface for database backends.
// Every implementation (SQLite, PostgreSQL, MySQL, MSSQL) must satisfy this contract.
type Provider interface {
	// Init initializes the database connection.
	Init(ctx context.Context, cfg Config) error

	// Close shuts down the database connection.
	Close() error

	// Migrate runs database schema migrations.
	Migrate(ctx context.Context) error

	// --- Route CRUD ---

	// ListRoutes returns all stored routes.
	ListRoutes(ctx context.Context) ([]RouteRecord, error)

	// GetRoute returns a route by ID.
	GetRoute(ctx context.Context, id string) (*RouteRecord, error)

	// CreateRoute inserts a new route.
	CreateRoute(ctx context.Context, route *RouteRecord) error

	// UpdateRoute updates an existing route.
	UpdateRoute(ctx context.Context, route *RouteRecord) error

	// DeleteRoute removes a route by ID.
	DeleteRoute(ctx context.Context, id string) error

	// --- Service CRUD ---

	// ListServices returns all stored services.
	ListServices(ctx context.Context) ([]ServiceRecord, error)

	// GetService returns a service by ID.
	GetService(ctx context.Context, id string) (*ServiceRecord, error)

	// CreateService inserts a new service.
	CreateService(ctx context.Context, service *ServiceRecord) error

	// UpdateService updates an existing service.
	UpdateService(ctx context.Context, service *ServiceRecord) error

	// DeleteService removes a service by ID.
	DeleteService(ctx context.Context, id string) error

	// --- User CRUD ---

	// ListUsers returns all users.
	ListUsers(ctx context.Context) ([]UserRecord, error)

	// GetUser returns a user by ID.
	GetUser(ctx context.Context, id string) (*UserRecord, error)

	// GetUserByUsername returns a user by username.
	GetUserByUsername(ctx context.Context, username string) (*UserRecord, error)

	// CreateUser inserts a new user.
	CreateUser(ctx context.Context, user *UserRecord) error

	// UpdateUser updates an existing user.
	UpdateUser(ctx context.Context, user *UserRecord) error

	// DeleteUser removes a user by ID.
	DeleteUser(ctx context.Context, id string) error

	// --- API Key CRUD ---

	// ListAPIKeys returns all API keys.
	ListAPIKeys(ctx context.Context) ([]APIKeyRecord, error)

	// GetAPIKeyByKey returns an API key record by the key value.
	GetAPIKeyByKey(ctx context.Context, key string) (*APIKeyRecord, error)

	// CreateAPIKey inserts a new API key.
	CreateAPIKey(ctx context.Context, apiKey *APIKeyRecord) error

	// RevokeAPIKey revokes an API key by ID.
	RevokeAPIKey(ctx context.Context, id string) error

	// --- Project CRUD ---

	// ListProjects returns all projects.
	ListProjects(ctx context.Context) ([]ProjectRecord, error)

	// GetProject returns a project by ID.
	GetProject(ctx context.Context, id string) (*ProjectRecord, error)

	// CreateProject inserts a new project.
	CreateProject(ctx context.Context, project *ProjectRecord) error

	// UpdateProject updates an existing project.
	UpdateProject(ctx context.Context, project *ProjectRecord) error

	// DeleteProject removes a project by ID.
	DeleteProject(ctx context.Context, id string) error

	// --- Audit Log ---

	// InsertAuditLog records an audit event.
	InsertAuditLog(ctx context.Context, entry *AuditLogEntry) error

	// ListAuditLogs returns audit log entries, newest first, up to limit.
	ListAuditLogs(ctx context.Context, limit int) ([]AuditLogEntry, error)

	// ListAuditLogsFiltered returns audit log entries matching the given filter.
	ListAuditLogsFiltered(ctx context.Context, filter AuditLogFilter) ([]AuditLogEntry, error)
}

// AuditLogFilter specifies criteria for filtering audit log entries.
type AuditLogFilter struct {
	Limit  int       // Maximum number of entries to return. 0 = default (100).
	Action string    // Filter by action (e.g. "route.create"). Empty = all.
	Actor  string    // Filter by actor username. Empty = all.
	Since  time.Time // Only entries after this time. Zero = no time filter.
}

// ProjectRecord is the database representation of a workspace project.
type ProjectRecord struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RouteRecord is the database representation of a gateway route.
type RouteRecord struct {
	ID              string    `json:"id"`
	ProjectID       string    `json:"project_id"`
	Path            string    `json:"path"`
	Methods         string    `json:"methods"` // Comma-separated, e.g. "GET,POST"
	Upstream        string    `json:"upstream"`
	StripPrefix     bool      `json:"strip_prefix"`
	Version         string    `json:"version"`
	TimeoutMs       int       `json:"timeout_ms"`
	ManageRedirects bool      `json:"manage_redirects"`
	RateLimitRPS    int       `json:"rate_limit_rps"`
	RateLimitBurst  int       `json:"rate_limit_burst"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ServiceRecord is the database representation of an upstream service.
type ServiceRecord struct {
	ID           string    `json:"id"`
	ProjectID    string    `json:"project_id"`
	Name         string    `json:"name"`
	Endpoints    string    `json:"endpoints"` // JSON-encoded []EndpointRecord
	LoadBalancer string    `json:"load_balancer"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// UserRecord is the database representation of a user.
type UserRecord struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"password_hash"`
	Role         string    `json:"role"` // SuperAdmin | Admin | Viewer
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// APIKeyRecord is the database representation of an API key.
type APIKeyRecord struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Key       string    `json:"key"` // The actual key value (hashed in production)
	Name      string    `json:"name"`
	UserID    string    `json:"user_id"`
	Revoked   bool      `json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

// AuditLogEntry is the database representation of an audit event.
type AuditLogEntry struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Actor     string    `json:"actor"`    // User or system that performed the action
	Action    string    `json:"action"`   // e.g. "route.create", "config.reload"
	Resource  string    `json:"resource"` // e.g. "route:abc-123"
	Detail    string    `json:"detail"`   // JSON or text description
	IP        string    `json:"ip"`
}
