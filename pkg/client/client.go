package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Client is a typed Go HTTP client for the NGateX Admin and Management API.
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
	apiKey     string
	mu         sync.RWMutex
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets a custom http.Client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithToken sets a Bearer authentication token (JWT).
func WithToken(token string) Option {
	return func(c *Client) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.token = token
	}
}

// WithAPIKey sets an API key header.
func WithAPIKey(apiKey string) Option {
	return func(c *Client) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.apiKey = apiKey
	}
}

// WithTimeout sets a default HTTP request timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

// New creates a new NGateX Admin API client.
// baseURL should be like "http://127.0.0.1:8081/api/v1" or "http://127.0.0.1:8081".
func New(baseURL string, opts ...Option) *Client {
	baseURL = strings.TrimSuffix(baseURL, "/")
	if !strings.HasSuffix(baseURL, "/api/v1") {
		baseURL = baseURL + "/api/v1"
	}

	c := &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// BaseURL returns the configured base URL.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// SetToken updates the client's auth token in a thread-safe manner.
func (c *Client) SetToken(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.token = token
}

// GetToken returns the currently configured auth token.
func (c *Client) GetToken() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.token
}

// SetAPIKey updates the client's API key in a thread-safe manner.
func (c *Client) SetAPIKey(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.apiKey = key
}

// GetAPIKey returns the currently configured API key.
func (c *Client) GetAPIKey() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.apiKey
}

// ClearAuth removes all authentication tokens and API keys.
func (c *Client) ClearAuth() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.token = ""
	c.apiKey = ""
}

// IsAuthenticated checks whether the client has an active token or API key.
func (c *Client) IsAuthenticated() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.token != "" || c.apiKey != ""
}

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}, out interface{}) error {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	fullURL := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	c.mu.RLock()
	tok := c.token
	key := c.apiKey
	c.mu.RUnlock()

	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	if key != "" {
		req.Header.Set("X-API-Key", key)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request (%s %s): %w", method, path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		var errObj map[string]string
		if json.Unmarshal(respBody, &errObj) == nil && errObj["error"] != "" {
			return fmt.Errorf("admin API error (%d): %s", resp.StatusCode, errObj["error"])
		}
		return fmt.Errorf("admin API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	if out != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}

	return nil
}

// --- System & Status ---

// GetHealth checks gateway health.
func (c *Client) GetHealth(ctx context.Context) (*HealthStatus, error) {
	// /api/health is outside /api/v1
	healthURL := strings.TrimSuffix(c.baseURL, "/api/v1") + "/api/health"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var h HealthStatus
	if err := json.NewDecoder(resp.Body).Decode(&h); err != nil {
		return nil, err
	}
	return &h, nil
}

// GetStatus returns the gateway runtime status.
func (c *Client) GetStatus(ctx context.Context) (*SystemStatus, error) {
	var status SystemStatus
	if err := c.doRequest(ctx, http.MethodGet, "/status", nil, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// RestartSystem triggers a configuration reload and server components restart.
func (c *Client) RestartSystem(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := c.doRequest(ctx, http.MethodPost, "/system/restart", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetMetricsSummary returns summary metrics.
func (c *Client) GetMetricsSummary(ctx context.Context) (*MetricsSummary, error) {
	summaryURL := strings.TrimSuffix(c.baseURL, "/api/v1") + "/api/metrics/summary"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, summaryURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var ms MetricsSummary
	if err := json.NewDecoder(resp.Body).Decode(&ms); err != nil {
		return nil, err
	}
	return &ms, nil
}

// GetMetricsRaw returns Prometheus text format metrics.
func (c *Client) GetMetricsRaw(ctx context.Context) (string, error) {
	metricsURL := strings.TrimSuffix(c.baseURL, "/api/v1") + "/api/metrics"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, metricsURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// GetAnalytics returns detailed traffic analytics.
func (c *Client) GetAnalytics(ctx context.Context) (map[string]interface{}, error) {
	var analytics map[string]interface{}
	if err := c.doRequest(ctx, http.MethodGet, "/analytics", nil, &analytics); err != nil {
		return nil, err
	}
	return analytics, nil
}

// --- Auth & Setup ---

// SetupInitialAdmin registers the initial administrator account.
func (c *Client) SetupInitialAdmin(ctx context.Context, username, password string) (map[string]interface{}, error) {
	var resp map[string]interface{}
	body := map[string]string{"username": username, "password": password}
	if err := c.doRequest(ctx, http.MethodPost, "/setup", body, &resp); err != nil {
		return nil, err
	}
	if tok, ok := resp["token"].(string); ok && tok != "" {
		c.SetToken(tok)
	}
	return resp, nil
}

// Login authenticates with username and password and returns a JWT token.
func (c *Client) Login(ctx context.Context, username, password string) (*LoginResponse, error) {
	var resp LoginResponse
	body := LoginRequest{Username: username, Password: password}
	if err := c.doRequest(ctx, http.MethodPost, "/auth/login", body, &resp); err != nil {
		return nil, err
	}
	if resp.Token != "" {
		c.SetToken(resp.Token)
	}
	return &resp, nil
}

// GetAuthMe returns the current authenticated identity.
func (c *Client) GetAuthMe(ctx context.Context) (map[string]interface{}, error) {
	var resp map[string]interface{}
	if err := c.doRequest(ctx, http.MethodGet, "/auth/me", nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// --- Configuration ---

// GetConfig returns the active configuration.
func (c *Client) GetConfig(ctx context.Context) (map[string]interface{}, error) {
	var cfg map[string]interface{}
	if err := c.doRequest(ctx, http.MethodGet, "/config", nil, &cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// UpdateConfig saves a new active configuration.
func (c *Client) UpdateConfig(ctx context.Context, cfg interface{}) error {
	return c.doRequest(ctx, http.MethodPut, "/config", cfg, nil)
}

// ReloadConfig reloads configuration from disk.
func (c *Client) ReloadConfig(ctx context.Context) (map[string]interface{}, error) {
	var resp map[string]interface{}
	if err := c.doRequest(ctx, http.MethodPost, "/config/reload", nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ValidatePort checks if a port is available for binding.
func (c *Client) ValidatePort(ctx context.Context, port int) (bool, string, error) {
	var resp struct {
		Available bool   `json:"available"`
		Message   string `json:"message"`
	}
	if err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/config/validate-port?port=%d", port), nil, &resp); err != nil {
		return false, "", err
	}
	return resp.Available, resp.Message, nil
}

// --- Routes ---

// ListRoutes retrieves all routes, optionally filtered by project.
func (c *Client) ListRoutes(ctx context.Context, projectID string) ([]Route, error) {
	path := "/routes"
	if projectID != "" {
		path += "?project_id=" + url.QueryEscape(projectID)
	}
	var routes []Route
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &routes); err != nil {
		return nil, err
	}
	return routes, nil
}

// GetRoute returns details of a single route.
func (c *Client) GetRoute(ctx context.Context, id string) (*Route, error) {
	var r Route
	if err := c.doRequest(ctx, http.MethodGet, "/routes/"+url.PathEscape(id), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// CreateRoute registers a new route.
func (c *Client) CreateRoute(ctx context.Context, route *Route) (*Route, error) {
	var created Route
	if err := c.doRequest(ctx, http.MethodPost, "/routes", route, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// UpdateRoute updates an existing route.
func (c *Client) UpdateRoute(ctx context.Context, id string, route *Route) (*Route, error) {
	var updated Route
	if err := c.doRequest(ctx, http.MethodPut, "/routes/"+url.PathEscape(id), route, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteRoute deletes a route.
func (c *Client) DeleteRoute(ctx context.Context, id string) error {
	return c.doRequest(ctx, http.MethodDelete, "/routes/"+url.PathEscape(id), nil, nil)
}

// --- Services ---

// ListServices returns all upstream services.
func (c *Client) ListServices(ctx context.Context, projectID string) ([]Service, error) {
	path := "/services"
	if projectID != "" {
		path += "?project_id=" + url.QueryEscape(projectID)
	}
	var services []Service
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &services); err != nil {
		return nil, err
	}
	return services, nil
}

// GetService returns details of a service.
func (c *Client) GetService(ctx context.Context, id string) (*Service, error) {
	var s Service
	if err := c.doRequest(ctx, http.MethodGet, "/services/"+url.PathEscape(id), nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// CreateService creates a new upstream service.
func (c *Client) CreateService(ctx context.Context, service *Service) (*Service, error) {
	var created Service
	if err := c.doRequest(ctx, http.MethodPost, "/services", service, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// UpdateService updates an existing upstream service.
func (c *Client) UpdateService(ctx context.Context, id string, service *Service) (*Service, error) {
	var updated Service
	if err := c.doRequest(ctx, http.MethodPut, "/services/"+url.PathEscape(id), service, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteService deletes an upstream service.
func (c *Client) DeleteService(ctx context.Context, id string) error {
	return c.doRequest(ctx, http.MethodDelete, "/services/"+url.PathEscape(id), nil, nil)
}

// --- Users ---

// ListUsers returns all users.
func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	var users []User
	if err := c.doRequest(ctx, http.MethodGet, "/users", nil, &users); err != nil {
		return nil, err
	}
	return users, nil
}

// GetUser returns details of a user.
func (c *Client) GetUser(ctx context.Context, id string) (*User, error) {
	var u User
	if err := c.doRequest(ctx, http.MethodGet, "/users/"+url.PathEscape(id), nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// CreateUser creates a new user.
func (c *Client) CreateUser(ctx context.Context, req CreateUserRequest) (*User, error) {
	var u User
	if err := c.doRequest(ctx, http.MethodPost, "/users", req, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// UpdateUser updates a user's role or password.
func (c *Client) UpdateUser(ctx context.Context, id string, req UpdateUserRequest) (*User, error) {
	var u User
	if err := c.doRequest(ctx, http.MethodPut, "/users/"+url.PathEscape(id), req, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// DeleteUser deletes a user.
func (c *Client) DeleteUser(ctx context.Context, id string) error {
	return c.doRequest(ctx, http.MethodDelete, "/users/"+url.PathEscape(id), nil, nil)
}

// --- Roles ---

// ListRoles returns all RBAC roles.
func (c *Client) ListRoles(ctx context.Context) ([]RoleInfo, error) {
	var roles []RoleInfo
	if err := c.doRequest(ctx, http.MethodGet, "/roles", nil, &roles); err != nil {
		return nil, err
	}
	return roles, nil
}

// SaveRole creates or updates an RBAC role.
func (c *Client) SaveRole(ctx context.Context, name string, permissions []string) error {
	body := map[string]interface{}{
		"name":        name,
		"permissions": permissions,
	}
	return c.doRequest(ctx, http.MethodPut, "/roles/"+url.PathEscape(name), body, nil)
}

// DeleteRole removes an RBAC role.
func (c *Client) DeleteRole(ctx context.Context, name string) error {
	return c.doRequest(ctx, http.MethodDelete, "/roles/"+url.PathEscape(name), nil, nil)
}

// --- API Keys ---

// ListAPIKeys returns all API keys.
func (c *Client) ListAPIKeys(ctx context.Context) ([]APIKey, error) {
	var keys []APIKey
	if err := c.doRequest(ctx, http.MethodGet, "/apikeys", nil, &keys); err != nil {
		return nil, err
	}
	return keys, nil
}

// CreateAPIKey generates a new API key.
func (c *Client) CreateAPIKey(ctx context.Context, req CreateAPIKeyRequest) (*APIKey, error) {
	var key APIKey
	if err := c.doRequest(ctx, http.MethodPost, "/apikeys", req, &key); err != nil {
		return nil, err
	}
	return &key, nil
}

// RevokeAPIKey revokes an API key.
func (c *Client) RevokeAPIKey(ctx context.Context, id string) error {
	return c.doRequest(ctx, http.MethodDelete, "/apikeys/"+url.PathEscape(id), nil, nil)
}

// --- Projects ---

// ListProjects returns all workspace projects.
func (c *Client) ListProjects(ctx context.Context) ([]Project, error) {
	var projects []Project
	if err := c.doRequest(ctx, http.MethodGet, "/projects", nil, &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

// GetProject returns a single project.
func (c *Client) GetProject(ctx context.Context, id string) (*Project, error) {
	var p Project
	if err := c.doRequest(ctx, http.MethodGet, "/projects/"+url.PathEscape(id), nil, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateProject creates a project.
func (c *Client) CreateProject(ctx context.Context, p *Project) (*Project, error) {
	var created Project
	if err := c.doRequest(ctx, http.MethodPost, "/projects", p, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// UpdateProject updates a project.
func (c *Client) UpdateProject(ctx context.Context, id string, p *Project) (*Project, error) {
	var updated Project
	if err := c.doRequest(ctx, http.MethodPut, "/projects/"+url.PathEscape(id), p, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteProject deletes a project.
func (c *Client) DeleteProject(ctx context.Context, id string) error {
	return c.doRequest(ctx, http.MethodDelete, "/projects/"+url.PathEscape(id), nil, nil)
}

// --- Features ---

// ListFeatures returns status of all feature nodes.
func (c *Client) ListFeatures(ctx context.Context) ([]FeatureStatus, error) {
	var features []FeatureStatus
	if err := c.doRequest(ctx, http.MethodGet, "/features", nil, &features); err != nil {
		return nil, err
	}
	return features, nil
}

// EnableFeature enables a feature.
func (c *Client) EnableFeature(ctx context.Context, name string) error {
	return c.doRequest(ctx, http.MethodPut, "/features/"+url.PathEscape(name)+"/enable", nil, nil)
}

// DisableFeature disables a feature.
func (c *Client) DisableFeature(ctx context.Context, name string) error {
	return c.doRequest(ctx, http.MethodPut, "/features/"+url.PathEscape(name)+"/disable", nil, nil)
}

// ConfigureFeature reconfigures a feature.
func (c *Client) ConfigureFeature(ctx context.Context, name string, config interface{}) error {
	return c.doRequest(ctx, http.MethodPut, "/features/"+url.PathEscape(name)+"/config", config, nil)
}

// --- Policies, Rate Limits, Circuit Breakers, Certificates ---

// GetPolicies returns security policies.
func (c *Client) GetPolicies(ctx context.Context) (map[string]interface{}, error) {
	var policies map[string]interface{}
	if err := c.doRequest(ctx, http.MethodGet, "/policies", nil, &policies); err != nil {
		return nil, err
	}
	return policies, nil
}

// UpdatePolicies updates security policies.
func (c *Client) UpdatePolicies(ctx context.Context, policies interface{}) error {
	return c.doRequest(ctx, http.MethodPut, "/policies", policies, nil)
}

// GetRateLimits returns rate limiting configuration.
func (c *Client) GetRateLimits(ctx context.Context) (map[string]interface{}, error) {
	var rl map[string]interface{}
	if err := c.doRequest(ctx, http.MethodGet, "/ratelimits", nil, &rl); err != nil {
		return nil, err
	}
	return rl, nil
}

// UpdateRateLimits updates rate limit settings.
func (c *Client) UpdateRateLimits(ctx context.Context, rl interface{}) error {
	return c.doRequest(ctx, http.MethodPut, "/ratelimits", rl, nil)
}

// GetCircuitBreakers returns circuit breaker settings.
func (c *Client) GetCircuitBreakers(ctx context.Context) (map[string]interface{}, error) {
	var cb map[string]interface{}
	if err := c.doRequest(ctx, http.MethodGet, "/circuitbreakers", nil, &cb); err != nil {
		return nil, err
	}
	return cb, nil
}

// UpdateCircuitBreakers updates circuit breaker configuration.
func (c *Client) UpdateCircuitBreakers(ctx context.Context, cb interface{}) error {
	return c.doRequest(ctx, http.MethodPut, "/circuitbreakers", cb, nil)
}

// GetCertificates returns TLS certificate configuration.
func (c *Client) GetCertificates(ctx context.Context) (map[string]interface{}, error) {
	var certs map[string]interface{}
	if err := c.doRequest(ctx, http.MethodGet, "/certificates", nil, &certs); err != nil {
		return nil, err
	}
	return certs, nil
}

// UpdateCertificates updates TLS certificate settings.
func (c *Client) UpdateCertificates(ctx context.Context, certs interface{}) error {
	return c.doRequest(ctx, http.MethodPut, "/certificates", certs, nil)
}

// --- Backups ---

// ListBackups lists all available backup files.
func (c *Client) ListBackups(ctx context.Context) ([]BackupEntry, error) {
	var backups []BackupEntry
	if err := c.doRequest(ctx, http.MethodGet, "/backup", nil, &backups); err != nil {
		return nil, err
	}
	return backups, nil
}

// CreateBackup generates an immediate snapshot backup.
func (c *Client) CreateBackup(ctx context.Context) (map[string]interface{}, error) {
	var resp map[string]interface{}
	if err := c.doRequest(ctx, http.MethodPost, "/backup/create", nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// RestoreBackup restores from a backup file.
func (c *Client) RestoreBackup(ctx context.Context, filename string) (map[string]interface{}, error) {
	var resp map[string]interface{}
	if err := c.doRequest(ctx, http.MethodPost, "/backup/restore/"+url.PathEscape(filename), nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteBackup removes a backup file.
func (c *Client) DeleteBackup(ctx context.Context, filename string) error {
	return c.doRequest(ctx, http.MethodDelete, "/backup/"+url.PathEscape(filename), nil, nil)
}

// --- Audit Logs ---

// ListAuditLogs returns recent audit logs with optional filters.
func (c *Client) ListAuditLogs(ctx context.Context, filter AuditLogFilter) ([]AuditLogEntry, error) {
	path := "/audit"
	var params []string
	if filter.Limit > 0 {
		params = append(params, fmt.Sprintf("limit=%d", filter.Limit))
	}
	if filter.Action != "" {
		params = append(params, "action="+url.QueryEscape(filter.Action))
	}
	if filter.Actor != "" {
		params = append(params, "actor="+url.QueryEscape(filter.Actor))
	}
	if len(params) > 0 {
		path += "?" + strings.Join(params, "&")
	}

	var logs []AuditLogEntry
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}
