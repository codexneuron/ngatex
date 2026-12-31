package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
)

// MySQLProvider implements storage.Provider using MySQL.
type MySQLProvider struct {
	db *sql.DB
}

// NewMySQLProvider creates a new MySQL provider.
func NewMySQLProvider() *MySQLProvider {
	return &MySQLProvider{}
}

// Init opens the MySQL connection and runs migrations.
func (m *MySQLProvider) Init(ctx context.Context, cfg Config) error {
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return fmt.Errorf("mysql open: %w", err)
	}

	// Verify connectivity.
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return fmt.Errorf("mysql ping: %w", err)
	}

	m.db = db
	return m.Migrate(ctx)
}

// Close shuts down the MySQL connection.
func (m *MySQLProvider) Close() error {
	if m.db != nil {
		return m.db.Close()
	}
	return nil
}

// Migrate runs schema migrations for MySQL.
func (m *MySQLProvider) Migrate(ctx context.Context) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS projects (
			id VARCHAR(255) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			description TEXT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS routes (
			id VARCHAR(255) PRIMARY KEY,
			project_id VARCHAR(255) NOT NULL DEFAULT 'default',
			path TEXT NOT NULL,
			methods TEXT NOT NULL,
			upstream TEXT NOT NULL,
			strip_prefix INT NOT NULL DEFAULT 0,
			version VARCHAR(255) NOT NULL DEFAULT '',
			timeout_ms INT NOT NULL DEFAULT 0,
			manage_redirects INT NOT NULL DEFAULT 0,
			rate_limit_rps INT NOT NULL DEFAULT 0,
			rate_limit_burst INT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS services (
			id VARCHAR(255) PRIMARY KEY,
			project_id VARCHAR(255) NOT NULL DEFAULT 'default',
			name VARCHAR(255) NOT NULL,
			endpoints TEXT NOT NULL,
			load_balancer VARCHAR(255) NOT NULL DEFAULT 'round_robin',
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS users (
			id VARCHAR(255) PRIMARY KEY,
			username VARCHAR(255) NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			role VARCHAR(255) NOT NULL DEFAULT 'Viewer',
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS api_keys (
			id VARCHAR(255) PRIMARY KEY,
			project_id VARCHAR(255) NOT NULL DEFAULT 'default',
			` + "`key`" + ` VARCHAR(255) NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL DEFAULT '',
			user_id VARCHAR(255) NOT NULL,
			revoked INT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP NULL DEFAULT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id VARCHAR(255) PRIMARY KEY,
			timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			actor VARCHAR(255) NOT NULL,
			action VARCHAR(255) NOT NULL,
			resource VARCHAR(255) NOT NULL DEFAULT '',
			detail TEXT NOT NULL,
			ip VARCHAR(255) NOT NULL DEFAULT ''
		)`,
	}

	for _, mig := range migrations {
		if _, err := m.db.ExecContext(ctx, mig); err != nil {
			return fmt.Errorf("mysql migrate table: %w", err)
		}
	}

	// Create indices.
	_, _ = m.db.ExecContext(ctx, `CREATE INDEX idx_audit_logs_timestamp ON audit_logs (timestamp DESC)`)
	_, _ = m.db.ExecContext(ctx, `CREATE INDEX idx_api_keys_key ON api_keys (key)`)

	// Insert baseline project.
	_, _ = m.db.ExecContext(ctx, `INSERT IGNORE INTO projects (id, name, description) VALUES ('default', 'Default Project', 'Default workspace')`)

	// Ensure columns exist for existing tables (backward compatibility).
	_, _ = m.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN manage_redirects INT NOT NULL DEFAULT 0`)
	_, _ = m.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN project_id VARCHAR(255) NOT NULL DEFAULT 'default'`)
	_, _ = m.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN rate_limit_rps INT NOT NULL DEFAULT 0`)
	_, _ = m.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN rate_limit_burst INT NOT NULL DEFAULT 0`)
	_, _ = m.db.ExecContext(ctx, `ALTER TABLE services ADD COLUMN project_id VARCHAR(255) NOT NULL DEFAULT 'default'`)
	_, _ = m.db.ExecContext(ctx, `ALTER TABLE api_keys ADD COLUMN project_id VARCHAR(255) NOT NULL DEFAULT 'default'`)

	return nil
}

// --- Route CRUD ---

func (m *MySQLProvider) ListRoutes(ctx context.Context) ([]RouteRecord, error) {
	rows, err := m.db.QueryContext(ctx,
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

func (m *MySQLProvider) GetRoute(ctx context.Context, id string) (*RouteRecord, error) {
	var r RouteRecord
	var strip, manage int
	err := m.db.QueryRowContext(ctx,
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

func (m *MySQLProvider) CreateRoute(ctx context.Context, route *RouteRecord) error {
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
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO routes (id, project_id, path, methods, upstream, strip_prefix, version, timeout_ms, manage_redirects, rate_limit_rps, rate_limit_burst, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		route.ID, route.ProjectID, route.Path, route.Methods, route.Upstream, strip, route.Version, route.TimeoutMs, manage, route.RateLimitRPS, route.RateLimitBurst, route.CreatedAt, route.UpdatedAt)
	return err
}

func (m *MySQLProvider) UpdateRoute(ctx context.Context, route *RouteRecord) error {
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
	_, err := m.db.ExecContext(ctx,
		`UPDATE routes SET project_id=?, path=?, methods=?, upstream=?, strip_prefix=?, version=?, timeout_ms=?, manage_redirects=?, rate_limit_rps=?, rate_limit_burst=?, updated_at=? WHERE id=?`,
		route.ProjectID, route.Path, route.Methods, route.Upstream, strip, route.Version, route.TimeoutMs, manage, route.RateLimitRPS, route.RateLimitBurst, route.UpdatedAt, route.ID)
	return err
}

func (m *MySQLProvider) DeleteRoute(ctx context.Context, id string) error {
	_, err := m.db.ExecContext(ctx, `DELETE FROM routes WHERE id = ?`, id)
	return err
}

// --- Service CRUD ---

func (m *MySQLProvider) ListServices(ctx context.Context) ([]ServiceRecord, error) {
	rows, err := m.db.QueryContext(ctx,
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

func (m *MySQLProvider) GetService(ctx context.Context, id string) (*ServiceRecord, error) {
	var svc ServiceRecord
	err := m.db.QueryRowContext(ctx,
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

func (m *MySQLProvider) CreateService(ctx context.Context, service *ServiceRecord) error {
	now := time.Now().UTC()
	service.CreatedAt = now
	service.UpdatedAt = now
	if service.ProjectID == "" {
		service.ProjectID = "default"
	}
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO services (id, project_id, name, endpoints, load_balancer, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		service.ID, service.ProjectID, service.Name, service.Endpoints, service.LoadBalancer, service.CreatedAt, service.UpdatedAt)
	return err
}

func (m *MySQLProvider) UpdateService(ctx context.Context, service *ServiceRecord) error {
	service.UpdatedAt = time.Now().UTC()
	if service.ProjectID == "" {
		service.ProjectID = "default"
	}
	_, err := m.db.ExecContext(ctx,
		`UPDATE services SET project_id=?, name=?, endpoints=?, load_balancer=?, updated_at=? WHERE id=?`,
		service.ProjectID, service.Name, service.Endpoints, service.LoadBalancer, service.UpdatedAt, service.ID)
	return err
}

func (m *MySQLProvider) DeleteService(ctx context.Context, id string) error {
	_, err := m.db.ExecContext(ctx, `DELETE FROM services WHERE id = ?`, id)
	return err
}

// --- User CRUD ---

func (m *MySQLProvider) ListUsers(ctx context.Context) ([]UserRecord, error) {
	rows, err := m.db.QueryContext(ctx,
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

func (m *MySQLProvider) GetUser(ctx context.Context, id string) (*UserRecord, error) {
	var u UserRecord
	err := m.db.QueryRowContext(ctx,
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

func (m *MySQLProvider) GetUserByUsername(ctx context.Context, username string) (*UserRecord, error) {
	var u UserRecord
	err := m.db.QueryRowContext(ctx,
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

func (m *MySQLProvider) CreateUser(ctx context.Context, user *UserRecord) error {
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO users (id, username, password_hash, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		user.ID, user.Username, user.PasswordHash, user.Role, user.CreatedAt, user.UpdatedAt)
	return err
}

func (m *MySQLProvider) UpdateUser(ctx context.Context, user *UserRecord) error {
	user.UpdatedAt = time.Now().UTC()
	_, err := m.db.ExecContext(ctx,
		`UPDATE users SET username=?, password_hash=?, role=?, updated_at=? WHERE id=?`,
		user.Username, user.PasswordHash, user.Role, user.UpdatedAt, user.ID)
	return err
}

func (m *MySQLProvider) DeleteUser(ctx context.Context, id string) error {
	_, err := m.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	return err
}

// --- API Key CRUD ---

func (m *MySQLProvider) ListAPIKeys(ctx context.Context) ([]APIKeyRecord, error) {
	rows, err := m.db.QueryContext(ctx,
		`SELECT id, project_id, ` + "`key`" + `, name, user_id, revoked, created_at, expires_at FROM api_keys ORDER BY created_at`)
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

func (m *MySQLProvider) GetAPIKeyByKey(ctx context.Context, key string) (*APIKeyRecord, error) {
	var k APIKeyRecord
	var revoked int
	var expiresAt sql.NullTime
	err := m.db.QueryRowContext(ctx,
		`SELECT id, project_id, ` + "`key`" + `, name, user_id, revoked, created_at, expires_at FROM api_keys WHERE ` + "`key`" + ` = ?`, key).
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

func (m *MySQLProvider) CreateAPIKey(ctx context.Context, apiKey *APIKeyRecord) error {
	apiKey.CreatedAt = time.Now().UTC()
	if apiKey.ProjectID == "" {
		apiKey.ProjectID = "default"
	}
	var expiresAt sql.NullTime
	if !apiKey.ExpiresAt.IsZero() {
		expiresAt = sql.NullTime{Time: apiKey.ExpiresAt, Valid: true}
	}
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO api_keys (id, project_id, ` + "`key`" + `, name, user_id, revoked, created_at, expires_at) VALUES (?, ?, ?, ?, ?, 0, ?, ?)`,
		apiKey.ID, apiKey.ProjectID, apiKey.Key, apiKey.Name, apiKey.UserID, apiKey.CreatedAt, expiresAt)
	return err
}

func (m *MySQLProvider) RevokeAPIKey(ctx context.Context, id string) error {
	_, err := m.db.ExecContext(ctx, `UPDATE api_keys SET revoked = 1 WHERE id = ?`, id)
	return err
}

// --- Project CRUD ---

func (m *MySQLProvider) ListProjects(ctx context.Context) ([]ProjectRecord, error) {
	rows, err := m.db.QueryContext(ctx,
		`SELECT id, name, description, created_at, updated_at FROM projects ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []ProjectRecord
	for rows.Next() {
		var prj ProjectRecord
		if err := rows.Scan(&prj.ID, &prj.Name, &prj.Description, &prj.CreatedAt, &prj.UpdatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, prj)
	}
	return projects, rows.Err()
}

func (m *MySQLProvider) GetProject(ctx context.Context, id string) (*ProjectRecord, error) {
	var prj ProjectRecord
	err := m.db.QueryRowContext(ctx,
		`SELECT id, name, description, created_at, updated_at FROM projects WHERE id = ?`, id).
		Scan(&prj.ID, &prj.Name, &prj.Description, &prj.CreatedAt, &prj.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &prj, nil
}

func (m *MySQLProvider) CreateProject(ctx context.Context, prj *ProjectRecord) error {
	now := time.Now().UTC()
	prj.CreatedAt = now
	prj.UpdatedAt = now
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO projects (id, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		prj.ID, prj.Name, prj.Description, prj.CreatedAt, prj.UpdatedAt)
	return err
}

func (m *MySQLProvider) UpdateProject(ctx context.Context, prj *ProjectRecord) error {
	prj.UpdatedAt = time.Now().UTC()
	_, err := m.db.ExecContext(ctx,
		`UPDATE projects SET name=?, description=?, updated_at=? WHERE id=?`,
		prj.Name, prj.Description, prj.UpdatedAt, prj.ID)
	return err
}

func (m *MySQLProvider) DeleteProject(ctx context.Context, id string) error {
	_, err := m.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	return err
}

// --- Audit Log ---

func (m *MySQLProvider) InsertAuditLog(ctx context.Context, entry *AuditLogEntry) error {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO audit_logs (id, timestamp, actor, action, resource, detail, ip) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		entry.ID, entry.Timestamp, entry.Actor, entry.Action, entry.Resource, entry.Detail, entry.IP)
	return err
}

func (m *MySQLProvider) ListAuditLogs(ctx context.Context, limit int) ([]AuditLogEntry, error) {
	rows, err := m.db.QueryContext(ctx,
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

var _ Provider = (*MySQLProvider)(nil)

// ListAuditLogsFiltered returns audit log entries matching the given filter.
func (m *MySQLProvider) ListAuditLogsFiltered(ctx context.Context, filter AuditLogFilter) ([]AuditLogEntry, error) {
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

	rows, err := m.db.QueryContext(ctx, query, args...)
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
