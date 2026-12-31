# CLI Reference

Every gateway capability is accessible from the `ngatex` command-line binary.

## Global Flags

| Flag | Short | Default | Description |
| :--- | :---: | :--- | :--- |
| `--config` | `-c` | `config.yaml` | Path to YAML or JSON configuration file |
| `--verbose` | `-v` | `false` | Enable verbose/debug logging output |

---

## Command Summary

| Command | Description |
| :--- | :--- |
| `ngatex start` | Start the NGateX gateway and Management UI/API server |
| `ngatex stop` | Gracefully stop a running NGateX server |
| `ngatex restart` | Restart the running NGateX server |
| `ngatex version` | Print the NGateX build version |
| `ngatex status` | Display gateway health, uptime, and active drivers |
| `ngatex route` | Manage proxy route rules (`list`, `add`, `update`, `delete`) |
| `ngatex service` | Manage upstream service pools (`list`, `add`, `update`, `delete`) |
| `ngatex project` | Manage workspaces / projects (`list`, `add`, `update`, `delete`) |
| `ngatex feature` | Manage feature nodes (`list`, `enable`, `disable`) |
| `ngatex ratelimit` | Inspect and configure rate-limiting policies |
| `ngatex circuitbreaker` | Inspect and configure circuit breakers |
| `ngatex policy` | Manage authentication and security policies |
| `ngatex cert` | Manage TLS certificates (`list`, `add`, `renew`, `delete`) |
| `ngatex user` | Manage users (`list`, `add`, `update`, `delete`) |
| `ngatex rbac` | Manage RBAC roles and permissions |
| `ngatex apikey` | Manage API keys (`list`, `create`, `revoke`) |
| `ngatex config` | View, validate, and hot-reload gateway configuration |
| `ngatex metrics` | View Prometheus metrics summary |
| `ngatex analytics` | View real-time traffic analytics |
| `ngatex logs` | View gateway and audit logs |
| `ngatex backup` | Create, list, and restore SQLite database backups |
| `ngatex cluster` | Inspect cluster nodes |
| `ngatex plugin` | Manage gateway plugins |
| `ngatex mcp` | Start the built-in Model Context Protocol (MCP) server |

---

## Common Operational Examples

### Server Lifecycle

```bash
ngatex start -c /etc/ngatex/config.yaml
ngatex start -c config.yaml --verbose
ngatex status
ngatex restart -c /etc/ngatex/config.yaml
ngatex stop
```

### Routes

```bash
# List routes in a workspace
ngatex route list --project default

# Create a route with prefix stripping and custom timeout
ngatex route add \
  --id orders-api \
  --path "/api/v2/orders/*" \
  --methods "GET,POST,PATCH" \
  --upstream "orders-mesh" \
  --strip-prefix \
  --timeout-ms 4000

# Update route timeout and redirect rewriting
ngatex route update orders-api --timeout-ms 6000 --manage-redirects

# Delete a route
ngatex route delete orders-api
```

### Upstream Services

```bash
# Add a load-balanced upstream service pool
ngatex service add \
  --id payments-cluster \
  --name "Payments Core Cluster" \
  --load-balancer round_robin \
  --endpoints '[{"address":"10.0.10.11","port":8080,"weight":1},{"address":"10.0.10.12","port":8080,"weight":1}]'

# List services
ngatex service list

# Switch load balancing strategy
ngatex service update payments-cluster --load-balancer least_connections

# Delete a service
ngatex service delete payments-cluster
```

### Users, RBAC & API Keys

```bash
# Add an admin user
ngatex user add --username operator1 --password "StrongPassword!2026" --role Admin

# Update user role
ngatex user update <user-id> --role Viewer

# Issue and revoke an API key
ngatex apikey create --name "ci-runner" --key "ngx_live_secret_token"
ngatex apikey list
ngatex apikey revoke <key-id>
```

### Features, Config & Backups

```bash
# Toggle resilience middleware live
ngatex feature list
ngatex feature enable rate_limit
ngatex feature enable circuit_breaker

# Hot reload configuration from disk
ngatex config reload

# Create and restore backups
ngatex backup create
ngatex backup list
ngatex backup restore ngatex_backup_20260820_020035.db
```

### Built-in MCP Server

```bash
# Local stdio mode (for Claude Desktop, Cursor, IDEs)
ngatex mcp

# Remote HTTP / SSE mode with Inspector UI
ngatex mcp --transport sse --port 8082 --admin-url http://127.0.0.1:8081/api/v1
```
