<div align="center">

<img src="docs/assets/logo.png" alt="NGateX Logo" width="180" />

<h1>NGateX</h1>

[![CI](https://github.com/saim-sahabir/ngatex/actions/workflows/ci.yml/badge.svg)](https://github.com/saim-sahabir/ngatex/actions/workflows/ci.yml)
[![Docs](https://img.shields.io/badge/docs-GitHub%20Pages-0284c7.svg)](https://saim-sahabir.github.io/ngatex/)
[![Release](https://img.shields.io/github/v/release/saim-sahabir/ngatex?color=0ea5e9&label=release)](https://github.com/saim-sahabir/ngatex/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/saim-sahabir/ngatex?color=00add8)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/saim-sahabir/ngatex.svg)](https://pkg.go.dev/github.com/saim-sahabir/ngatex)
[![License: MIT](https://img.shields.io/badge/License-MIT-10b981.svg)](LICENSE)
[![MCP](https://img.shields.io/badge/Protocol-MCP-14b8a6.svg)](docs/MCP_INTEGRATION_GUIDE.md)

<p>
  <strong>A lightweight, high-performance, self-hosted API Gateway written in Go.</strong><br />
  Ships as a single binary with zero external dependencies by default, an embedded Management Console, full-parity CLI, REST Admin API, and a built-in Model Context Protocol (MCP) server.
</p>

<p>
  <a href="https://saim-sahabir.github.io/ngatex/"><strong>Full Documentation</strong></a> &middot;
  <a href="#web-management-console">Screenshots</a> &middot;
  <a href="#features">Features</a> &middot;
  <a href="#quick-start">Quick Start</a> &middot;
  <a href="#architecture">Architecture</a> &middot;
  <a href="#mcp-server">MCP Server</a> &middot;
  <a href="#cli--rest-admin-api">CLI &amp; API</a> &middot;
  <a href="#contributing--security">Contributing</a>
</p>

</div>

---

<div align="center">
  <img src="docs/screenshots/dashboard.png" alt="NGateX System Dashboard" width="100%" />
  <br />
  <sub><strong>NGateX Management Console</strong> &mdash; Real-time system overview, active gateway routes, upstream pools, and quick actions embedded directly inside the Go binary.</sub>
</div>

---

## Features

| Category | Capabilities |
| :--- | :--- |
| **Zero-Friction Deployment** | Single self-contained binary (`CGO_ENABLED=0`), embedded SQLite storage, embedded Web UI (zero CDN dependencies), and in-memory cache out of the box. |
| **Multi-Protocol Proxy** | HTTP/1.1, HTTP/2, HTTP/3, WebSocket, gRPC, and FastCGI reverse proxy with path prefix matching, prefix stripping, API versioning, and redirect rewriting. |
| **Traffic & Resilience** | Hot-toggleable middleware pipeline: **Rate Limiting**, **Circuit Breakers**, **Retries**, **Timeouts**, **CORS**, **Compression**, and **Request/Response Transforms**. |
| **Enterprise Security** | **JWT** validation, **API Keys**, **OAuth2** introspection, **mTLS** client certificates, automatic **Let's Encrypt** TLS, 3-tier & custom **RBAC**, and full mutation **Audit Logging**. |
| **Full-Surface Parity** | Manage everything consistently via **YAML/JSON Config** (hot-reloaded), **Web Dashboard**, **`ngatex` CLI**, **REST Admin API**, or **MCP Server**. |
| **Observability** | Built-in **Prometheus** metrics, **OpenTelemetry** distributed tracing, structured JSON logging, traffic analytics, and live gateway health diagnostics. |
| **Pluggable Providers** | Swap defaults behind clean Go interfaces: **SQLite** to PostgreSQL / MySQL / SQL Server; **In-Memory** to Redis; **Static** to Consul / Kubernetes discovery. |
| **MCP Automation** | Built-in **Model Context Protocol (MCP)** server exposing 38+ tools, live URI resources, and diagnostic prompts over `stdio` or `SSE`. |

---

## Web Management Console

The Management UI is compiled directly into the `ngatex` binary with offline assets, light/dark themes, command palette (`Ctrl+K`), multi-workspace switching, and live configuration sync.

<table>
  <tr>
    <td width="50%" align="center">
      <a href="docs/screenshots/routes.png">
        <img src="docs/screenshots/routes.png" alt="Route Rules Management" width="100%" />
      </a>
      <br />
      <strong>Route Rules</strong><br />
      <sub>Path matching, HTTP method filtering, versioning, prefix stripping, and per-route rate limits.</sub>
    </td>
    <td width="50%" align="center">
      <a href="docs/screenshots/upstreams.png">
        <img src="docs/screenshots/upstreams.png" alt="Upstream Service Pools" width="100%" />
      </a>
      <br />
      <strong>Upstream Services</strong><br />
      <sub>Weighted backend endpoint pools with Round Robin, Least Connections, and Random load balancing.</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <a href="docs/screenshots/features.png">
        <img src="docs/screenshots/features.png" alt="Resilience Feature Nodes" width="100%" />
      </a>
      <br />
      <strong>Feature Nodes</strong><br />
      <sub>Live toggles and tuning for Rate Limit, Circuit Breaker, Timeout, CORS, Compression, and Transform.</sub>
    </td>
    <td width="50%" align="center">
      <a href="docs/screenshots/security.png">
        <img src="docs/screenshots/security.png" alt="Security & Authentication Policies" width="100%" />
      </a>
      <br />
      <strong>Security &amp; Auth Policies</strong><br />
      <sub>Centralized JWT, API Key, OAuth2 Introspection, and mTLS configuration with RBAC enforcement.</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <a href="docs/screenshots/dashboard-light.png">
        <img src="docs/screenshots/dashboard-light.png" alt="System Dashboard (Light Mode)" width="100%" />
      </a>
      <br />
      <strong>Dashboard &mdash; Light Mode</strong><br />
      <sub>Clean daytime palette with instant dark/light theme switching and zero external CDN assets.</sub>
    </td>
    <td width="50%" align="center">
      <a href="docs/screenshots/routes-light.png">
        <img src="docs/screenshots/routes-light.png" alt="Route Rules (Light Mode)" width="100%" />
      </a>
      <br />
      <strong>Route Rules &mdash; Light Mode</strong><br />
      <sub>High-contrast method badges, search filters, and live route management in light theme.</sub>
    </td>
  </tr>
</table>

---

## Quick Start

### Option 1 — Direct Executable Downloads

Download the latest standalone executable for your platform (no archive extraction required), or browse full `.tar.gz`/`.zip` bundles and `checksums.txt` on [**GitHub Releases**](https://github.com/saim-sahabir/ngatex/releases/latest):

| Platform | NGateX Gateway & CLI (`ngatex`) | Standalone MCP Server (`ngatex-mcp`) |
| :--- | :--- | :--- |
| **Windows (x64)** | [Download `ngatex-windows-amd64.exe`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-windows-amd64.exe) | [Download `ngatex-mcp-windows-amd64.exe`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-windows-amd64.exe) |
| **Linux (x64)** | [Download `ngatex-linux-amd64`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-linux-amd64) | [Download `ngatex-mcp-linux-amd64`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-linux-amd64) |
| **Linux (ARM64)** | [Download `ngatex-linux-arm64`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-linux-arm64) | [Download `ngatex-mcp-linux-arm64`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-linux-arm64) |
| **macOS (Apple Silicon)** | [Download `ngatex-darwin-arm64`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-darwin-arm64) | [Download `ngatex-mcp-darwin-arm64`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-darwin-arm64) |
| **macOS (Intel)** | [Download `ngatex-darwin-amd64`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-darwin-amd64) | [Download `ngatex-mcp-darwin-amd64`](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-darwin-amd64) |

```bash
./ngatex start -c configs/config.yaml
```

### Option 2 — Install with `go install`

```bash
go install github.com/saim-sahabir/ngatex/cmd/ngatex@latest
```

### Option 3 — Build from Source

Requires **Go 1.24+** (developed and tested on Go 1.26).

```bash
git clone https://github.com/saim-sahabir/ngatex.git
cd ngatex

# Build the gateway + CLI + embedded UI binary
go build -o ngatex ./cmd/ngatex

# (Optional) Build the standalone MCP server binary
go build -o ngatex-mcp ./cmd/ngatex-mcp

# Start the gateway
./ngatex start -c configs/config.yaml
```

Once started:
- **Gateway Proxy:** `http://localhost:8080`
- **Management Console & Admin API:** `http://localhost:8081`

On first launch, visit `http://localhost:8081` to complete the guided initial administrator setup.

---

## Architecture

```mermaid
flowchart LR
    Client["Client / App"] --> TLS["TLS / mTLS Termination"]
    TLS --> Features["Feature Pipeline<br/>Rate Limit · Circuit Breaker · Retry · Timeout · CORS · Compression"]
    Features --> Auth["Auth Chain<br/>JWT · API Key · OAuth2 · mTLS"]
    Auth --> Router["Hot-Reloadable Route Table"]
    Router --> Proxy["Multi-Protocol Reverse Proxy<br/>HTTP/1.1 · HTTP/2 · HTTP/3 · WS · gRPC · FastCGI"]
    Proxy --> Upstreams["Upstream Service Pools<br/>Load Balancer & Service Discovery"]

    UI["Embedded Web UI"] <--> AdminAPI["REST Admin API (uiapi)"]
    CLI["ngatex CLI"] <--> AdminAPI
    MCP["MCP Server"] <--> AdminAPI
    AdminAPI <--> Store["Storage Provider<br/>SQLite · Postgres · MySQL · MSSQL"]
    AdminAPI <--> Cache["Cache Provider<br/>In-Memory · Redis"]
```

### Provider Matrix

| Layer | Default (Zero External Deps) | Optional Enterprise Providers |
| :--- | :--- | :--- |
| **Storage** | Embedded SQLite (`modernc.org/sqlite`, pure Go) | PostgreSQL, MySQL, Microsoft SQL Server |
| **Cache** | In-Memory Cache | Redis |
| **Service Discovery** | Static Endpoints | Consul, Kubernetes |
| **TLS Certificates** | Local Certs / Key Files | Automated Let's Encrypt (AutoCert) |
| **Observability** | Structured JSON Logs + Prometheus Metrics | OpenTelemetry (OTel) Tracing |

---

## MCP Server

NGateX includes a built-in **[Model Context Protocol (MCP)](https://modelcontextprotocol.io/)** server so compatible clients (Claude Desktop, Cursor, or custom automation agents) can inspect traffic, manage routes, tune circuit breakers, and audit security policies over JSON-RPC 2.0—protected by JWT authentication and RBAC.

```bash
# Run over stdio (local desktop clients)
./ngatex mcp

# Run over SSE (remote clients)
./ngatex mcp --transport sse --port 8082
```

See the full **[MCP Integration Guide](docs/MCP_INTEGRATION_GUIDE.md)** for client setup snippets, tool references, live context resources, and pre-built diagnostic prompts.

---

## Configuration

NGateX uses a **4-tier configuration resolution** model (highest to lowest precedence):

1. **Environment Variables** — e.g. `NGATEX_SERVER_PORT=9090`
2. **Runtime Overrides** — applied live through the Web UI, CLI, or Admin API
3. **Configuration File** — YAML or JSON (see [configs/config.yaml](configs/config.yaml))
4. **Built-in Defaults** — sensible zero-config defaults

> **Production Security Note:** Always override `auth.jwt.secret` with a strong random secret (via config file or environment variable) and enable TLS/mTLS before exposing NGateX in production. See [SECURITY.md](SECURITY.md) for the full hardening checklist.

---

## CLI & REST Admin API

### REST Admin API

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/health` | Health check probe |
| `GET` / `POST` | `/api/v1/routes` | List or create proxy routes |
| `GET` / `PUT` / `DELETE` | `/api/v1/routes/{id}` | Read, update, or delete a route |
| `GET` / `POST` | `/api/v1/services` | List or create upstream service pools |
| `GET` | `/api/v1/features` | List feature nodes and active parameters |
| `PUT` | `/api/v1/features/{name}/enable` | Enable a feature node live |
| `PUT` | `/api/v1/features/{name}/disable` | Disable a feature node live |
| `GET` / `PUT` | `/api/v1/config` | Read or update effective configuration |
| `GET` | `/api/v1/status` | Gateway version, uptime, and driver status |
| `GET` | `/api/v1/audit` | Query RBAC & mutation audit logs |

<details>
<summary><strong>View Full CLI Command Reference (24 commands)</strong></summary>

```text
ngatex start           Start the gateway server
ngatex stop            Gracefully stop the server
ngatex restart         Restart the running gateway server
ngatex version         Print build version information
ngatex route           Manage proxy routes
ngatex service         Manage upstream services
ngatex project         Manage workspaces / projects
ngatex cert            Manage TLS certificates
ngatex config          Manage configuration and hot-reload
ngatex user            Manage administrator & operator users
ngatex rbac            Manage RBAC roles and permissions
ngatex apikey          Issue and revoke API keys
ngatex ratelimit       Configure rate-limiting rules
ngatex circuitbreaker  Configure circuit breakers
ngatex feature         Enable or disable feature nodes
ngatex plugin          Manage gateway plugins
ngatex policy          Manage security & auth policies
ngatex metrics         Inspect Prometheus metrics
ngatex logs            View gateway and audit logs
ngatex status          Display gateway health and status
ngatex analytics       Inspect traffic analytics
ngatex backup          Create, list, and restore database backups
ngatex cluster         Manage cluster nodes
ngatex mcp             Launch the built-in MCP server (stdio / SSE)
```

</details>

---

## Development & Testing

```bash
# Run the full test suite
go test -v ./...

# Run static analysis
go vet ./...

# Build both binaries with version metadata
go build -ldflags="-s -w -X github.com/saim-sahabir/ngatex/internal/cli.Version=v0.1.0" -o ngatex ./cmd/ngatex
go build -ldflags="-s -w -X main.version=0.1.0" -o ngatex-mcp ./cmd/ngatex-mcp
```

---

## Contributing & Security

- **Contributing:** Pull requests, bug reports, and feature ideas are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a PR.
- **Security:** Please report security vulnerabilities privately via GitHub Security Advisories as described in [SECURITY.md](SECURITY.md).

---

## License

Distributed under the **MIT License**. See [LICENSE](LICENSE) for full details.
