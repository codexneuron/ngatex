package mcp_server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/saim-sahabir/ngatex/pkg/client"
)

// ToolHandler defines a function that executes an MCP tool within a session.
type ToolHandler func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error)

// RegisteredTool binds a Tool definition to its execution handler and auth requirement.
type RegisteredTool struct {
	Tool        Tool
	Handler     ToolHandler
	RequireAuth bool
}

// GetToolRegistry returns the map of all registered MCP tools.
func GetToolRegistry() map[string]RegisteredTool {
	registry := make(map[string]RegisteredTool)

	register := func(tool Tool, requireAuth bool, handler ToolHandler) {
		registry[tool.Name] = RegisteredTool{
			Tool:        tool,
			Handler:     handler,
			RequireAuth: requireAuth,
		}
	}

	// ==========================================
	// 0. AUTHENTICATION & SESSION MANAGEMENT
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_login",
			Description: "Log in to the NGateX Gateway using a username and password. This establishes an authenticated session with a signed JWT token and unlocks all management and operational tools.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"username": {
						Type:        "string",
						Description: "The admin or operator username.",
					},
					"password": {
						Type:        "string",
						Description: "The account password.",
					},
				},
				Required: []string{"username", "password"},
			},
		},
		false,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			username := getString(args, "username")
			password := getString(args, "password")
			status, err := sm.Login(ctx, username, password)
			if err != nil {
				return "", err
			}
			return toJSON(status)
		},
	)

	register(
		Tool{
			Name:        "ngatex_logout",
			Description: "Log out from the NGateX Gateway session, clearing the current auth token and locking protected tools until the next login.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		false,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			status := sm.Logout()
			return toJSON(status)
		},
	)

	register(
		Tool{
			Name:        "ngatex_auth_status",
			Description: "Check the current authentication and session status (logged-in username, role, token state, and backend connection).",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		false,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			status := sm.GetStatus()
			return toJSON(status)
		},
	)

	register(
		Tool{
			Name:        "ngatex_setup",
			Description: "Initialize the root SuperAdmin account on a brand new NGateX Gateway installation and automatically log in to the session.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"username": {
						Type:        "string",
						Description: "Root administrator username (min 3 chars).",
					},
					"password": {
						Type:        "string",
						Description: "Root administrator password (min 8 chars).",
					},
				},
				Required: []string{"username", "password"},
			},
		},
		false,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			username := getString(args, "username")
			password := getString(args, "password")
			status, err := sm.Setup(ctx, username, password)
			if err != nil {
				return "", err
			}
			return toJSON(status)
		},
	)

	// ==========================================
	// 1. SYSTEM, STATUS & METRICS
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_get_status",
			Description: "Get the current running status, version, database/cache backends, and server endpoints of the NGateX Gateway.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			status, err := sm.GetClient().GetStatus(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(status)
		},
	)

	register(
		Tool{
			Name:        "ngatex_get_metrics",
			Description: "Get runtime summary metrics including total requests, active connections, error counts, latency percentiles (P95/P99), and uptime.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"raw_prometheus": {
						Type:        "boolean",
						Description: "If true, returns the raw Prometheus text-format metrics instead of the JSON summary.",
					},
				},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			if raw, ok := args["raw_prometheus"].(bool); ok && raw {
				return sm.GetClient().GetMetricsRaw(ctx)
			}
			summary, err := sm.GetClient().GetMetricsSummary(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(summary)
		},
	)

	register(
		Tool{
			Name:        "ngatex_get_analytics",
			Description: "Get detailed analytics data including traffic rates, status code distribution, and top route activity.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			analytics, err := sm.GetClient().GetAnalytics(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(analytics)
		},
	)

	register(
		Tool{
			Name:        "ngatex_system_restart",
			Description: "Trigger a live reload of configuration and restart/rebind of internal gateway components without killing the master process.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			resp, err := sm.GetClient().RestartSystem(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(resp)
		},
	)

	// ==========================================
	// 2. CONFIGURATION MANAGEMENT & PORTS
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_get_config",
			Description: "Get the full active configuration of the gateway (server, database, cache, auth, features, logging, roles).",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			cfg, err := sm.GetClient().GetConfig(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(cfg)
		},
	)

	register(
		Tool{
			Name:        "ngatex_update_config",
			Description: "Update the full active configuration of the gateway.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"config": {
						Type:        "object",
						Description: "The full JSON configuration object to apply.",
					},
				},
				Required: []string{"config"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			cfg, ok := args["config"]
			if !ok {
				return "", fmt.Errorf("missing required argument 'config'")
			}
			if err := sm.GetClient().UpdateConfig(ctx, cfg); err != nil {
				return "", err
			}
			return `{"status":"success","message":"Gateway configuration updated successfully"}`, nil
		},
	)

	register(
		Tool{
			Name:        "ngatex_reload_config",
			Description: "Reload configuration from the active config file on disk.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			resp, err := sm.GetClient().ReloadConfig(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(resp)
		},
	)

	register(
		Tool{
			Name:        "ngatex_validate_port",
			Description: "Check if a target network port is available for binding on the host.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"port": {
						Type:        "integer",
						Description: "The port number to check (e.g. 8080, 443).",
					},
				},
				Required: []string{"port"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			port := getInt(args, "port")
			if port <= 0 || port > 65535 {
				return "", fmt.Errorf("invalid port number: %d", port)
			}
			avail, msg, err := sm.GetClient().ValidatePort(ctx, port)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf(`{"port":%d,"available":%t,"message":%q}`, port, avail, msg), nil
		},
	)

	// ==========================================
	// 3. PROXY ROUTES MANAGEMENT
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_list_routes",
			Description: "List all configured proxy routes, optionally filtered by project namespace.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"project_id": {
						Type:        "string",
						Description: "Filter routes belonging to a specific project ID (e.g. 'default').",
					},
				},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			projectID := getString(args, "project_id")
			routes, err := sm.GetClient().ListRoutes(ctx, projectID)
			if err != nil {
				return "", err
			}
			return toJSON(routes)
		},
	)

	register(
		Tool{
			Name:        "ngatex_get_route",
			Description: "Get details and settings of a specific proxy route by its ID.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "Unique route ID (e.g. 'users-api', 'payments-route').",
					},
				},
				Required: []string{"id"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			id := getString(args, "id")
			route, err := sm.GetClient().GetRoute(ctx, id)
			if err != nil {
				return "", err
			}
			return toJSON(route)
		},
	)

	register(
		Tool{
			Name:        "ngatex_create_route",
			Description: "Create a new proxy route connecting an incoming URL path pattern to an upstream target service.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "Unique route identifier.",
					},
					"path": {
						Type:        "string",
						Description: "URL path matcher pattern (e.g. '/api/v1/orders/*', '/auth/*').",
					},
					"upstream": {
						Type:        "string",
						Description: "Upstream target URL (e.g. 'http://127.0.0.1:9000') or registered service name (e.g. 'auth-service').",
					},
					"methods": {
						Type:        "string",
						Description: "Allowed HTTP methods, comma-separated (e.g. 'GET,POST,PUT'). Leave empty for all methods.",
					},
					"strip_prefix": {
						Type:        "boolean",
						Description: "If true, strips the matched route prefix before forwarding to the upstream.",
					},
					"project_id": {
						Type:        "string",
						Description: "Project namespace (defaults to 'default').",
					},
					"timeout_ms": {
						Type:        "integer",
						Description: "Request timeout in milliseconds for this route (e.g. 5000).",
					},
					"rate_limit_rps": {
						Type:        "integer",
						Description: "Route-specific rate limit in requests per second.",
					},
					"rate_limit_burst": {
						Type:        "integer",
						Description: "Route-specific burst allowance.",
					},
					"manage_redirects": {
						Type:        "boolean",
						Description: "If true, gateway rewrites upstream 3xx redirect Location headers to point back to the gateway.",
					},
				},
				Required: []string{"id", "path", "upstream"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			r := client.Route{
				ID:              getString(args, "id"),
				Path:            getString(args, "path"),
				Upstream:        getString(args, "upstream"),
				Methods:         getString(args, "methods"),
				ProjectID:       getStringDefault(args, "project_id", "default"),
				Version:         getString(args, "version"),
				StripPrefix:     getBool(args, "strip_prefix"),
				TimeoutMs:       getInt(args, "timeout_ms"),
				RateLimitRPS:    getInt(args, "rate_limit_rps"),
				RateLimitBurst:  getInt(args, "rate_limit_burst"),
				ManageRedirects: getBool(args, "manage_redirects"),
			}
			created, err := sm.GetClient().CreateRoute(ctx, &r)
			if err != nil {
				return "", err
			}
			return toJSON(created)
		},
	)

	register(
		Tool{
			Name:        "ngatex_update_route",
			Description: "Update an existing proxy route's path, upstream, timeout, or rate limiting parameters.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "The ID of the route to update.",
					},
					"path": {
						Type:        "string",
						Description: "New URL path matcher pattern.",
					},
					"upstream": {
						Type:        "string",
						Description: "Target upstream URL or service name.",
					},
					"methods": {
						Type:        "string",
						Description: "Allowed HTTP methods, comma-separated.",
					},
					"strip_prefix": {
						Type:        "boolean",
						Description: "Whether to strip the route prefix.",
					},
					"timeout_ms": {
						Type:        "integer",
						Description: "Request timeout in milliseconds.",
					},
					"rate_limit_rps": {
						Type:        "integer",
						Description: "Route-specific rate limit in requests per second.",
					},
					"rate_limit_burst": {
						Type:        "integer",
						Description: "Route-specific burst allowance.",
					},
					"manage_redirects": {
						Type:        "boolean",
						Description: "Whether to manage upstream redirects.",
					},
				},
				Required: []string{"id"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			id := getString(args, "id")
			existing, err := sm.GetClient().GetRoute(ctx, id)
			if err != nil {
				return "", err
			}

			if p := getString(args, "path"); p != "" {
				existing.Path = p
			}
			if u := getString(args, "upstream"); u != "" {
				existing.Upstream = u
			}
			if m, ok := args["methods"].(string); ok {
				existing.Methods = m
			}
			if sp, ok := args["strip_prefix"].(bool); ok {
				existing.StripPrefix = sp
			}
			if tm := getInt(args, "timeout_ms"); tm > 0 {
				existing.TimeoutMs = tm
			}
			if rps := getInt(args, "rate_limit_rps"); rps > 0 {
				existing.RateLimitRPS = rps
			}
			if burst := getInt(args, "rate_limit_burst"); burst > 0 {
				existing.RateLimitBurst = burst
			}
			if mr, ok := args["manage_redirects"].(bool); ok {
				existing.ManageRedirects = mr
			}

			updated, err := sm.GetClient().UpdateRoute(ctx, id, existing)
			if err != nil {
				return "", err
			}
			return toJSON(updated)
		},
	)

	register(
		Tool{
			Name:        "ngatex_delete_route",
			Description: "Delete a proxy route by ID.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "The ID of the route to delete.",
					},
				},
				Required: []string{"id"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			id := getString(args, "id")
			if err := sm.GetClient().DeleteRoute(ctx, id); err != nil {
				return "", err
			}
			return fmt.Sprintf(`{"status":"success","message":"Route %s deleted successfully"}`, id), nil
		},
	)

	register(
		Tool{
			Name:        "ngatex_test_route_request",
			Description: "Send a live HTTP test request through the gateway to verify routing, headers, status codes, and upstream latency.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"path": {
						Type:        "string",
						Description: "The request path to test (e.g. '/api/v1/users', '/health').",
					},
					"method": {
						Type:        "string",
						Description: "HTTP method: GET, POST, PUT, DELETE, PATCH, OPTIONS (default: GET).",
					},
					"headers": {
						Type:        "object",
						Description: "Optional key-value map of HTTP headers to include.",
					},
					"body": {
						Type:        "string",
						Description: "Optional request body string for POST/PUT requests.",
					},
				},
				Required: []string{"path"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			c := sm.GetClient()
			status, err := c.GetStatus(ctx)
			if err != nil {
				return "", fmt.Errorf("failed to reach gateway status: %w", err)
			}
			publicURL := status.PublicURL
			if publicURL == "" {
				publicURL = "http://127.0.0.1:8080"
			}

			path := getString(args, "path")
			if !strings.HasPrefix(path, "/") {
				path = "/" + path
			}
			method := getStringDefault(args, "method", "GET")
			targetURL := strings.TrimSuffix(publicURL, "/") + path

			var reqBody io.Reader
			if b := getString(args, "body"); b != "" {
				reqBody = strings.NewReader(b)
			}

			httpReq, err := http.NewRequestWithContext(ctx, method, targetURL, reqBody)
			if err != nil {
				return "", fmt.Errorf("failed to build test request: %w", err)
			}

			if hdrs, ok := args["headers"].(map[string]interface{}); ok {
				for k, v := range hdrs {
					httpReq.Header.Set(k, fmt.Sprint(v))
				}
			}

			start := time.Now()
			httpClient := &http.Client{Timeout: 10 * time.Second}
			resp, err := httpClient.Do(httpReq)
			latency := time.Since(start)

			if err != nil {
				return "", fmt.Errorf("test request failed: %w", err)
			}
			defer resp.Body.Close()

			respBody, _ := io.ReadAll(resp.Body)
			bodyStr := string(respBody)
			if len(bodyStr) > 4096 {
				bodyStr = bodyStr[:4096] + "... (truncated)"
			}

			respHeaders := make(map[string]string)
			for k, v := range resp.Header {
				respHeaders[k] = strings.Join(v, ", ")
			}

			result := map[string]interface{}{
				"url":            targetURL,
				"method":         method,
				"status_code":    resp.StatusCode,
				"latency_ms":     latency.Milliseconds(),
				"response_headers": respHeaders,
				"response_body":  bodyStr,
			}
			return toJSON(result)
		},
	)

	// ==========================================
	// 4. UPSTREAM SERVICES MANAGEMENT
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_list_services",
			Description: "List all upstream backend services, endpoints, and load balancing algorithms.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"project_id": {
						Type:        "string",
						Description: "Optional project namespace filter.",
					},
				},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			projectID := getString(args, "project_id")
			services, err := sm.GetClient().ListServices(ctx, projectID)
			if err != nil {
				return "", err
			}
			return toJSON(services)
		},
	)

	register(
		Tool{
			Name:        "ngatex_get_service",
			Description: "Get details of an upstream backend service by ID.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "Unique service ID (e.g. 'auth-service', 'payment-api').",
					},
				},
				Required: []string{"id"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			id := getString(args, "id")
			svc, err := sm.GetClient().GetService(ctx, id)
			if err != nil {
				return "", err
			}
			return toJSON(svc)
		},
	)

	register(
		Tool{
			Name:        "ngatex_create_service",
			Description: "Register a new upstream backend service with one or more host:port endpoints and load balancer policy.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "Unique service ID.",
					},
					"name": {
						Type:        "string",
						Description: "Human-readable service name.",
					},
					"endpoints": {
						Type:        "string",
						Description: "JSON array string of backend endpoints, e.g. '[{\"address\":\"10.0.1.25\",\"port\":8080,\"weight\":1}]'.",
					},
					"load_balancer": {
						Type:        "string",
						Description: "Load balancing policy: 'round_robin', 'least_conn', 'weighted', 'ip_hash', 'random'.",
					},
					"project_id": {
						Type:        "string",
						Description: "Project namespace (defaults to 'default').",
					},
				},
				Required: []string{"id", "name", "endpoints"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			s := client.Service{
				ID:           getString(args, "id"),
				Name:         getString(args, "name"),
				Endpoints:    getString(args, "endpoints"),
				LoadBalancer: getStringDefault(args, "load_balancer", "round_robin"),
				ProjectID:    getStringDefault(args, "project_id", "default"),
			}
			created, err := sm.GetClient().CreateService(ctx, &s)
			if err != nil {
				return "", err
			}
			return toJSON(created)
		},
	)

	register(
		Tool{
			Name:        "ngatex_update_service",
			Description: "Update an upstream backend service's endpoints, name, or load balancer algorithm.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "The ID of the service to update.",
					},
					"name": {
						Type:        "string",
						Description: "Updated service name.",
					},
					"endpoints": {
						Type:        "string",
						Description: "Updated endpoints JSON string.",
					},
					"load_balancer": {
						Type:        "string",
						Description: "Updated load balancing algorithm.",
					},
				},
				Required: []string{"id"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			id := getString(args, "id")
			existing, err := sm.GetClient().GetService(ctx, id)
			if err != nil {
				return "", err
			}

			if n := getString(args, "name"); n != "" {
				existing.Name = n
			}
			if ep := getString(args, "endpoints"); ep != "" {
				existing.Endpoints = ep
			}
			if lb := getString(args, "load_balancer"); lb != "" {
				existing.LoadBalancer = lb
			}

			updated, err := sm.GetClient().UpdateService(ctx, id, existing)
			if err != nil {
				return "", err
			}
			return toJSON(updated)
		},
	)

	register(
		Tool{
			Name:        "ngatex_delete_service",
			Description: "Delete an upstream service by ID.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "The ID of the service to delete.",
					},
				},
				Required: []string{"id"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			id := getString(args, "id")
			if err := sm.GetClient().DeleteService(ctx, id); err != nil {
				return "", err
			}
			return fmt.Sprintf(`{"status":"success","message":"Service %s deleted successfully"}`, id), nil
		},
	)

	// ==========================================
	// 5. USER MANAGEMENT & RBAC ROLES
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_list_users",
			Description: "List all administrative and operational user accounts in NGateX.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			users, err := sm.GetClient().ListUsers(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(users)
		},
	)

	register(
		Tool{
			Name:        "ngatex_create_user",
			Description: "Create a new management user with specified username, password, and RBAC role.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"username": {
						Type:        "string",
						Description: "Account username (3-64 chars, alphanumeric, '.', '_', '-').",
					},
					"password": {
						Type:        "string",
						Description: "Account password (8-128 chars).",
					},
					"role": {
						Type:        "string",
						Description: "Assigned RBAC role: 'SuperAdmin', 'Admin', 'Operator', 'Viewer', or custom configured role.",
					},
				},
				Required: []string{"username", "password", "role"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			req := client.CreateUserRequest{
				Username: getString(args, "username"),
				Password: getString(args, "password"),
				Role:     getString(args, "role"),
			}
			user, err := sm.GetClient().CreateUser(ctx, req)
			if err != nil {
				return "", err
			}
			return toJSON(user)
		},
	)

	register(
		Tool{
			Name:        "ngatex_delete_user",
			Description: "Delete a user account by ID.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "The ID of the user to delete.",
					},
				},
				Required: []string{"id"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			id := getString(args, "id")
			if err := sm.GetClient().DeleteUser(ctx, id); err != nil {
				return "", err
			}
			return fmt.Sprintf(`{"status":"success","message":"User %s deleted successfully"}`, id), nil
		},
	)

	register(
		Tool{
			Name:        "ngatex_list_roles",
			Description: "List all RBAC roles (both system built-in and dynamic) and their associated permission sets.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			roles, err := sm.GetClient().ListRoles(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(roles)
		},
	)

	register(
		Tool{
			Name:        "ngatex_save_role",
			Description: "Create or update a custom RBAC role with specific permissions.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"name": {
						Type:        "string",
						Description: "The role name (e.g. 'devops', 'auditor').",
					},
					"permissions": {
						Type:        "string",
						Description: "Comma-separated list of permissions: 'read', 'write', 'delete', 'admin'.",
					},
				},
				Required: []string{"name", "permissions"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			name := getString(args, "name")
			permsStr := getString(args, "permissions")
			perms := strings.Split(permsStr, ",")
			for i := range perms {
				perms[i] = strings.TrimSpace(perms[i])
			}

			if err := sm.GetClient().SaveRole(ctx, name, perms); err != nil {
				return "", err
			}
			return fmt.Sprintf(`{"status":"success","message":"Role %s saved successfully with permissions: %s"}`, name, strings.Join(perms, ", ")), nil
		},
	)

	// ==========================================
	// 6. API KEYS MANAGEMENT
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_list_apikeys",
			Description: "List all active API keys and their expiration dates.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			keys, err := sm.GetClient().ListAPIKeys(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(keys)
		},
	)

	register(
		Tool{
			Name:        "ngatex_create_apikey",
			Description: "Generate a new API key with an assigned role and validity period.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"role": {
						Type:        "string",
						Description: "Assigned RBAC role for requests bearing this API key.",
					},
					"expires_in": {
						Type:        "string",
						Description: "Expiry duration string (e.g. '720h', '24h', '30m'). Defaults to 720h (30 days).",
					},
				},
				Required: []string{"role"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			req := client.CreateAPIKeyRequest{
				Role:      getString(args, "role"),
				ExpiresIn: getStringDefault(args, "expires_in", "720h"),
			}
			key, err := sm.GetClient().CreateAPIKey(ctx, req)
			if err != nil {
				return "", err
			}
			return toJSON(key)
		},
	)

	register(
		Tool{
			Name:        "ngatex_revoke_apikey",
			Description: "Revoke/delete an API key by its ID.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"id": {
						Type:        "string",
						Description: "The ID of the API key to revoke.",
					},
				},
				Required: []string{"id"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			id := getString(args, "id")
			if err := sm.GetClient().RevokeAPIKey(ctx, id); err != nil {
				return "", err
			}
			return fmt.Sprintf(`{"status":"success","message":"API Key %s revoked successfully"}`, id), nil
		},
	)

	// ==========================================
	// 7. TRAFFIC & RESILIENCE FEATURES
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_list_features",
			Description: "List all resilience feature nodes (rate limiting, circuit breaker, retry, timeout, CORS, compression, request transformation) and their enabled status.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			features, err := sm.GetClient().ListFeatures(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(features)
		},
	)

	register(
		Tool{
			Name:        "ngatex_enable_feature",
			Description: "Enable a specific gateway resilience feature by name (e.g. 'rate_limit', 'circuit_breaker', 'cors', 'retry', 'compression').",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"name": {
						Type:        "string",
						Description: "Feature name: 'rate_limit', 'circuit_breaker', 'cors', 'retry', 'compression', 'transform'.",
					},
				},
				Required: []string{"name"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			name := getString(args, "name")
			if err := sm.GetClient().EnableFeature(ctx, name); err != nil {
				return "", err
			}
			return fmt.Sprintf(`{"status":"success","message":"Feature %s enabled successfully"}`, name), nil
		},
	)

	register(
		Tool{
			Name:        "ngatex_disable_feature",
			Description: "Disable a specific gateway resilience feature by name.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"name": {
						Type:        "string",
						Description: "Feature name to disable.",
					},
				},
				Required: []string{"name"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			name := getString(args, "name")
			if err := sm.GetClient().DisableFeature(ctx, name); err != nil {
				return "", err
			}
			return fmt.Sprintf(`{"status":"success","message":"Feature %s disabled successfully"}`, name), nil
		},
	)

	register(
		Tool{
			Name:        "ngatex_get_ratelimits",
			Description: "Get the global rate limiting policy settings (requests per second, burst allowance, proxy trust).",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			rl, err := sm.GetClient().GetRateLimits(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(rl)
		},
	)

	register(
		Tool{
			Name:        "ngatex_update_ratelimits",
			Description: "Update global rate limiting policy settings.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"enabled": {
						Type:        "boolean",
						Description: "Whether rate limiting is globally active.",
					},
					"requests_per_second": {
						Type:        "integer",
						Description: "Maximum allowed requests per second per client IP.",
					},
					"burst": {
						Type:        "integer",
						Description: "Maximum burst capacity above the rate limit.",
					},
					"trust_proxy": {
						Type:        "boolean",
						Description: "Whether to trust X-Forwarded-For headers for client IP extraction.",
					},
				},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			if err := sm.GetClient().UpdateRateLimits(ctx, args); err != nil {
				return "", err
			}
			return `{"status":"success","message":"Rate limits updated successfully"}`, nil
		},
	)

	register(
		Tool{
			Name:        "ngatex_get_circuitbreakers",
			Description: "Get the global circuit breaker threshold and timeout settings.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			cb, err := sm.GetClient().GetCircuitBreakers(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(cb)
		},
	)

	register(
		Tool{
			Name:        "ngatex_update_circuitbreakers",
			Description: "Update global circuit breaker parameters (failure threshold, recovery timeout, enabled state).",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"enabled": {
						Type:        "boolean",
						Description: "Whether circuit breakers are active.",
					},
					"threshold": {
						Type:        "integer",
						Description: "Number of consecutive failures before tripping the circuit open.",
					},
					"timeout": {
						Type:        "string",
						Description: "Cooldown duration before attempting half-open recovery (e.g. '30s', '1m').",
					},
				},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			if err := sm.GetClient().UpdateCircuitBreakers(ctx, args); err != nil {
				return "", err
			}
			return `{"status":"success","message":"Circuit breakers updated successfully"}`, nil
		},
	)

	register(
		Tool{
			Name:        "ngatex_get_policies",
			Description: "Get all active traffic policies (CORS, timeouts, retry, compression, transform, circuit breakers, rate limits).",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			policies, err := sm.GetClient().GetPolicies(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(policies)
		},
	)

	register(
		Tool{
			Name:        "ngatex_update_policies",
			Description: "Update traffic policies (e.g. CORS rules, timeouts, retry configurations).",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"policies": {
						Type:        "object",
						Description: "Policy settings dictionary to merge and update.",
					},
				},
				Required: []string{"policies"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			p, ok := args["policies"]
			if !ok {
				return "", fmt.Errorf("missing required argument 'policies'")
			}
			if err := sm.GetClient().UpdatePolicies(ctx, p); err != nil {
				return "", err
			}
			return `{"status":"success","message":"Policies updated successfully"}`, nil
		},
	)

	// ==========================================
	// 8. TLS CERTIFICATES
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_get_certificates",
			Description: "Get the current TLS/SSL certificate status and domain names.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			certs, err := sm.GetClient().GetCertificates(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(certs)
		},
	)

	register(
		Tool{
			Name:        "ngatex_update_certificates",
			Description: "Upload or update TLS certificate and private key paths.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"cert_file": {
						Type:        "string",
						Description: "Path to TLS certificate file (PEM format).",
					},
					"key_file": {
						Type:        "string",
						Description: "Path to TLS private key file (PEM format).",
					},
					"enabled": {
						Type:        "boolean",
						Description: "Whether TLS is enabled on public listening ports.",
					},
				},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			if err := sm.GetClient().UpdateCertificates(ctx, args); err != nil {
				return "", err
			}
			return `{"status":"success","message":"TLS certificate configuration updated successfully"}`, nil
		},
	)

	// ==========================================
	// 9. AUDIT LOGS & BACKUPS
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_get_audit_logs",
			Description: "Retrieve recent gateway security and configuration change audit log events.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"limit": {
						Type:        "integer",
						Description: "Maximum number of audit events to return (default: 50).",
					},
					"action": {
						Type:        "string",
						Description: "Filter by action type (e.g. 'CREATE_ROUTE', 'LOGIN', 'UPDATE_CONFIG').",
					},
					"actor": {
						Type:        "string",
						Description: "Filter by username or identity.",
					},
				},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			filter := client.AuditLogFilter{
				Limit:  getInt(args, "limit"),
				Action: getString(args, "action"),
				Actor:  getString(args, "actor"),
			}
			if filter.Limit <= 0 {
				filter.Limit = 50
			}
			logs, err := sm.GetClient().ListAuditLogs(ctx, filter)
			if err != nil {
				return "", err
			}
			return toJSON(logs)
		},
	)

	register(
		Tool{
			Name:        "ngatex_list_backups",
			Description: "List all available configuration and database backup snapshots on disk.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			backups, err := sm.GetClient().ListBackups(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(backups)
		},
	)

	register(
		Tool{
			Name:        "ngatex_create_backup",
			Description: "Create a new timestamped backup snapshot of the database and active configuration.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			resp, err := sm.GetClient().CreateBackup(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(resp)
		},
	)

	register(
		Tool{
			Name:        "ngatex_restore_backup",
			Description: "Restore the gateway configuration and database from a specified backup snapshot file.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"filename": {
						Type:        "string",
						Description: "The backup snapshot filename to restore (e.g. 'ngatex_backup_20260910_120000.db').",
					},
				},
				Required: []string{"filename"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			filename := getString(args, "filename")
			resp, err := sm.GetClient().RestoreBackup(ctx, filename)
			if err != nil {
				return "", err
			}
			return toJSON(resp)
		},
	)

	register(
		Tool{
			Name:        "ngatex_delete_backup",
			Description: "Delete a backup snapshot file from disk.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolProperty{
					"filename": {
						Type:        "string",
						Description: "The backup filename to delete.",
					},
				},
				Required: []string{"filename"},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			filename := getString(args, "filename")
			if err := sm.GetClient().DeleteBackup(ctx, filename); err != nil {
				return "", err
			}
			return fmt.Sprintf(`{"status":"success","message":"Backup %s deleted successfully"}`, filename), nil
		},
	)

	// ==========================================
	// 10. MCP APPS (INTERACTIVE TOOL UI WIDGETS)
	// ==========================================

	register(
		Tool{
			Name:        "ngatex_app_traffic_dashboard",
			Description: "[MCP App] Generates an interactive visual dashboard widget with live metrics, latency percentiles, and gateway capacity for sandboxed UI rendering.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			return GenerateTrafficDashboardApp(ctx, sm.GetClient())
		},
	)

	register(
		Tool{
			Name:        "ngatex_app_route_visualizer",
			Description: "[MCP App] Generates an interactive route topology and upstream mapping visualizer for sandboxed UI rendering.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			return GenerateRouteVisualizerApp(ctx, sm.GetClient())
		},
	)

	register(
		Tool{
			Name:        "ngatex_app_security_auditor",
			Description: "[MCP App] Generates an interactive visual security posture score and audit checklist for sandboxed UI rendering.",
			InputSchema: ToolInputSchema{
				Type:       "object",
				Properties: map[string]ToolProperty{},
			},
		},
		true,
		func(ctx context.Context, sm *SessionManager, args map[string]interface{}) (string, error) {
			return GenerateSecurityAuditorApp(ctx, sm.GetClient())
		},
	)

	return registry
}

// Helpers

func getString(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func getStringDefault(m map[string]interface{}, key string, def string) string {
	if v := getString(m, key); v != "" {
		return v
	}
	return def
}

func getInt(m map[string]interface{}, key string) int {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	}
	return 0
}

func getBool(m map[string]interface{}, key string) bool {
	if m == nil {
		return false
	}
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}

func toJSON(v interface{}) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}
