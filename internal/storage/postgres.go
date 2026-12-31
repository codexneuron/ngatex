package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // PGX stdlib driver
)

// PostgresProvider implements storage.Provider using PostgreSQL.
type PostgresProvider struct {
	db *sql.DB
}

// NewPostgresProvider creates a new PostgreSQL provider.
func NewPostgresProvider() *PostgresProvider {
	return &PostgresProvider{}
}

// Init opens the PostgreSQL connection and runs migrations.
func (p *PostgresProvider) Init(ctx context.Context, cfg Config) error {
	db, err := sql.Open("pgx", cfg.DSN)
	if err != nil {
		return fmt.Errorf("postgres open: %w", err)
	}

	// Verify connectivity.
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return fmt.Errorf("postgres ping: %w", err)
	}

	p.db = db
	return p.Migrate(ctx)
}

// Close shuts down the PostgreSQL connection.
func (p *PostgresProvider) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}

// Migrate runs schema migrations for PostgreSQL.
func (p *PostgresProvider) Migrate(ctx context.Context) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS projects (
			id VARCHAR(255) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS routes (
			id VARCHAR(255) PRIMARY KEY,
			project_id VARCHAR(255) NOT NULL DEFAULT 'default',
			path TEXT NOT NULL,
			methods TEXT NOT NULL DEFAULT '',
			upstream TEXT NOT NULL,
			strip_prefix INT NOT NULL DEFAULT 0,
			version VARCHAR(255) NOT NULL DEFAULT '',
			timeout_ms INT NOT NULL DEFAULT 0,
			manage_redirects INT NOT NULL DEFAULT 0,
			rate_limit_rps INT NOT NULL DEFAULT 0,
			rate_limit_burst INT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS services (
			id VARCHAR(255) PRIMARY KEY,
			project_id VARCHAR(255) NOT NULL DEFAULT 'default',
			name VARCHAR(255) NOT NULL,
			endpoints TEXT NOT NULL DEFAULT '[]',
			load_balancer VARCHAR(255) NOT NULL DEFAULT 'round_robin',
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS users (
			id VARCHAR(255) PRIMARY KEY,
			username VARCHAR(255) NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			role VARCHAR(255) NOT NULL DEFAULT 'Viewer',
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS api_keys (
			id VARCHAR(255) PRIMARY KEY,
			project_id VARCHAR(255) NOT NULL DEFAULT 'default',
			key VARCHAR(255) NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL DEFAULT '',
			user_id VARCHAR(255) NOT NULL REFERENCES users(id),
			revoked INT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id VARCHAR(255) PRIMARY KEY,
			timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			actor VARCHAR(255) NOT NULL,
			action VARCHAR(255) NOT NULL,
			resource VARCHAR(255) NOT NULL DEFAULT '',
			detail TEXT NOT NULL DEFAULT '',
			ip VARCHAR(255) NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_api_keys_key ON api_keys(key)`,
	}

	for _, m := range migrations {
		if _, err := p.db.ExecContext(ctx, m); err != nil {
			return fmt.Errorf("postgres migrate: %w", err)
		}
	}

	// Insert baseline project.
	_, _ = p.db.ExecContext(ctx, `INSERT INTO projects (id, name, description) VALUES ('default', 'Default Project', 'Default workspace') ON CONFLICT (id) DO NOTHING`)

	// Ensure columns exist for existing tables (backward compatibility).
	_, _ = p.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN IF NOT EXISTS manage_redirects INT NOT NULL DEFAULT 0`)
	_, _ = p.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN IF NOT EXISTS project_id VARCHAR(255) NOT NULL DEFAULT 'default'`)
	_, _ = p.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN IF NOT EXISTS rate_limit_rps INT NOT NULL DEFAULT 0`)
	_, _ = p.db.ExecContext(ctx, `ALTER TABLE routes ADD COLUMN IF NOT EXISTS rate_limit_burst INT NOT NULL DEFAULT 0`)
	_, _ = p.db.ExecContext(ctx, `ALTER TABLE services ADD COLUMN IF NOT EXISTS project_id VARCHAR(255) NOT NULL DEFAULT 'default'`)
	_, _ = p.db.ExecContext(ctx, `ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS project_id VARCHAR(255) NOT NULL DEFAULT 'default'`)

	return nil
}

// --- Route CRUD ---

func (p *PostgresProvider) ListRoutes(ctx context.Context) ([]RouteRecord, error) {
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

func (p *PostgresProvider) GetRoute(ctx context.Context, id string) (*RouteRecord, error) {
	var r RouteRecord
	var strip, manage int
	err := p.db.QueryRowContext(ctx,
		`SELECT id, project_id, path, methods, upstream, strip_prefix, version, timeout_ms, manage_redirects, rate_limit_rps, rate_limit_burst, created_at, updated_at FROM routes WHERE id = $1`, id).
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

func (p *PostgresProvider) CreateRoute(ctx context.Context, route *RouteRecord) error {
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
		`INSERT INTO routes (id, project_id, path, methods, upstream, strip_prefix, version, timeout_ms, manage_redirects, rate_limit_rps, rate_limit_burst, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		route.ID, route.ProjectID, route.Path, route.Methods, route.Upstream, strip, route.Version, route.TimeoutMs, manage, route.RateLimitRPS, route.RateLimitBurst, route.CreatedAt, route.UpdatedAt)
	return err
}

func (p *PostgresProvider) UpdateRoute(ctx context.Context, route *RouteRecord) error {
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
		`UPDATE routes SET project_id=$1, path=$2, methods=$3, upstream=$4, strip_prefix=$5, version=$6, timeout_ms=$7, manage_redirects=$8, rate_limit_rps=$9, rate_limit_burst=$10, updated_at=$11 WHERE id=$12`,
		route.ProjectID, route.Path, route.Methods, route.Upstream, strip, route.Version, route.TimeoutMs, manage, route.RateLimitRPS, route.RateLimitBurst, route.UpdatedAt, route.ID)
	return err
}

func (p *PostgresProvider) DeleteRoute(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `DELETE FROM routes WHERE id = $1`, id)
	return err
}

// --- Service CRUD ---

func (p *PostgresProvider) ListServices(ctx context.Context) ([]ServiceRecord, error) {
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

func (p *PostgresProvider) GetService(ctx context.Context, id string) (*ServiceRecord, error) {
	var svc ServiceRecord
	err := p.db.QueryRowContext(ctx,
		`SELECT id, project_id, name, endpoints, load_balancer, created_at, updated_at FROM services WHERE id = $1`, id).
		Scan(&svc.ID, &svc.ProjectID, &svc.Name, &svc.Endpoints, &svc.LoadBalancer, &svc.CreatedAt, &svc.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &svc, nil
}

func (p *PostgresProvider) CreateService(ctx context.Context, service *ServiceRecord) error {
	now := time.Now().UTC()
	service.CreatedAt = now
	service.UpdatedAt = now
	if service.ProjectID == "" {
		service.ProjectID = "default"
	}
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO services (id, project_id, name, endpoints, load_balancer, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		service.ID, service.ProjectID, service.Name, service.Endpoints, service.LoadBalancer, service.CreatedAt, service.UpdatedAt)
	return err
}

func (p *PostgresProvider) UpdateService(ctx context.Context, service *ServiceRecord) error {
	service.UpdatedAt = time.Now().UTC()
	if service.ProjectID == "" {
		service.ProjectID = "default"
	}
	_, err := p.db.ExecContext(ctx,
		`UPDATE services SET project_id=$1, name=$2, endpoints=$3, load_balancer=$4, updated_at=$5 WHERE id=$6`,
		service.ProjectID, service.Name, service.Endpoints, service.LoadBalancer, service.UpdatedAt, service.ID)
	return err
}

func (p *PostgresProvider) DeleteService(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `DELETE FROM services WHERE id = $1`, id)
	return err
}

// --- User CRUD ---

func (p *PostgresProvider) ListUsers(ctx context.Context) ([]UserRecord, error) {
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

func (p *PostgresProvider) GetUser(ctx context.Context, id string) (*UserRecord, error) {
	var u UserRecord
	err := p.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, role, created_at, updated_at FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (p *PostgresProvider) GetUserByUsername(ctx context.Context, username string) (*UserRecord, error) {
	var u UserRecord
	err := p.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, role, created_at, updated_at FROM users WHERE username = $1`, username).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (p *PostgresProvider) CreateUser(ctx context.Context, user *UserRecord) error {
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO users (id, username, password_hash, role, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		user.ID, user.Username, user.PasswordHash, user.Role, user.CreatedAt, user.UpdatedAt)
	return err
}

func (p *PostgresProvider) UpdateUser(ctx context.Context, user *UserRecord) error {
	user.UpdatedAt = time.Now().UTC()
	_, err := p.db.ExecContext(ctx,
		`UPDATE users SET username=$1, password_hash=$2, role=$3, updated_at=$4 WHERE id=$5`,
		user.Username, user.PasswordHash, user.Role, user.UpdatedAt, user.ID)
	return err
}

func (p *PostgresProvider) DeleteUser(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	return err
}

// --- API Key CRUD ---

func (p *PostgresProvider) ListAPIKeys(ctx context.Context) ([]APIKeyRecord, error) {
	rows, err := p.db.QueryContext(ctx,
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

func (p *PostgresProvider) GetAPIKeyByKey(ctx context.Context, key string) (*APIKeyRecord, error) {
	var k APIKeyRecord
	var revoked int
	var expiresAt sql.NullTime
	err := p.db.QueryRowContext(ctx,
		`SELECT id, project_id, key, name, user_id, revoked, created_at, expires_at FROM api_keys WHERE key = $1`, key).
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

func (p *PostgresProvider) CreateAPIKey(ctx context.Context, apiKey *APIKeyRecord) error {
	apiKey.CreatedAt = time.Now().UTC()
	if apiKey.ProjectID == "" {
		apiKey.ProjectID = "default"
	}
	var expiresAt sql.NullTime
	if !apiKey.ExpiresAt.IsZero() {
		expiresAt = sql.NullTime{Time: apiKey.ExpiresAt, Valid: true}
	}
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO api_keys (id, project_id, key, name, user_id, revoked, created_at, expires_at) VALUES ($1, $2, $3, $4, $5, 0, $6, $7)`,
		apiKey.ID, apiKey.ProjectID, apiKey.Key, apiKey.Name, apiKey.UserID, apiKey.CreatedAt, expiresAt)
	return err
}

func (p *PostgresProvider) RevokeAPIKey(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `UPDATE api_keys SET revoked = 1 WHERE id = $1`, id)
	return err
}

// --- Project CRUD ---

func (p *PostgresProvider) ListProjects(ctx context.Context) ([]ProjectRecord, error) {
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

func (p *PostgresProvider) GetProject(ctx context.Context, id string) (*ProjectRecord, error) {
	var prj ProjectRecord
	err := p.db.QueryRowContext(ctx,
		`SELECT id, name, description, created_at, updated_at FROM projects WHERE id = $1`, id).
		Scan(&prj.ID, &prj.Name, &prj.Description, &prj.CreatedAt, &prj.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &prj, nil
}

func (p *PostgresProvider) CreateProject(ctx context.Context, prj *ProjectRecord) error {
	now := time.Now().UTC()
	prj.CreatedAt = now
	prj.UpdatedAt = now
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO projects (id, name, description, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
		prj.ID, prj.Name, prj.Description, prj.CreatedAt, prj.UpdatedAt)
	return err
}

func (p *PostgresProvider) UpdateProject(ctx context.Context, prj *ProjectRecord) error {
	prj.UpdatedAt = time.Now().UTC()
	_, err := p.db.ExecContext(ctx,
		`UPDATE projects SET name=$1, description=$2, updated_at=$3 WHERE id=$4`,
		prj.Name, prj.Description, prj.UpdatedAt, prj.ID)
	return err
}

func (p *PostgresProvider) DeleteProject(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `DELETE FROM projects WHERE id = $1`, id)
	return err
}

// --- Audit Log ---

func (p *PostgresProvider) InsertAuditLog(ctx context.Context, entry *AuditLogEntry) error {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO audit_logs (id, timestamp, actor, action, resource, detail, ip) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		entry.ID, entry.Timestamp, entry.Actor, entry.Action, entry.Resource, entry.Detail, entry.IP)
	return err
}

func (p *PostgresProvider) ListAuditLogs(ctx context.Context, limit int) ([]AuditLogEntry, error) {
	rows, err := p.db.QueryContext(ctx,
		`SELECT id, timestamp, actor, action, resource, detail, ip FROM audit_logs ORDER BY timestamp DESC LIMIT $1`, limit)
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

var _ Provider = (*PostgresProvider)(nil)

// ListAuditLogsFiltered returns audit log entries matching the given filter.
func (p *PostgresProvider) ListAuditLogsFiltered(ctx context.Context, filter AuditLogFilter) ([]AuditLogEntry, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	query := `SELECT id, timestamp, actor, action, resource, detail, ip FROM audit_logs WHERE 1=1`
	var args []interface{}
	argIdx := 1

	if filter.Action != "" {
		query += fmt.Sprintf(` AND action = $%d`, argIdx)
		args = append(args, filter.Action)
		argIdx++
	}
	if filter.Actor != "" {
		query += fmt.Sprintf(` AND actor = $%d`, argIdx)
		args = append(args, filter.Actor)
		argIdx++
	}
	if !filter.Since.IsZero() {
		query += fmt.Sprintf(` AND timestamp > $%d`, argIdx)
		args = append(args, filter.Since)
		argIdx++
	}

	query += fmt.Sprintf(` ORDER BY timestamp DESC LIMIT $%d`, argIdx)
	args = append(args, limit)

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
