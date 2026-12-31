# MCP Server Reference

NGateX ships with a built-in **[Model Context Protocol (MCP)](https://modelcontextprotocol.io/)** server (also available as the standalone `ngatex-mcp` binary). It exposes gateway administration over standardized JSON-RPC 2.0 so MCP-compatible editors, assistants, and automation workflows can inspect, configure, test, and audit NGateX safely behind JWT authentication and RBAC.

---

## Starting the MCP Server

=== "Built-in Command (`ngatex mcp`)"

    ```bash
    # Local stdio mode (default — for Claude Desktop, Cursor, IDEs)
    ngatex mcp

    # HTTP / SSE mode (includes web MCP Inspector on port 8082)
    ngatex mcp --transport sse --port 8082

    # Point at a remote Admin API with an API key or JWT
    ngatex mcp --admin-url http://10.0.0.5:8081/api/v1 --api-key your-admin-key
    ```

=== "Standalone Binary (`ngatex-mcp`)"

    ```bash
    # stdio mode
    ngatex-mcp -admin-url http://127.0.0.1:8081/api/v1

    # SSE mode
    ngatex-mcp -transport sse -port 8082 -admin-url http://127.0.0.1:8081/api/v1
    ```

### Flags

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--transport` / `-t` | `stdio` | Transport protocol (`stdio` or `sse`) |
| `--port` / `-p` | `8082` | HTTP listening port when using `sse` transport |
| `--admin-url` | From config (`http://127.0.0.1:8081/api/v1`) | Target NGateX Admin API base URL |
| `--api-key` | `""` | Pre-configured Admin API key |
| `--token` | `""` | Pre-configured JWT bearer token |
| `--require-auth` | `true` | Require authenticated session before executing operational tools |

---

## Connecting MCP Clients

=== "Claude Desktop"

    Add to `claude_desktop_config.json` (`%APPDATA%\Claude\claude_desktop_config.json` on Windows or `~/.config/Claude/claude_desktop_config.json` on macOS/Linux):

    ```json
    {
      "mcpServers": {
        "ngatex": {
          "command": "ngatex",
          "args": ["mcp", "-c", "/etc/ngatex/config.yaml"]
        }
      }
    }
    ```

=== "Cursor IDE"

    Add to `.cursor/mcp.json`:

    ```json
    {
      "mcpServers": {
        "ngatex": {
          "command": "ngatex-mcp",
          "args": ["-admin-url", "http://127.0.0.1:8081/api/v1"]
        }
      }
    }
    ```

=== "Remote SSE Client"

    Start with `ngatex mcp --transport sse --port 8082`, then configure your client:

    ```json
    {
      "mcpServers": {
        "ngatex_remote": {
          "url": "http://127.0.0.1:8082/sse"
        }
      }
    }
    ```

    In SSE mode, you can also open **`http://127.0.0.1:8082`** in your browser to use the built-in **MCP Inspector** for browsing tool schemas, testing JSON-RPC payloads, and previewing sandboxed MCP App widgets.

---

## Registered MCP Tools

| Category | Tools |
| :--- | :--- |
| **Auth & Session** | `ngatex_auth_status`, `ngatex_login`, `ngatex_logout`, `ngatex_setup` |
| **System & Observability** | `ngatex_get_status`, `ngatex_get_metrics`, `ngatex_get_analytics`, `ngatex_system_restart` |
| **Configuration** | `ngatex_get_config`, `ngatex_update_config`, `ngatex_reload_config`, `ngatex_validate_port` |
| **Proxy Routes** | `ngatex_list_routes`, `ngatex_get_route`, `ngatex_create_route`, `ngatex_update_route`, `ngatex_delete_route`, `ngatex_test_route_request` |
| **Upstream Services** | `ngatex_list_services`, `ngatex_get_service`, `ngatex_create_service`, `ngatex_update_service`, `ngatex_delete_service` |
| **Users & RBAC** | `ngatex_list_users`, `ngatex_create_user`, `ngatex_delete_user`, `ngatex_list_roles`, `ngatex_save_role` |
| **API Keys** | `ngatex_list_apikeys`, `ngatex_create_apikey`, `ngatex_revoke_apikey` |
| **Resilience & Features** | `ngatex_list_features`, `ngatex_enable_feature`, `ngatex_disable_feature`, `ngatex_get_ratelimits`, `ngatex_update_ratelimits`, `ngatex_get_circuitbreakers`, `ngatex_update_circuitbreakers` |
| **Security & TLS** | `ngatex_get_policies`, `ngatex_update_policies`, `ngatex_get_certificates`, `ngatex_update_certificates` |
| **Audit & Backups** | `ngatex_get_audit_logs`, `ngatex_list_backups`, `ngatex_create_backup`, `ngatex_restore_backup`, `ngatex_delete_backup` |
| **Sandboxed MCP Apps** | `ngatex_app_traffic_dashboard`, `ngatex_app_route_visualizer`, `ngatex_app_security_auditor` |

---

## Live Context Resources

MCP clients can read live gateway state via URI resources:

- `ngatex://system/status` — Gateway version, drivers, and active endpoints
- `ngatex://config/active` — Effective resolved configuration
- `ngatex://routes` — Active proxy route table
- `ngatex://services` — Registered upstream service pools
- `ngatex://features/status` — Status of all resilience feature nodes
- `ngatex://metrics/summary` — Aggregate metrics and latency percentiles
- `ngatex://audit/latest` — Recent administrative audit entries

---

## Pre-Built Prompts

- `troubleshoot_routing` — Guided diagnostic workflow for 404/502/504 routing issues
- `onboard_service` — Step-by-step service registration, route creation, and rate-limit onboarding
- `security_audit` — Automated review of TLS, JWT, CORS, API keys, and RBAC posture
- `resilience_tuning` — Traffic-driven circuit breaker and rate-limit threshold recommendations
