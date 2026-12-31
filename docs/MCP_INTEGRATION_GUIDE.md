# NGateX Model Context Protocol (MCP) Server — Integration Guide

The **NGateX MCP Server** exposes the full power of the NGateX API Gateway directly to LLMs and AI Agents through the open [Model Context Protocol (MCP)](https://modelcontextprotocol.io/).

With this MCP integration, AI models can inspect, configure, monitor, secure, test, and operate your API Gateway **A to Z** in natural language.

---

## Capabilities Overview

### 1. 40+ MCP Tools (A-Z Gateway Control)

| Category | Available Tools | Capabilities |
| :--- | :--- | :--- |
| **System & Health** | `ngatex_get_status`<br>`ngatex_get_metrics`<br>`ngatex_get_analytics`<br>`ngatex_system_restart` | Check gateway uptime, version, database/cache drivers, active endpoints, real-time latency (P95/P99), Prometheus metrics, and trigger reloads. |
| **Configuration** | `ngatex_get_config`<br>`ngatex_update_config`<br>`ngatex_reload_config`<br>`ngatex_validate_port` | Inspect active effective configurations across 4 tiers, apply live overrides, reload disk configs, test port availability. |
| **Routes** | `ngatex_list_routes`<br>`ngatex_get_route`<br>`ngatex_create_route`<br>`ngatex_update_route`<br>`ngatex_delete_route` | Full CRUD on proxy routes with path prefix matching, method filters, upstreams, prefix stripping, timeouts, and rate limits. |
| **Upstream Services** | `ngatex_list_services`<br>`ngatex_get_service`<br>`ngatex_create_service`<br>`ngatex_update_service`<br>`ngatex_delete_service` | Manage backend service pools, endpoint addresses/ports, and load balancing algorithms (`round_robin`, `least_conn`, `random`). |
| **Users & RBAC** | `ngatex_list_users`<br>`ngatex_create_user`<br>`ngatex_delete_user`<br>`ngatex_list_roles`<br>`ngatex_save_role`<br>`ngatex_delete_role` | Manage admin and operator user accounts, passwords, 3-tier and custom RBAC roles with granular permissions (`read`, `write`, `delete`, `admin`). |
| **API Keys** | `ngatex_list_apikeys`<br>`ngatex_create_apikey`<br>`ngatex_revoke_apikey` | Issue time-bound API keys with specific roles and revoke them instantly. |
| **Features & Resilience** | `ngatex_list_features`<br>`ngatex_enable_feature`<br>`ngatex_disable_feature`<br>`ngatex_get_ratelimits`<br>`ngatex_update_ratelimits`<br>`ngatex_get_circuitbreakers`<br>`ngatex_update_circuitbreakers` | Live toggling and tuning of feature nodes: Rate Limiting, Circuit Breakers, CORS, Retries, Timeouts, Compression, Transforms. |
| **Security Policies & TLS** | `ngatex_get_policies`<br>`ngatex_update_policies`<br>`ngatex_get_certificates`<br>`ngatex_update_certificates` | Global security headers, JWT validation rules, OAuth2, mTLS, and AutoCert / Let's Encrypt automated TLS certificates. |
| **Audit & Route Testing** | `ngatex_get_audit_logs`<br>`ngatex_test_route_request` | Inspect audit trail with filters, and send live HTTP test probes through the gateway to verify routing and response headers. |
| **Backup & Restore** | `ngatex_list_backups`<br>`ngatex_create_backup`<br>`ngatex_restore_backup`<br>`ngatex_delete_backup` | Point-in-time snapshot database backups and instant one-click restores. |

---

### 2. Live MCP Context Resources

The MCP server provides real-time URI resources that AI models can read for instant context:

- `ngatex://system/status` — Live status, version, memory, endpoints.
- `ngatex://config/active` — Active multi-tier configuration.
- `ngatex://routes` — Complete live route table.
- `ngatex://services` — Upstream service topology.
- `ngatex://features/status` — Status of all resilience feature nodes.
- `ngatex://metrics/summary` — Aggregate metrics and latency stats.
- `ngatex://audit/latest` — Recent audit log stream.

---

### 3. Pre-Built MCP Prompts (AI Workflows)

- `troubleshoot_routing` — Interactive diagnostic workflow to identify why a request path returns 404/502/504 errors and generate fixes.
- `onboard_service` — Step-by-step guidance for registering an upstream microservice, creating load-balanced routes, and adding rate limiting.
- `security_audit` — Automated audit of active security policies, certificates, CORS, and RBAC permissions against security best practices.
- `resilience_tuning` — Evaluates traffic metrics and calculates recommended circuit breaker and rate limit thresholds.

---

## Setup & Configuration

### Option A: Using `ngatex mcp` (Built-in Command)

The gateway binary has the MCP server built-in:

```bash
# Start in stdio mode (default, for local AI tools)
ngatex mcp

# Start in SSE streaming mode (for remote agents)
ngatex mcp --transport sse --port 8082

# Target a remote or custom Admin API
ngatex mcp --admin-url http://10.0.0.5:8081 --api-key my-admin-key
```

### Option B: Standalone Binary (`ngatex-mcp`)

```bash
# Build the standalone binary
go build -o ngatex-mcp.exe ./cmd/ngatex-mcp

# Run over stdio
./ngatex-mcp.exe -admin-url http://127.0.0.1:8081/api/v1
```

---

## Connecting AI Clients

### 1. Claude Desktop

Add the following to your `claude_desktop_config.json`:

**Windows (`%APPDATA%\Claude\claude_desktop_config.json`):**
```json
{
  "mcpServers": {
    "ngatex": {
      "command": "C:\\path\\to\\ngatex.exe",
      "args": ["mcp", "-c", "C:\\path\\to\\config.yaml"]
    }
  }
}
```

**macOS / Linux (`~/.config/Claude/claude_desktop_config.json`):**
```json
{
  "mcpServers": {
    "ngatex": {
      "command": "/usr/local/bin/ngatex",
      "args": ["mcp", "-c", "/etc/ngatex/config.yaml"]
    }
  }
}
```

---

### 2. Cursor IDE

In Cursor Settings -> **MCP**:
- **Name:** `ngatex`
- **Type:** `command`
- **Command:** `ngatex mcp`

---

### 3. Google Antigravity IDE / Custom Agent Config

In `.agents/mcp_config.json`:
```json
{
  "mcpServers": {
    "ngatex": {
      "command": "ngatex",
      "args": ["mcp"],
      "env": {
        "NGATEX_ADMIN_URL": "http://127.0.0.1:8081/api/v1"
      }
    }
  }
}
```

---

### 4. Remote Agent / SSE Mode

Start the MCP server with SSE transport:
```bash
ngatex mcp --transport sse --port 8082
```

Configure your remote agent with:
- **SSE URL:** `http://<host>:8082/sse`
- **Message POST URL:** `http://<host>:8082/message`
