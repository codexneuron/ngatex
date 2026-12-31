# REST Admin API Reference

The NGateX Admin API (`internal/uiapi`) runs on `server.admin_port` (default `8081`) and powers the Web Console, CLI, and MCP Server. All API responses are JSON.

---

## Authentication

Obtain a signed JWT bearer token via `/api/v1/auth/login` and attach it as `Authorization: Bearer <token>` on write and administrative requests:

```bash
TOKEN=$(curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"YourStrongPassword!"}' | jq -r .token)

# Verify active session
curl http://localhost:8081/api/v1/auth/me \
  -H "Authorization: Bearer $TOKEN"
```

---

## Public & System Endpoints

| Method | Endpoint | Auth | Description |
| :--- | :--- | :---: | :--- |
| `GET` | `/api/health` | None | Health check probe |
| `GET` | `/api/metrics` | None | Prometheus scrape metrics |
| `GET` | `/api/metrics/summary` | None | JSON aggregate metrics summary |
| `GET` | `/api/traces` | None | OpenTelemetry trace spans |
| `GET` | `/api/v1/setup/status` | None | Check whether initial SuperAdmin setup is required |
| `POST` | `/api/v1/setup` | None | Create initial SuperAdmin account (fresh DB only) |
| `POST` | `/api/v1/auth/login` | None | Authenticate and issue JWT bearer token |
| `GET` | `/api/v1/auth/me` | Optional | Return current authenticated user identity |
| `GET` | `/api/v1/status` | Read | Gateway status, version, and storage/cache drivers |
| `POST` | `/api/v1/system/restart` | Write | Reload gateway components |

---

## Routes, Services & Workspaces

| Method | Endpoint | Permission | Description |
| :--- | :--- | :---: | :--- |
| `GET` | `/api/v1/routes` | Read | List routes (supports `?project_id=<id>`) |
| `POST` | `/api/v1/routes` | Write | Create a proxy route |
| `GET` | `/api/v1/routes/{id}` | Read | Get route by ID |
| `PUT` | `/api/v1/routes/{id}` | Write | Update an existing route |
| `DELETE` | `/api/v1/routes/{id}` | Delete | Delete a route |
| `GET` | `/api/v1/services` | Read | List upstream services (supports `?project_id=<id>`) |
| `POST` | `/api/v1/services` | Write | Create an upstream service pool |
| `GET` | `/api/v1/services/{id}` | Read | Get service by ID |
| `PUT` | `/api/v1/services/{id}` | Write | Update an upstream service |
| `DELETE` | `/api/v1/services/{id}` | Delete | Delete an upstream service |
| `GET` | `/api/v1/projects` | Read | List workspaces / projects |
| `POST` | `/api/v1/projects` | Write | Create a workspace |
| `GET` | `/api/v1/projects/{id}` | Read | Get workspace by ID |
| `PUT` | `/api/v1/projects/{id}` | Write | Update a workspace |
| `DELETE` | `/api/v1/projects/{id}` | Delete | Delete a workspace |

---

## Features, Policies & Configuration

| Method | Endpoint | Permission | Description |
| :--- | :--- | :---: | :--- |
| `GET` | `/api/v1/features` | Read | List all feature nodes and parameters |
| `PUT` | `/api/v1/features/{name}/enable` | Write | Enable a feature node live |
| `PUT` | `/api/v1/features/{name}/disable` | Write | Disable a feature node live |
| `PUT` | `/api/v1/features/{name}/config` | Write | Update feature-specific configuration |
| `GET` / `PUT` | `/api/v1/ratelimits` | Read / Write | Get or update global rate limiter settings |
| `GET` / `PUT` | `/api/v1/circuitbreakers` | Read / Write | Get or update circuit breaker settings |
| `GET` / `PUT` | `/api/v1/policies` | Read / Write | Get or update JWT, OAuth2, API Key, and mTLS policies |
| `GET` / `PUT` | `/api/v1/certificates` | Read / Write | Get or update TLS and AutoCert configuration |
| `GET` / `PUT` | `/api/v1/config` | Read / Write | Read or replace effective gateway configuration |
| `POST` | `/api/v1/config/reload` | Write | Hot-reload configuration from disk |
| `GET` / `POST` | `/api/v1/config/validate-port` | Read | Check TCP port availability before rebinding |

---

## Users, RBAC, API Keys, Observability & Backups

| Method | Endpoint | Permission | Description |
| :--- | :--- | :---: | :--- |
| `GET` / `POST` | `/api/v1/users` | Admin | List or create user accounts |
| `GET` / `PUT` / `DELETE` | `/api/v1/users/{id}` | Admin | Read, update, or delete a user |
| `GET` | `/api/v1/roles` | Read | List built-in and custom RBAC roles |
| `POST` / `PUT` | `/api/v1/roles` / `/api/v1/roles/{name}` | Admin | Create or update a custom role |
| `DELETE` | `/api/v1/roles/{name}` | Admin | Delete a custom role |
| `GET` / `POST` | `/api/v1/apikeys` | Read / Write | List or create API keys |
| `DELETE` | `/api/v1/apikeys/{id}` | Delete | Revoke an API key |
| `GET` | `/api/v1/analytics` | Read | Traffic analytics and status code breakdown |
| `GET` | `/api/v1/audit` | Read | Query administrative audit logs |
| `GET` | `/api/v1/cluster` | Read | Inspect cluster node information |
| `GET` | `/api/v1/plugins` | Read | List registered gateway plugins |
| `GET` | `/api/v1/backup` | Read | List database backup snapshots |
| `POST` | `/api/v1/backup/create` | Write | Create a new database backup snapshot |
| `POST` | `/api/v1/backup/restore/{filename}` | Write | Restore database from a backup snapshot |
| `DELETE` | `/api/v1/backup/{filename}` | Delete | Delete a backup snapshot |
