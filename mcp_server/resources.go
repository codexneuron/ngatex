package mcp_server

import (
	"context"
	"strings"

	"github.com/saim-sahabir/ngatex/pkg/client"
)

// ResourceHandler defines a function that reads an MCP resource.
type ResourceHandler func(ctx context.Context, sm *SessionManager) (string, error)

// RegisteredResource binds a Resource definition to its read handler and auth requirements.
type RegisteredResource struct {
	Resource    Resource
	Handler     ResourceHandler
	RequireAuth bool
}

// GetResourceRegistry returns all available MCP resources.
func GetResourceRegistry() map[string]RegisteredResource {
	registry := make(map[string]RegisteredResource)

	register := func(res Resource, requireAuth bool, handler ResourceHandler) {
		registry[res.URI] = RegisteredResource{
			Resource:    res,
			Handler:     handler,
			RequireAuth: requireAuth,
		}
	}

	// 1. Auth Status (Public / No login required)
	register(
		Resource{
			URI:         "ngatex://auth/status",
			Name:        "NGateX Authentication Status",
			Description: "Current MCP login session state, user role, and gateway connectivity.",
			MimeType:    "application/json",
		},
		false,
		func(ctx context.Context, sm *SessionManager) (string, error) {
			status := sm.GetStatus()
			return toJSON(status)
		},
	)

	// 2. System Status
	register(
		Resource{
			URI:         "ngatex://system/status",
			Name:        "NGateX System Status",
			Description: "Current live runtime status, gateway endpoints, version, and database/cache engine info.",
			MimeType:    "application/json",
		},
		true,
		func(ctx context.Context, sm *SessionManager) (string, error) {
			status, err := sm.GetClient().GetStatus(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(status)
		},
	)

	// 3. Active Configuration
	register(
		Resource{
			URI:         "ngatex://config/active",
			Name:        "NGateX Active Configuration",
			Description: "The current effective configuration of the gateway across all tiers (env, runtime overrides, config file, defaults).",
			MimeType:    "application/json",
		},
		true,
		func(ctx context.Context, sm *SessionManager) (string, error) {
			cfg, err := sm.GetClient().GetConfig(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(cfg)
		},
	)

	// 4. Live Routes
	register(
		Resource{
			URI:         "ngatex://routes",
			Name:        "NGateX Live Routes",
			Description: "All active proxy routes, URL path matchers, upstream targets, and timeout/rate limit policies.",
			MimeType:    "application/json",
		},
		true,
		func(ctx context.Context, sm *SessionManager) (string, error) {
			routes, err := sm.GetClient().ListRoutes(ctx, "")
			if err != nil {
				return "", err
			}
			return toJSON(routes)
		},
	)

	// 5. Upstream Services
	register(
		Resource{
			URI:         "ngatex://services",
			Name:        "NGateX Upstream Services",
			Description: "All upstream backend services, pool members, addresses, and load balancing configurations.",
			MimeType:    "application/json",
		},
		true,
		func(ctx context.Context, sm *SessionManager) (string, error) {
			services, err := sm.GetClient().ListServices(ctx, "")
			if err != nil {
				return "", err
			}
			return toJSON(services)
		},
	)

	// 6. Features Status
	register(
		Resource{
			URI:         "ngatex://features/status",
			Name:        "NGateX Features Status",
			Description: "Active state and configurations of all resilience feature nodes (rate limits, circuit breakers, CORS, retry, transforms).",
			MimeType:    "application/json",
		},
		true,
		func(ctx context.Context, sm *SessionManager) (string, error) {
			features, err := sm.GetClient().ListFeatures(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(features)
		},
	)

	// 7. Metrics Summary
	register(
		Resource{
			URI:         "ngatex://metrics/summary",
			Name:        "NGateX Metrics Summary",
			Description: "Aggregated real-time metrics for requests, active connections, latencies, and uptime.",
			MimeType:    "application/json",
		},
		true,
		func(ctx context.Context, sm *SessionManager) (string, error) {
			summary, err := sm.GetClient().GetMetricsSummary(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(summary)
		},
	)

	// 8. Latest Audit Logs
	register(
		Resource{
			URI:         "ngatex://audit/latest",
			Name:        "NGateX Latest Audit Logs",
			Description: "The 50 most recent audit log events recorded by the gateway.",
			MimeType:    "application/json",
		},
		true,
		func(ctx context.Context, sm *SessionManager) (string, error) {
			logs, err := sm.GetClient().ListAuditLogs(ctx, client.AuditLogFilter{Limit: 50})
			if err != nil {
				return "", err
			}
			return toJSON(logs)
		},
	)

	return registry
}

// MatchResource attempts to match a URI to a registered resource.
func MatchResource(uri string, registry map[string]RegisteredResource) (*RegisteredResource, error) {
	uri = strings.TrimSpace(uri)
	if res, ok := registry[uri]; ok {
		return &res, nil
	}
	return nil, nil
}
