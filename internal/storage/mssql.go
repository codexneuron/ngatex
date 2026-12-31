package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/microsoft/go-mssqldb" // MSSQL driver
)

// MSSQLProvider implements storage.Provider using SQL Server (MSSQL).
type MSSQLProvider struct {
	db *sql.DB
}

// NewMSSQLProvider creates a new SQL Server provider.
func NewMSSQLProvider() *MSSQLProvider {
	return &MSSQLProvider{}
}

// Init opens the SQL Server connection and runs migrations.
func (p *MSSQLProvider) Init(ctx context.Context, cfg Config) error {
	db, err := sql.Open("mssql", cfg.DSN)
	if err != nil {
		return fmt.Errorf("mssql open: %w", err)
	}

	// Verify connectivity.
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return fmt.Errorf("mssql ping: %w", err)
	}

	p.db = db
	return p.Migrate(ctx)
}

// Close shuts down the SQL Server connection.
func (p *MSSQLProvider) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}

// Migrate runs schema migrations for SQL Server (MSSQL).
func (p *MSSQLProvider) Migrate(ctx context.Context) error {
	migrations := []string{
		`IF OBJECT_ID('projects', 'U') IS NULL
		BEGIN
			CREATE TABLE projects (
				id VARCHAR(255) PRIMARY KEY,
				name VARCHAR(255) NOT NULL,
				description VARCHAR(MAX) NOT NULL DEFAULT '',
				created_at DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
				updated_at DATETIME2 NOT NULL DEFAULT GETUTCDATE()
			);
		END`,
		`IF OBJECT_ID('routes', 'U') IS NULL
		BEGIN
			CREATE TABLE routes (
				id VARCHAR(255) PRIMARY KEY,
				project_id VARCHAR(255) NOT NULL DEFAULT 'default',
				path VARCHAR(MAX) NOT NULL,
				methods VARCHAR(MAX) NOT NULL DEFAULT '',
				upstream VARCHAR(MAX) NOT NULL,
				strip_prefix INT NOT NULL DEFAULT 0,
				version VARCHAR(255) NOT NULL DEFAULT '',
				timeout_ms INT NOT NULL DEFAULT 0,
				manage_redirects INT NOT NULL DEFAULT 0,
				rate_limit_rps INT NOT NULL DEFAULT 0,
				rate_limit_burst INT NOT NULL DEFAULT 0,
				created_at DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
				updated_at DATETIME2 NOT NULL DEFAULT GETUTCDATE()
			);
		END`,
		`IF OBJECT_ID('services', 'U') IS NULL
		BEGIN
			CREATE TABLE services (
				id VARCHAR(255) PRIMARY KEY,
				project_id VARCHAR(255) NOT NULL DEFAULT 'default',
				name VARCHAR(255) NOT NULL,
				endpoints VARCHAR(MAX) NOT NULL DEFAULT '[]',
				load_balancer VARCHAR(255) NOT NULL DEFAULT 'round_robin',
				created_at DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
				updated_at DATETIME2 NOT NULL DEFAULT GETUTCDATE()
			);
		END`,
		`IF OBJECT_ID('users', 'U') IS NULL
		BEGIN
			CREATE TABLE users (
				id VARCHAR(255) PRIMARY KEY,
				username VARCHAR(255) NOT NULL UNIQUE,
				password_hash VARCHAR(255) NOT NULL,
				role VARCHAR(255) NOT NULL DEFAULT 'Viewer',
				created_at DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
				updated_at DATETIME2 NOT NULL DEFAULT GETUTCDATE()
			);
		END`,
		`IF OBJECT_ID('api_keys', 'U') IS NULL
		BEGIN
			CREATE TABLE api_keys (
				id VARCHAR(255) PRIMARY KEY,
				project_id VARCHAR(255) NOT NULL DEFAULT 'default',
				[key] VARCHAR(255) NOT NULL UNIQUE,
				name VARCHAR(255) NOT NULL DEFAULT '',
				user_id VARCHAR(255) NOT NULL FOREIGN KEY REFERENCES users(id),
				revoked INT NOT NULL DEFAULT 0,
				created_at DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
				expires_at DATETIME2 NULL
			);
		END`,
		`IF OBJECT_ID('audit_logs', 'U') IS NULL
		BEGIN
			CREATE TABLE audit_logs (
				id VARCHAR(255) PRIMARY KEY,
				timestamp DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
				actor VARCHAR(255) NOT NULL,
				action VARCHAR(255) NOT NULL,
				resource VARCHAR(255) NOT NULL DEFAULT '',
				detail VARCHAR(MAX) NOT NULL DEFAULT '',
				ip VARCHAR(255) NOT NULL DEFAULT ''
			);
		END`,
	}

	for _, m := range migrations {
		if _, err := p.db.ExecContext(ctx, m); err != nil {
			return fmt.Errorf("mssql migrate: %w", err)
		}
	}

	// Create indices.
	_, _ = p.db.ExecContext(ctx, `IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_audit_logs_timestamp' AND object_id = OBJECT_ID('audit_logs')) CREATE INDEX idx_audit_logs_timestamp ON audit_logs (timestamp DESC)`)
	_, _ = p.db.ExecContext(ctx, `IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'idx_api_keys_key' AND object_id = OBJECT_ID('api_keys')) CREATE INDEX idx_api_keys_key ON api_keys ([key])`)

	// Insert baseline project.
	_, _ = p.db.ExecContext(ctx, `IF NOT EXISTS (SELECT 1 FROM projects WHERE id = 'default') INSERT INTO projects (id, name, description) VALUES ('default', 'Default Project', 'Default workspace')`)

	// Ensure columns exist for existing tables (backward compatibility).
	_, _ = p.db.ExecContext(ctx, `IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('routes') AND name = 'manage_redirects') ALTER TABLE routes ADD manage_redirects INT NOT NULL DEFAULT 0`)
	_, _ = p.db.ExecContext(ctx, `IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('routes') AND name = 'project_id') ALTER TABLE routes ADD project_id VARCHAR(255) NOT NULL DEFAULT 'default'`)
	_, _ = p.db.ExecContext(ctx, `IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('routes') AND name = 'rate_limit_rps') ALTER TABLE routes ADD rate_limit_rps INT NOT NULL DEFAULT 0`)
	_, _ = p.db.ExecContext(ctx, `IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('routes') AND name = 'rate_limit_burst') ALTER TABLE routes ADD rate_limit_burst INT NOT NULL DEFAULT 0`)
	_, _ = p.db.ExecContext(ctx, `IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('services') AND name = 'project_id') ALTER TABLE services ADD project_id VARCHAR(255) NOT NULL DEFAULT 'default'`)
	_, _ = p.db.ExecContext(ctx, `IF NOT EXISTS (SELECT * FROM sys.columns WHERE object_id = OBJECT_ID('api_keys') AND name = 'project_id') ALTER TABLE api_keys ADD project_id VARCHAR(255) NOT NULL DEFAULT 'default'`)

	return nil
}

// --- Route CRUD ---

func (p *MSSQLProvider) ListRoutes(ctx context.Context) ([]RouteRecord, error) {
	rows, err := p.db.QueryContext(ctx,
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

func (p *MSSQLProvider) GetRoute(ctx context.Context, id string) (*RouteRecord, error) {
	var r RouteRecord
	var strip, manage int
	err := p.db.QueryRowContext(ctx,
		`SELECT id, project_id, path, methods, upstream, strip_prefix, version, timeout_ms, manage_redirects, rate_limit_rps, rate_limit_burst, created_at, updated_at FROM routes WHERE id = @p1`, id).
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

func (p *MSSQLProvider) CreateRoute(ctx context.Context, route *RouteRecord) error {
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
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO routes (id, project_id, path, methods, upstream, strip_prefix, version, timeout_ms, manage_redirects, rate_limit_rps, rate_limit_burst, created_at, updated_at) VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9, @p10, @p11, @p12, @p13)`,
		route.ID, route.ProjectID, route.Path, route.Methods, route.Upstream, strip, route.Version, route.TimeoutMs, manage, route.RateLimitRPS, route.RateLimitBurst, route.CreatedAt, route.UpdatedAt)
	return err
}

func (p *MSSQLProvider) UpdateRoute(ctx context.Context, route *RouteRecord) error {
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
	_, err := p.db.ExecContext(ctx,
		`UPDATE routes SET project_id=@p1, path=@p2, methods=@p3, upstream=@p4, strip_prefix=@p5, version=@p6, timeout_ms=@p7, manage_redirects=@p8, rate_limit_rps=@p9, rate_limit_burst=@p10, updated_at=@p11 WHERE id=@p12`,
		route.ProjectID, route.Path, route.Methods, route.Upstream, strip, route.Version, route.TimeoutMs, manage, route.RateLimitRPS, route.RateLimitBurst, route.UpdatedAt, route.ID)
	return err
}

func (p *MSSQLProvider) DeleteRoute(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `DELETE FROM routes WHERE id = @p1`, id)
	return err
}

// --- Service CRUD ---

func (p *MSSQLProvider) ListServices(ctx context.Context) ([]ServiceRecord, error) {
	rows, err := p.db.QueryContext(ctx,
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

func (p *MSSQLProvider) GetService(ctx context.Context, id string) (*ServiceRecord, error) {
	var svc ServiceRecord
	err := p.db.QueryRowContext(ctx,
		`SELECT id, project_id, name, endpoints, load_balancer, created_at, updated_at FROM services WHERE id = @p1`, id).
		Scan(&svc.ID, &svc.ProjectID, &svc.Name, &svc.Endpoints, &svc.LoadBalancer, &svc.CreatedAt, &svc.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &svc, nil
}

func (p *MSSQLProvider) CreateService(ctx context.Context, service *ServiceRecord) error {
	now := time.Now().UTC()
	service.CreatedAt = now
	service.UpdatedAt = now
	if service.ProjectID == "" {
		service.ProjectID = "default"
	}
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO services (id, project_id, name, endpoints, load_balancer, created_at, updated_at) VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7)`,
		service.ID, service.ProjectID, service.Name, service.Endpoints, service.LoadBalancer, service.CreatedAt, service.UpdatedAt)
	return err
}

func (p *MSSQLProvider) UpdateService(ctx context.Context, service *ServiceRecord) error {
	service.UpdatedAt = time.Now().UTC()
	if service.ProjectID == "" {
		service.ProjectID = "default"
	}
	_, err := p.db.ExecContext(ctx,
		`UPDATE services SET project_id=@p1, name=@p2, endpoints=@p3, load_balancer=@p4, updated_at=@p5 WHERE id=@p6`,
		service.ProjectID, service.Name, service.Endpoints, service.LoadBalancer, service.UpdatedAt, service.ID)
	return err
}

func (p *MSSQLProvider) DeleteService(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `DELETE FROM services WHERE id = @p1`, id)
	return err
}

// --- User CRUD ---

func (p *MSSQLProvider) ListUsers(ctx context.Context) ([]UserRecord, error) {
	rows, err := p.db.QueryContext(ctx,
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

func (p *MSSQLProvider) GetUser(ctx context.Context, id string) (*UserRecord, error) {
	var u UserRecord
	err := p.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, role, created_at, updated_at FROM users WHERE id = @p1`, id).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (p *MSSQLProvider) GetUserByUsername(ctx context.Context, username string) (*UserRecord, error) {
	var u UserRecord
	err := p.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, role, created_at, updated_at FROM users WHERE username = @p1`, username).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (p *MSSQLProvider) CreateUser(ctx context.Context, user *UserRecord) error {
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO users (id, username, password_hash, role, created_at, updated_at) VALUES (@p1, @p2, @p3, @p4, @p5, @p6)`,
		user.ID, user.Username, user.PasswordHash, user.Role, user.CreatedAt, user.UpdatedAt)
	return err
}

func (p *MSSQLProvider) UpdateUser(ctx context.Context, user *UserRecord) error {
	user.UpdatedAt = time.Now().UTC()
	_, err := p.db.ExecContext(ctx,
		`UPDATE users SET username=@p1, password_hash=@p2, role=@p3, updated_at=@p4 WHERE id=@p5`,
		user.Username, user.PasswordHash, user.Role, user.UpdatedAt, user.ID)
	return err
}

func (p *MSSQLProvider) DeleteUser(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `DELETE FROM users WHERE id = @p1`, id)
	return err
}

// --- API Key CRUD ---

func (p *MSSQLProvider) ListAPIKeys(ctx context.Context) ([]APIKeyRecord, error) {
	rows, err := p.db.QueryContext(ctx,
		`SELECT id, project_id, [key], name, user_id, revoked, created_at, expires_at FROM api_keys ORDER BY created_at`)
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

func (p *MSSQLProvider) GetAPIKeyByKey(ctx context.Context, key string) (*APIKeyRecord, error) {
	var k APIKeyRecord
	var revoked int
	var expiresAt sql.NullTime
	err := p.db.QueryRowContext(ctx,
		`SELECT id, project_id, [key], name, user_id, revoked, created_at, expires_at FROM api_keys WHERE [key] = @p1`, key).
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

func (p *MSSQLProvider) CreateAPIKey(ctx context.Context, apiKey *APIKeyRecord) error {
	apiKey.CreatedAt = time.Now().UTC()
	if apiKey.ProjectID == "" {
		apiKey.ProjectID = "default"
	}
	var expiresAt sql.NullTime
	if !apiKey.ExpiresAt.IsZero() {
		expiresAt = sql.NullTime{Time: apiKey.ExpiresAt, Valid: true}
	}
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO api_keys (id, project_id, [key], name, user_id, revoked, created_at, expires_at) VALUES (@p1, @p2, @p3, @p4, @p5, 0, @p6, @p7)`,
		apiKey.ID, apiKey.ProjectID, apiKey.Key, apiKey.Name, apiKey.UserID, apiKey.CreatedAt, expiresAt)
	return err
}

func (p *MSSQLProvider) RevokeAPIKey(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `UPDATE api_keys SET revoked = 1 WHERE id = @p1`, id)
	return err
}

// --- Project CRUD ---

func (p *MSSQLProvider) ListProjects(ctx context.Context) ([]ProjectRecord, error) {
	rows, err := p.db.QueryContext(ctx,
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

func (p *MSSQLProvider) GetProject(ctx context.Context, id string) (*ProjectRecord, error) {
	var prj ProjectRecord
	err := p.db.QueryRowContext(ctx,
		`SELECT id, name, description, created_at, updated_at FROM projects WHERE id = @p1`, id).
		Scan(&prj.ID, &prj.Name, &prj.Description, &prj.CreatedAt, &prj.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &prj, nil
}

func (p *MSSQLProvider) CreateProject(ctx context.Context, prj *ProjectRecord) error {
	now := time.Now().UTC()
	prj.CreatedAt = now
	prj.UpdatedAt = now
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO projects (id, name, description, created_at, updated_at) VALUES (@p1, @p2, @p3, @p4, @p5)`,
		prj.ID, prj.Name, prj.Description, prj.CreatedAt, prj.UpdatedAt)
	return err
}

func (p *MSSQLProvider) UpdateProject(ctx context.Context, prj *ProjectRecord) error {
	prj.UpdatedAt = time.Now().UTC()
	_, err := p.db.ExecContext(ctx,
		`UPDATE projects SET name=@p1, description=@p2, updated_at=@p3 WHERE id=@p4`,
		prj.Name, prj.Description, prj.UpdatedAt, prj.ID)
	return err
}

func (p *MSSQLProvider) DeleteProject(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `DELETE FROM projects WHERE id = @p1`, id)
	return err
}

// --- Audit Log ---

func (p *MSSQLProvider) InsertAuditLog(ctx context.Context, entry *AuditLogEntry) error {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO audit_logs (id, timestamp, actor, action, resource, detail, ip) VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7)`,
		entry.ID, entry.Timestamp, entry.Actor, entry.Action, entry.Resource, entry.Detail, entry.IP)
	return err
}

func (p *MSSQLProvider) ListAuditLogs(ctx context.Context, limit int) ([]AuditLogEntry, error) {
	rows, err := p.db.QueryContext(ctx,
		`SELECT TOP (@p1) id, timestamp, actor, action, resource, detail, ip FROM audit_logs ORDER BY timestamp DESC`, limit)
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

var _ Provider = (*MSSQLProvider)(nil)

// ListAuditLogsFiltered returns audit log entries matching the given filter.
func (p *MSSQLProvider) ListAuditLogsFiltered(ctx context.Context, filter AuditLogFilter) ([]AuditLogEntry, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	query := `SELECT TOP (@p1) id, timestamp, actor, action, resource, detail, ip FROM audit_logs WHERE 1=1`
	var args []interface{}
	args = append(args, limit)

	// Since limit is @p1, next parameter will start at index 2.
	// But in standard driver/sql queries, we can use named or numbered params.
	// Let's build query with dynamic string matching the structure.
	paramIdx := 2
	if filter.Action != "" {
		query += fmt.Sprintf(` AND action = @p%d`, paramIdx)
		args = append(args, filter.Action)
		paramIdx++
	}
	if filter.Actor != "" {
		query += fmt.Sprintf(` AND actor = @p%d`, paramIdx)
		args = append(args, filter.Actor)
		paramIdx++
	}
	if !filter.Since.IsZero() {
		query += fmt.Sprintf(` AND timestamp > @p%d`, paramIdx)
		args = append(args, filter.Since)
		paramIdx++
	}

	query += ` ORDER BY timestamp DESC`

	rows, err := p.db.QueryContext(ctx, query, args...)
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
