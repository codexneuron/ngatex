# NGateX

A lightweight, high-performance, self-hosted API Gateway written in Go.

## Features

- **Single binary deployment** — CLI + gateway server in one binary
- **Zero external dependencies** by default (SQLite + in-memory cache)
- **Banking-friendly security** — mTLS, JWT/OAuth2/API Keys, 3-tier RBAC, audit logging
- **Hot-reloadable configuration** — YAML/JSON with file watching
- **Full CLI parity with Management UI** — REST API + embedded web dashboard
- **Extensible provider/plugin architecture** — swap SQLite for Postgres/MySQL, memory cache for Redis

## Architecture

```
Client → [TLS] → NGateX Gateway
                    ├── Feature Chain (Rate Limit → Circuit Breaker → CORS → Compression → ...)
                    ├── Auth Chain (JWT → API Key → OAuth2 → mTLS)
                    ├── Route Table (chi-based, hot-reloadable)
                    └── Reverse Proxy → Upstream Services
                                         ├── Service Discovery (Static/Consul/K8s)
                                         └── Load Balancer (Round Robin)

Management:
  CLI (ngatex) ←→ REST API (uiapi) ←→ Storage (SQLite/Postgres/MySQL/MSSQL)
  Web Dashboard ←→ REST API
```

## Quick Start

```bash
# Build
go build -o ngatex ./cmd/ngatex

# Run with default config
./ngatex start -c configs/config.yaml

# Show help
./ngatex --help
```

## Configuration

NGateX uses a 4-tier configuration resolution:

1. **Environment Variables** (highest priority) — `NGATEX_SERVER_PORT=9090`
2. **Runtime Overrides** — set via CLI or API at runtime
3. **Config File** — `config.yaml` or `config.json`
4. **Defaults** — sensible built-in defaults

## REST API

All management operations are available via the REST API:

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/health` | Health check |
| GET | `/api/v1/routes` | List routes |
| POST | `/api/v1/routes` | Create route |
| GET | `/api/v1/routes/{id}` | Get route |
| PUT | `/api/v1/routes/{id}` | Update route |
| DELETE | `/api/v1/routes/{id}` | Delete route |
| GET | `/api/v1/services` | List services |
| POST | `/api/v1/services` | Create service |
| GET | `/api/v1/features` | List features |
| PUT | `/api/v1/features/{name}/enable` | Enable feature |
| PUT | `/api/v1/features/{name}/disable` | Disable feature |
| GET | `/api/v1/config` | Get config |
| GET | `/api/v1/status` | System status |
| GET | `/api/v1/audit` | Audit logs |

## CLI Commands

```
ngatex start          Start the gateway server
ngatex stop           Gracefully stop the server
ngatex version        Print version
ngatex route          Manage routes
ngatex service        Manage upstream services
ngatex cert           Manage TLS certificates
ngatex config         Manage configuration
ngatex user           Manage users
ngatex rbac           Manage RBAC
ngatex apikey         Manage API keys
ngatex ratelimit      Manage rate limits
ngatex circuitbreaker Manage circuit breakers
ngatex feature        Manage feature toggles
ngatex plugin         Manage plugins
ngatex metrics        View Prometheus metrics
ngatex logs           View gateway logs
ngatex status         Show gateway status
ngatex analytics      View traffic analytics
ngatex backup         Manage backups
ngatex cluster        Manage cluster nodes
ngatex policy         Manage security policies
```

## Security

- **JWT** (HS256) with configurable secret and issuer
- **API Keys** via `X-API-Key` header, stored in database
- **OAuth2** token introspection (planned)
- **mTLS** client certificate verification
- **RBAC** — SuperAdmin / Admin / Viewer roles
- **Audit Logging** — all mutations recorded with actor, action, resource, IP

## License

MIT
