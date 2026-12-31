package mcp_server

import (
	"fmt"
	"strings"
)

// GetPromptRegistry returns all pre-built MCP prompt workflows for LLMs.
func GetPromptRegistry() map[string]Prompt {
	return map[string]Prompt{
		"troubleshoot_routing": {
			Name:        "troubleshoot_routing",
			Description: "Step-by-step troubleshooting assistant to diagnose why a request path is failing (404, 502, 504) or being misrouted.",
			Arguments: []PromptArgument{
				{
					Name:        "path",
					Description: "The request path that is failing (e.g. '/api/v1/orders').",
					Required:    true,
				},
				{
					Name:        "status_code",
					Description: "The HTTP status code observed (e.g. '502', '404', '403').",
					Required:    false,
				},
			},
		},
		"onboard_service": {
			Name:        "onboard_service",
			Description: "Interactive guide to onboard a new backend microservice, register load-balanced upstream endpoints, configure paths, and establish rate limits.",
			Arguments: []PromptArgument{
				{
					Name:        "service_name",
					Description: "Name of the new microservice (e.g. 'inventory-service').",
					Required:    true,
				},
				{
					Name:        "upstream_address",
					Description: "Target host and port of the upstream (e.g. '10.0.1.25:8080').",
					Required:    true,
				},
				{
					Name:        "route_path",
					Description: "Exposed gateway route path (e.g. '/api/v1/inventory/*').",
					Required:    true,
				},
			},
		},
		"security_audit": {
			Name:        "security_audit",
			Description: "Comprehensive security review of current gateway configurations: inspects JWT/API key auth, CORS rules, TLS status, and RBAC roles for potential vulnerabilities.",
			Arguments:   []PromptArgument{},
		},
		"authenticate_and_manage": {
			Name:        "authenticate_and_manage",
			Description: "Guide to authenticate with NGateX Gateway using user credentials and begin full administration.",
			Arguments: []PromptArgument{
				{
					Name:        "username",
					Description: "The admin or operator username.",
					Required:    true,
				},
			},
		},
		"resilience_tuning": {
			Name:        "resilience_tuning",
			Description: "Analyzes current traffic metrics and recommends optimal circuit breaker trip thresholds and rate limit burst capacities.",
			Arguments: []PromptArgument{
				{
					Name:        "target_rps",
					Description: "Expected average requests per second.",
					Required:    false,
				},
			},
		},
	}
}

// RenderPrompt generates the structured messages for a prompt execution.
func RenderPrompt(name string, args map[string]string) (*GetPromptResult, error) {
	prompts := GetPromptRegistry()
	p, ok := prompts[name]
	if !ok {
		return nil, fmt.Errorf("prompt %q not found", name)
	}

	var userMessage string

	switch name {
	case "troubleshoot_routing":
		path := args["path"]
		status := args["status_code"]
		if status == "" {
			status = "an error code"
		}
		userMessage = fmt.Sprintf(`I am experiencing routing issues on NGateX Gateway.
Failing request path: %s
Observed status: %s

Please use the available NGateX MCP tools to:
1. Check the gateway status using 'ngatex_get_status'.
2. List active routes with 'ngatex_list_routes' and inspect if path pattern matching aligns with '%s'.
3. Inspect upstream backend services with 'ngatex_list_services' to verify host connectivity and port settings.
4. Check recent audit logs with 'ngatex_get_audit_logs' and feature statuses with 'ngatex_list_features' (e.g. circuit breakers or rate limits).
5. Send a live probe using 'ngatex_test_route_request' to test path '%s'.
6. Provide a concrete explanation of the root cause and the exact tool commands to fix it.`, path, status, path, path)

	case "onboard_service":
		svcName := args["service_name"]
		upstream := args["upstream_address"]
		routePath := args["route_path"]
		userMessage = fmt.Sprintf(`Please guide me through onboarding a new service to NGateX:
- Service Name: %s
- Upstream Target: %s
- Route Path: %s

Please execute the following steps using the NGateX MCP tools:
1. Verify no conflicting route or service exists using 'ngatex_list_routes' and 'ngatex_list_services'.
2. Register the upstream service with 'ngatex_create_service'.
3. Create the route with 'ngatex_create_route' pointing to the new service, enabling prefix stripping if needed.
4. Test the newly created route using 'ngatex_test_route_request'.
5. Report the final configured state.`, svcName, upstream, routePath)

	case "security_audit":
		userMessage = `Please perform a security audit of the NGateX gateway:
1. Retrieve active configuration using 'ngatex_get_config' and policies with 'ngatex_get_policies'.
2. Check TLS certificate settings using 'ngatex_get_certificates'.
3. Inspect RBAC roles and permissions with 'ngatex_list_roles'.
4. Check API key policies and user accounts with 'ngatex_list_users' and 'ngatex_list_apikeys'.
5. Highlight any weak defaults (e.g. open CORS, disabled JWT, default secrets) and provide specific recommendations or tool calls to harden the gateway.`

	case "authenticate_and_manage":
		uname := args["username"]
		if uname == "" {
			uname = "admin"
		}
		userMessage = fmt.Sprintf(`Please authenticate with the NGateX Gateway for user '%s':
1. Ask the user for their password if not provided.
2. Execute 'ngatex_login(username: "%s", password: "<password>")' to establish an authenticated session.
3. Once logged in, run 'ngatex_auth_status' and 'ngatex_get_status' to verify connectivity and display cluster health.`, uname, uname)

	case "resilience_tuning":
		targetRPS := args["target_rps"]
		if targetRPS == "" {
			targetRPS = "100"
		}
		userMessage = fmt.Sprintf(`Please analyze NGateX gateway resilience settings for a target throughput of %s RPS:
1. Inspect current rate limits using 'ngatex_get_ratelimits'.
2. Inspect current circuit breaker thresholds using 'ngatex_get_circuitbreakers'.
3. Retrieve current metrics using 'ngatex_get_metrics'.
4. Recommend adjusted rate limit burst and circuit breaker recovery timeout settings, and apply them if appropriate.`, targetRPS)

	default:
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Executing prompt workflow: %s\n", p.Name))
		for k, v := range args {
			sb.WriteString(fmt.Sprintf("- %s: %s\n", k, v))
		}
		userMessage = sb.String()
	}

	return &GetPromptResult{
		Description: p.Description,
		Messages: []PromptMessage{
			{
				Role: "user",
				Content: PromptContent{
					Type: "text",
					Text: userMessage,
				},
			},
		},
	}, nil
}
