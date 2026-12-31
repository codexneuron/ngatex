# NGateX MCP Server

The **NGateX Model Context Protocol (MCP) Server** exposes full API Gateway operations over standardized JSON-RPC 2.0 so MCP-compatible editors, AI assistants, and automation pipelines (Claude Desktop, Cursor, VS Code, Antigravity, or custom agents) can inspect, configure, test, and audit NGateX safely behind JWT authentication and RBAC.

You can run the MCP server either via the standalone **`ngatex-mcp`** executable or directly through the built-in **`ngatex mcp`** subcommand.

---

## Download `ngatex-mcp` Executable

Download the latest standalone `ngatex-mcp` executable directly for your operating system:

<div class="ngx-dl-grid" markdown="1">
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Windows (x64)</div>
<div class="ngx-dl-arch">ngatex-mcp-windows-amd64.exe</div>
[Download .exe](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-windows-amd64.exe){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux (x64)</div>
<div class="ngx-dl-arch">ngatex-mcp-linux-amd64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-linux-amd64){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux (ARM64)</div>
<div class="ngx-dl-arch">ngatex-mcp-linux-arm64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-linux-arm64){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS (Apple Silicon)</div>
<div class="ngx-dl-arch">ngatex-mcp-darwin-arm64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-darwin-arm64){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS (Intel)</div>
<div class="ngx-dl-arch">ngatex-mcp-darwin-amd64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-darwin-amd64){ .md-button .md-button--primary }
</div>
</div>

Verify checksums with [`checksums.txt`](https://github.com/saim-sahabir/ngatex/releases/latest/download/checksums.txt) or install via Go:

```bash
go install github.com/saim-sahabir/ngatex/cmd/ngatex-mcp@latest
```

---

## Starting the MCP Server

Make sure your NGateX gateway is running (default Admin API: `http://127.0.0.1:8081/api/v1`), then launch the MCP server in either `stdio` or `sse` mode.

=== "Standalone Binary (`ngatex-mcp`)"

    ```bash
    # Local stdio mode (default — for Claude Desktop, Cursor, IDEs)
    ngatex-mcp -admin-url http://127.0.0.1:8081/api/v1

    # HTTP / SSE mode (includes embedded MCP Inspector Web UI on port 8082)
    ngatex-mcp -transport sse -port 8082 -admin-url http://127.0.0.1:8081/api/v1

    # Remote Admin API with API key
    ngatex-mcp -admin-url http://10.0.0.5:8081/api/v1 -api-key your-admin-key
    ```

=== "Built-in Command (`ngatex mcp`)"

    ```bash
    # Local stdio mode
    ngatex mcp

    # HTTP / SSE mode with embedded MCP Inspector UI
    ngatex mcp --transport sse --port 8082

    # Target a remote Admin API
    ngatex mcp --admin-url http://10.0.0.5:8081/api/v1 --api-key your-admin-key
    ```

### Command-Line Flags

| Flag | Default | Description |
| :--- | :--- | :--- |
| `-transport` / `--transport` | `stdio` | Transport protocol: `stdio` or `sse` |
| `-port` / `--port` | `8082` | HTTP listening port when using `sse` transport |
| `-admin-url` / `--admin-url` | `http://127.0.0.1:8081/api/v1` | Target NGateX Admin API base URL |
| `-api-key` / `--api-key` | `""` | Pre-configured Admin API key |
| `-token` / `--token` | `""` | Pre-configured JWT bearer token |
| `-require-auth` / `--require-auth` | `true` | Require authenticated session before executing operational tools |

---

## Connecting MCP Clients

=== "Claude Desktop"

    Add to `claude_desktop_config.json` (`%APPDATA%\Claude\claude_desktop_config.json` on Windows or `~/.config/Claude/claude_desktop_config.json` on macOS/Linux):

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

=== "Antigravity / Custom MCP Config"

    Add to `.agents/mcp_config.json`:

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

    Start with `ngatex-mcp -transport sse -port 8082`, then configure your client:

    ```json
    {
      "mcpServers": {
        "ngatex_remote": {
          "url": "http://127.0.0.1:8082/sse"
        }
      }
    }
    ```

---

## Embedded MCP Inspector UI

When running in `sse` mode (`ngatex-mcp -transport sse -port 8082`), open **`http://127.0.0.1:8082`** in your browser to access the built-in **NGateX MCP Inspector**:

- **Tools Explorer** — Browse all registered tools, inspect JSON schemas, fill parameters, and execute live calls.
- **MCP Apps Studio** — Render interactive sandboxed micro-apps (`Traffic Dashboard`, `Route Topology Mesh`, `Security Posture Auditor`).
- **Resources Browser** — Read live `ngatex://` context URI payloads.
- **Prompts** — Preview and render diagnostic prompt templates.
- **JSON-RPC Console** — Send raw JSON-RPC 2.0 requests and inspect response latencies.

---

## Authentication Gatekeeper

By default (`-require-auth=true`), all operational MCP tools require an authenticated session:

1. Check session status with `ngatex_auth_status`.
2. Sign in with `ngatex_login(username, password)` (or initialize a fresh instance with `ngatex_setup`).
3. All subsequent calls carry the signed JWT bearer token and enforce NGateX RBAC permissions.
4. End the session anytime with `ngatex_logout`.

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
