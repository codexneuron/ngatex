package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // Pure Go SQLite driver.
)

// SQLiteProvider implements the storage.Provider interface using SQLite.
type SQLiteProvider struct {
	db *sql.DB
}

// NewSQLiteProvider creates a new uninitialized SQLite provider.
func NewSQLiteProvider() *SQLiteProvider {
	return &SQLiteProvider{}
}

// Init opens the SQLite database and runs migrations.
func (s *SQLiteProvider) Init(ctx context.Context, cfg Config) error {
	dsn := cfg.DSN
	if dsn == "" {
		dsn = "ngatex.db"
	}
	// Enable WAL mode and foreign keys via DSN parameters.
	connStr := fmt.Sprintf("%s?_pragma=journal_mode(wal)&_pragma=foreign_keys(on)", dsn)

	db, err := sql.Open("sqlite", connStr)
	if err != nil {
		return fmt.Errorf("sqlite open: %w", err)
	}

	// Verify connectivity.
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return fmt.Errorf("sqlite ping: %w", err)
	}

	s.db = db
	return s.Migrate(ctx)
}

// Close shuts down the SQLite connection.
func (s *SQLiteProvider) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// Migrate creates all required tables if they don't exist.
func (s *SQLiteProvider) Migrate(ctx context.Context) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS projects (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS routes (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL DEFAULT 'default',
			path TEXT NOT NULL,
			methods TEXT NOT NULL DEFAULT '',
			upstream TEXT NOT NULL,
			strip_prefix INTEGER NOT NULL DEFAULT 0,
			version TEXT NOT NULL DEFAULT '',
			timeout_ms INTEGER NOT NULL DEFAULT 0,
			manage_redirects INTEGER NOT NULL DEFAULT 0,
			rate_limit_rps INTEGER NOT NULL DEFAULT 0,
			rate_limit_burst INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS services (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL DEFAULT 'default',
			name TEXT NOT NULL,
			endpoints TEXT NOT NULL DEFAULT '[]',
			load_balancer TEXT NOT NULL DEFAULT 'round_robin',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'Viewer',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS api_keys (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL DEFAULT 'default',
			key TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL DEFAULT '',
			user_id TEXT NOT NULL,
			revoked INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at DATETIME,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id TEXT PRIMARY KEY,
			timestamp DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			actor TEXT NOT NULL,
			action TEXT NOT NULL,
			resource TEXT NOT NULL DEFAULT '',
			detail TEXT NOT NULL DEFAULT '',
			ip TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_api_keys_key ON api_keys(key)`,
	}

	for _, m := range migrations {
		if _, err := s.db.ExecContext(ctx, m); err != nil {
			return fmt.Errorf("sqlite migrate: %w", err)
		}
	}

	// Insert baseline project.
	_, _ = s.db.ExecContext(ctx, `INSERT OR IGNORE INTO projects (id, name, description) VALUES ('default', 'Default Project', 'Default workspace')`)

	// Ensure columns exist for existing tables (backward compatibility).
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN manage_redirects INTEGER NOT NULL DEFAULT 0`)
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN project_id TEXT NOT NULL DEFAULT 'default'`)
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN rate_limit_rps INTEGER NOT NULL DEFAULT 0`)
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN rate_limit_burst INTEGER NOT NULL DEFAULT 0`)
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE services ADD COLUMN project_id TEXT NOT NULL DEFAULT 'default'`)
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE api_keys ADD COLUMN project_id TEXT NOT NULL DEFAULT 'default'`)

	return nil
}

// --- Route CRUD ---

// ListRoutes returns all stored routes.
func (s *SQLiteProvider) ListRoutes(ctx context.Context) ([]RouteRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, project_id, path, methods, upstream, strip_prefix, version, timeout_ms, manage_redirects, rate_limit_rps, rate_limit_burst, created_at, updated_at FROM routes ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var routes []RouteRecord
	for rows.Next() {
		var r RouteRecord
		var strip, manage int
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.Path, &r.Methods, &r.Upstream, &strip, &r.Version, &r.TimeoutMs, &manage, &r.RateLimitRPS, &r.RateLimitBurst, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		r.StripPrefix = strip != 0
		r.ManageRedirects = manage != 0
		routes = append(routes, r)
	}
	return routes, rows.Err()
}

// GetRoute returns a route by ID.
func (s *SQLiteProvider) GetRoute(ctx context.Context, id string) (*RouteRecord, error) {
	var r RouteRecord
	var strip, manage int
	err := s.db.QueryRowContext(ctx,
		`SELECT id, project_id, path, methods, upstream, strip_prefix, version, timeout_ms, manage_redirects, rate_limit_rps, rate_limit_burst, created_at, updated_at FROM routes WHERE id = ?`, id).
		Scan(&r.ID, &r.ProjectID, &r.Path, &r.Methods, &r.Upstream, &strip, &r.Version, &r.TimeoutMs, &manage, &r.RateLimitRPS, &r.RateLimitBurst, &r.CreatedAt, &r.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.StripPrefix = strip != 0
	r.ManageRedirects = manage != 0
	return &r, nil
}

// CreateRoute inserts a new route.
func (s *SQLiteProvider) CreateRoute(ctx context.Context, route *RouteRecord) error {
	now := time.Now().UTC()
	route.CreatedAt = now
	route.UpdatedAt = now
	if route.ProjectID == "" {
		route.ProjectID = "default"
	}
	strip := 0
	if route.StripPrefix {
		strip = 1
	}
	manage := 0
	if route.ManageRedirects {
		manage = 1
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO routes (id, project_id, path, methods, upstream, strip_prefix, version, timeout_ms, manage_redirects, rate_limit_rps, rate_limit_burst, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		route.ID, route.ProjectID, route.Path, route.Methods, route.Upstream, strip, route.Version, route.TimeoutMs, manage, route.RateLimitRPS, route.RateLimitBurst, route.CreatedAt, route.UpdatedAt)
	return err
}

// UpdateRoute updates an existing route.
func (s *SQLiteProvider) UpdateRoute(ctx context.Context, route *RouteRecord) error {
	route.UpdatedAt = time.Now().UTC()
	if route.ProjectID == "" {
		route.ProjectID = "default"
	}
	strip := 0
	if route.StripPrefix {
		strip = 1
	}
	manage := 0
	if route.ManageRedirects {
		manage = 1
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE routes SET project_id=?, path=?, methods=?, upstream=?, strip_prefix=?, version=?, timeout_ms=?, manage_redirects=?, rate_limit_rps=?, rate_limit_burst=?, updated_at=? WHERE id=?`,
		route.ProjectID, route.Path, route.Methods, route.Upstream, strip, route.Version, route.TimeoutMs, manage, route.RateLimitRPS, route.RateLimitBurst, route.UpdatedAt, route.ID)
	return err
}

// DeleteRoute removes a route by ID.
func (s *SQLiteProvider) DeleteRoute(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM routes WHERE id = ?`, id)
	return err
}

// --- Service CRUD ---

// ListServices returns all stored services.
func (s *SQLiteProvider) ListServices(ctx context.Context) ([]ServiceRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, project_id, name, endpoints, load_balancer, created_at, updated_at FROM services ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []ServiceRecord
	for rows.Next() {
		var svc ServiceRecord
		if err := rows.Scan(&svc.ID, &svc.ProjectID, &svc.Name, &svc.Endpoints, &svc.LoadBalancer, &svc.CreatedAt, &svc.UpdatedAt); err != nil {
			return nil, err
		}
		services = append(services, svc)
	}
	return services, rows.Err()
}

// GetService returns a service by ID.
func (s *SQLiteProvider) GetService(ctx context.Context, id string) (*ServiceRecord, error) {
	var svc ServiceRecord
	err := s.db.QueryRowContext(ctx,
		`SELECT id, project_id, name, endpoints, load_balancer, created_at, updated_at FROM services WHERE id = ?`, id).
		Scan(&svc.ID, &svc.ProjectID, &svc.Name, &svc.Endpoints, &svc.LoadBalancer, &svc.CreatedAt, &svc.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &svc, nil
}

// CreateService inserts a new service.
func (s *SQLiteProvider) CreateService(ctx context.Context, service *ServiceRecord) error {
	now := time.Now().UTC()
	service.CreatedAt = now
	service.UpdatedAt = now
	if service.ProjectID == "" {
		service.ProjectID = "default"
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO services (id, project_id, name, endpoints, load_balancer, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		service.ID, service.ProjectID, service.Name, service.Endpoints, service.LoadBalancer, service.CreatedAt, service.UpdatedAt)
	return err
}

// UpdateService updates an existing service.
func (s *SQLiteProvider) UpdateService(ctx context.Context, service *ServiceRecord) error {
	service.UpdatedAt = time.Now().UTC()
	if service.ProjectID == "" {
		service.ProjectID = "default"
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE services SET project_id=?, name=?, endpoints=?, load_balancer=?, updated_at=? WHERE id=?`,
		service.ProjectID, service.Name, service.Endpoints, service.LoadBalancer, service.UpdatedAt, service.ID)
	return err
}

// DeleteService removes a service by ID.
func (s *SQLiteProvider) DeleteService(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM services WHERE id = ?`, id)
	return err
}

// --- User CRUD ---

// ListUsers returns all users.
func (s *SQLiteProvider) ListUsers(ctx context.Context) ([]UserRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, username, password_hash, role, created_at, updated_at FROM users ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []UserRecord
	for rows.Next() {
		var u UserRecord
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// GetUser returns a user by ID.
func (s *SQLiteProvider) GetUser(ctx context.Context, id string) (*UserRecord, error) {
	var u UserRecord
	err := s.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, role, created_at, updated_at FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// GetUserByUsername returns a user by username.
func (s *SQLiteProvider) GetUserByUsername(ctx context.Context, username string) (*UserRecord, error) {
	var u UserRecord
	err := s.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, role, created_at, updated_at FROM users WHERE username = ?`, username).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// CreateUser inserts a new user.
func (s *SQLiteProvider) CreateUser(ctx context.Context, user *UserRecord) error {
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO users (id, username, password_hash, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		user.ID, user.Username, user.PasswordHash, user.Role, user.CreatedAt, user.UpdatedAt)
	return err
}

// UpdateUser updates an existing user.
func (s *SQLiteProvider) UpdateUser(ctx context.Context, user *UserRecord) error {
	user.UpdatedAt = time.Now().UTC()
	_, err := s.db.ExecContext(ctx,
		`UPDATE users SET username=?, password_hash=?, role=?, updated_at=? WHERE id=?`,
		user.Username, user.PasswordHash, user.Role, user.UpdatedAt, user.ID)
	return err
}

// DeleteUser removes a user by ID.
func (s *SQLiteProvider) DeleteUser(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	return err
}

// --- API Key CRUD ---

// ListAPIKeys returns all API keys.
func (s *SQLiteProvider) ListAPIKeys(ctx context.Context) ([]APIKeyRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, project_id, key, name, user_id, revoked, created_at, expires_at FROM api_keys ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []APIKeyRecord
	for rows.Next() {
		var k APIKeyRecord
		var revoked int
		var expiresAt sql.NullTime
		if err := rows.Scan(&k.ID, &k.ProjectID, &k.Key, &k.Name, &k.UserID, &revoked, &k.CreatedAt, &expiresAt); err != nil {
			return nil, err
		}
		k.Revoked = revoked != 0
		if expiresAt.Valid {
			k.ExpiresAt = expiresAt.Time
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

// GetAPIKeyByKey returns an API key record by the key value.
func (s *SQLiteProvider) GetAPIKeyByKey(ctx context.Context, key string) (*APIKeyRecord, error) {
	var k APIKeyRecord
	var revoked int
	var expiresAt sql.NullTime
	err := s.db.QueryRowContext(ctx,
		`SELECT id, project_id, key, name, user_id, revoked, created_at, expires_at FROM api_keys WHERE key = ?`, key).
		Scan(&k.ID, &k.ProjectID, &k.Key, &k.Name, &k.UserID, &revoked, &k.CreatedAt, &expiresAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	k.Revoked = revoked != 0
	if expiresAt.Valid {
		k.ExpiresAt = expiresAt.Time
	}
	return &k, nil
}

// CreateAPIKey inserts a new API key.
func (s *SQLiteProvider) CreateAPIKey(ctx context.Context, apiKey *APIKeyRecord) error {
	apiKey.CreatedAt = time.Now().UTC()
	if apiKey.ProjectID == "" {
		apiKey.ProjectID = "default"
	}
	var expiresAt sql.NullTime
	if !apiKey.ExpiresAt.IsZero() {
		expiresAt = sql.NullTime{Time: apiKey.ExpiresAt, Valid: true}
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO api_keys (id, project_id, key, name, user_id, revoked, created_at, expires_at) VALUES (?, ?, ?, ?, ?, 0, ?, ?)`,
		apiKey.ID, apiKey.ProjectID, apiKey.Key, apiKey.Name, apiKey.UserID, apiKey.CreatedAt, expiresAt)
	return err
}

// RevokeAPIKey revokes an API key by ID.
func (s *SQLiteProvider) RevokeAPIKey(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE api_keys SET revoked = 1 WHERE id = ?`, id)
	return err
}

// --- Project CRUD ---

// ListProjects returns all projects.
func (s *SQLiteProvider) ListProjects(ctx context.Context) ([]ProjectRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, description, created_at, updated_at FROM projects ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []ProjectRecord
	for rows.Next() {
		var p ProjectRecord
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

// GetProject returns a project by ID.
func (s *SQLiteProvider) GetProject(ctx context.Context, id string) (*ProjectRecord, error) {
	var p ProjectRecord
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, description, created_at, updated_at FROM projects WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.Description, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateProject inserts a new project.
func (s *SQLiteProvider) CreateProject(ctx context.Context, p *ProjectRecord) error {
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO projects (id, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.Description, p.CreatedAt, p.UpdatedAt)
	return err
}

// UpdateProject updates an existing project.
func (s *SQLiteProvider) UpdateProject(ctx context.Context, p *ProjectRecord) error {
	p.UpdatedAt = time.Now().UTC()
	_, err := s.db.ExecContext(ctx,
		`UPDATE projects SET name=?, description=?, updated_at=? WHERE id=?`,
		p.Name, p.Description, p.UpdatedAt, p.ID)
	return err
}

// DeleteProject removes a project by ID.
func (s *SQLiteProvider) DeleteProject(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	return err
}

// --- Audit Log ---

// InsertAuditLog records an audit event.
func (s *SQLiteProvider) InsertAuditLog(ctx context.Context, entry *AuditLogEntry) error {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO audit_logs (id, timestamp, actor, action, resource, detail, ip) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		entry.ID, entry.Timestamp, entry.Actor, entry.Action, entry.Resource, entry.Detail, entry.IP)
	return err
}

// ListAuditLogs returns audit log entries, newest first, up to limit.
func (s *SQLiteProvider) ListAuditLogs(ctx context.Context, limit int) ([]AuditLogEntry, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, timestamp, actor, action, resource, detail, ip FROM audit_logs ORDER BY timestamp DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []AuditLogEntry
	for rows.Next() {
		var e AuditLogEntry
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.Actor, &e.Action, &e.Resource, &e.Detail, &e.IP); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// ListAuditLogsFiltered returns audit log entries matching the given filter.
func (s *SQLiteProvider) ListAuditLogsFiltered(ctx context.Context, filter AuditLogFilter) ([]AuditLogEntry, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	query := `SELECT id, timestamp, actor, action, resource, detail, ip FROM audit_logs WHERE 1=1`
	var args []interface{}

	if filter.Action != "" {
		query += ` AND action = ?`
		args = append(args, filter.Action)
	}
	if filter.Actor != "" {
		query += ` AND actor = ?`
		args = append(args, filter.Actor)
	}
	if !filter.Since.IsZero() {
		query += ` AND timestamp > ?`
		args = append(args, filter.Since)
	}

	query += ` ORDER BY timestamp DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []AuditLogEntry
	for rows.Next() {
		var e AuditLogEntry
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.Actor, &e.Action, &e.Resource, &e.Detail, &e.IP); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// DB returns the underlying *sql.DB handle. Used for safe backup operations.
func (s *SQLiteProvider) DB() *sql.DB {
	return s.db
}

// Compile-time interface check.
var _ Provider = (*SQLiteProvider)(nil)
