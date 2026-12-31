# NGateX

[![CI](https://github.com/saim-sahabir/ngatex/actions/workflows/ci.yml/badge.svg)](https://github.com/saim-sahabir/ngatex/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/saim-sahabir/ngatex.svg)](https://pkg.go.dev/github.com/saim-sahabir/ngatex)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A lightweight, high-performance, self-hosted API Gateway written in Go — featuring a single-binary deployment, embedded Web Management UI, full-parity CLI, REST Admin API, and a built-in Model Context Protocol (MCP) server for AI-assisted operations.

---

## Features

- **Single binary deployment** — Gateway server, CLI, embedded Web Dashboard, and MCP server packaged in one binary.
- **Zero external dependencies by default** — Embedded SQLite storage + in-memory caching out of the box.
- **Extensible provider architecture** — Swap SQLite for PostgreSQL, MySQL, or SQL Server; swap in-memory cache for Redis; plug in static or dynamic service discovery.
- **Multi-protocol reverse proxy** — HTTP/1.1, HTTP/2, HTTP/3, WebSocket, gRPC, and FastCGI support with load balancing.
- **Resilience & traffic middleware** — Rate limiting, circuit breakers, retries, timeouts, CORS, compression, and request/response transforms.
- **Enterprise & banking-friendly security** — mTLS, JWT, OAuth2, API Keys, 3-tier & custom RBAC, and full mutation audit logging.
- **Hot-reloadable configuration** — YAML/JSON configuration with file watching and 4-tier override resolution.
- **Observability** — Prometheus metrics, OpenTelemetry tracing, structured JSON logging, and real-time analytics.
- **AI-ready operations (MCP)** — Built-in [Model Context Protocol (MCP)](docs/MCP_INTEGRATION_GUIDE.md) server with tools, resources, and prompts over stdio or SSE.

---

## Architecture

```text
Client ─▶ [TLS / mTLS] ─▶ NGateX Gateway
                             ├── Feature Chain (Rate Limit ─▶ Circuit Breaker ─▶ Retry ─▶ Timeout ─▶ CORS ─▶ Compression ─▶ Transform)
                             ├── Auth Chain (JWT ─▶ API Key ─▶ OAuth2 ─▶ mTLS)
                             ├── Route Table (chi-based, hot-reloadable)
                             └── Reverse Proxy ─▶ Upstream Services
                                                     ├── Service Discovery (Static / Consul / K8s)
                                                     └── Load Balancer (Round Robin / Least Conn / Random)

Management Surfaces:
  CLI (ngatex)     ◀─▶ REST Admin API (uiapi) ◀─▶ Storage (SQLite / Postgres / MySQL / MSSQL)
  Web Dashboard    ◀─▶ REST Admin API
  MCP Server (AI)  ◀─▶ REST Admin API
```

---

## Quick Start

### Prerequisites

- Go 1.24+ (built and tested with Go 1.26)

### Build from Source

```bash
git clone https://github.com/saim-sahabir/ngatex.git
cd ngatex

# Build the main gateway + CLI binary
go build -o ngatex ./cmd/ngatex

# (Optional) Build the standalone MCP server binary
go build -o ngatex-mcp ./cmd/ngatex-mcp
```

Or install directly with `go install`:

```bash
go install github.com/saim-sahabir/ngatex/cmd/ngatex@latest
```

### Run the Gateway

```bash
# Start with the sample configuration
./ngatex start -c configs/config.yaml

# Explore available commands
./ngatex --help
```

On first launch, open the Management UI on the configured admin port (default `http://localhost:8081`) or run the setup flow to create your initial administrator account.

---

## Configuration

NGateX resolves configuration using a 4-tier precedence order (highest to lowest):

1. **Environment Variables** — e.g. `NGATEX_SERVER_PORT=9090`
2. **Runtime Overrides** — applied dynamically via the CLI, Admin API, or Web Dashboard
3. **Config File** — `config.yaml` or `config.json` (see [configs/config.yaml](configs/config.yaml))
4. **Built-in Defaults** — sensible zero-config defaults

> **Production Note:** Always configure a strong, unique `auth.jwt.secret` (via environment variable or config file) before exposing the gateway or admin API in production.

---

## Management Surfaces

### CLI Commands

```text
ngatex start           Start the gateway server
ngatex stop            Gracefully stop the server
ngatex version         Print version information
ngatex route           Manage proxy routes
ngatex service         Manage upstream services
ngatex project         Manage projects/namespaces
ngatex cert            Manage TLS certificates
ngatex config          Manage configuration
ngatex user            Manage users
ngatex rbac            Manage RBAC roles and permissions
ngatex apikey          Manage API keys
ngatex ratelimit       Manage rate limits
ngatex circuitbreaker  Manage circuit breakers
ngatex feature         Manage feature toggles
ngatex plugin          Manage plugins
ngatex policy          Manage security policies
ngatex metrics         View Prometheus metrics
ngatex logs            View gateway logs
ngatex status          Show gateway status
ngatex analytics       View traffic analytics
ngatex backup          Manage database backups
ngatex cluster         Manage cluster nodes
ngatex mcp             Start the built-in MCP server (stdio or SSE)
```

### REST Admin API

All management capabilities are exposed over the REST Admin API (default port `8081`):

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/health` | Health check |
| `GET` / `POST` | `/api/v1/routes` | List or create routes |
| `GET` / `PUT` / `DELETE` | `/api/v1/routes/{id}` | Get, update, or delete a route |
| `GET` / `POST` | `/api/v1/services` | List or create upstream services |
| `GET` | `/api/v1/features` | List resilience & traffic features |
| `PUT` | `/api/v1/features/{name}/enable` | Enable a feature |
| `PUT` | `/api/v1/features/{name}/disable` | Disable a feature |
| `GET` / `PUT` | `/api/v1/config` | Read or update configuration |
| `GET` | `/api/v1/status` | System status and uptime |
| `GET` | `/api/v1/audit` | Query audit logs |

### Model Context Protocol (MCP) Server

Connect AI assistants (Claude Desktop, Cursor, or custom MCP clients) directly to NGateX to inspect routes, tune rate limits, run security audits, and manage services:

```bash
# stdio mode (for local AI clients)
./ngatex mcp

# SSE mode (for remote agents)
./ngatex mcp --transport sse --port 8082
```

See the full [MCP Integration Guide](docs/MCP_INTEGRATION_GUIDE.md) for setup instructions and tool references.

---

## Development & Testing

```bash
# Run all unit and package tests
go test -v ./...

# Run static analysis
go vet ./...

# Build both binaries
go build ./cmd/ngatex
go build ./cmd/ngatex-mcp
```

---

## Contributing & Security

- Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.
- To report a security vulnerability privately, please review [SECURITY.md](SECURITY.md).

---

## License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.
