---
title: Home
hide:
  - navigation
  - toc
---

<div class="ngx-hero" markdown="1">

![NGateX Logo](assets/logo.png)

# NGateX Documentation

A lightweight, high-performance, self-hosted API Gateway written in Go. Single binary deployment with zero external dependencies by default, an embedded Management Console, full-parity CLI, REST Admin API, and built-in Model Context Protocol (MCP) server.

<div class="ngx-actions" markdown="1">
[Download NGateX](getting-started/installation.md#direct-executable-downloads){ .md-button .md-button--primary }
[Download MCP Server](reference/mcp-server.md#download-ngatex-mcp-executable){ .md-button }
[Quick Start](getting-started/quickstart.md){ .md-button }
[GitHub Releases](https://github.com/saim-sahabir/ngatex/releases/latest){ .md-button }
</div>

</div>

![NGateX System Dashboard](screenshots/dashboard.png){ .ngx-screenshot }

---

## Quick Downloads

Click your platform below to download the latest standalone executable directly from GitHub Releases (no archive extraction required).

### NGateX Gateway & CLI (`ngatex`)

<div class="ngx-dl-grid" markdown="1">
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Windows</div>
<div class="ngx-dl-arch">amd64 &middot; ngatex-windows-amd64.exe</div>
[Download .exe](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-windows-amd64.exe){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux x64</div>
<div class="ngx-dl-arch">amd64 &middot; ngatex-linux-amd64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-linux-amd64){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux ARM64</div>
<div class="ngx-dl-arch">arm64 &middot; ngatex-linux-arm64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-linux-arm64){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS Apple Silicon</div>
<div class="ngx-dl-arch">arm64 &middot; ngatex-darwin-arm64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-darwin-arm64){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS Intel</div>
<div class="ngx-dl-arch">amd64 &middot; ngatex-darwin-amd64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-darwin-amd64){ .md-button .md-button--primary }
</div>
</div>

### NGateX MCP Server (`ngatex-mcp`)

<div class="ngx-dl-grid" markdown="1">
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Windows</div>
<div class="ngx-dl-arch">amd64 &middot; ngatex-mcp-windows-amd64.exe</div>
[Download .exe](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-windows-amd64.exe){ .md-button }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux x64</div>
<div class="ngx-dl-arch">amd64 &middot; ngatex-mcp-linux-amd64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-linux-amd64){ .md-button }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux ARM64</div>
<div class="ngx-dl-arch">arm64 &middot; ngatex-mcp-linux-arm64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-linux-arm64){ .md-button }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS Apple Silicon</div>
<div class="ngx-dl-arch">arm64 &middot; ngatex-mcp-darwin-arm64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-darwin-arm64){ .md-button }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS Intel</div>
<div class="ngx-dl-arch">amd64 &middot; ngatex-mcp-darwin-amd64</div>
[Download Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-darwin-amd64){ .md-button }
</div>
</div>

---

## Core Capabilities

<div class="ngx-grid">
  <div class="ngx-card">
    <h3>Single Binary, Zero External Deps</h3>
    <p>Static Go binary (<code>CGO_ENABLED=0</code>) with embedded pure-Go SQLite, in-memory cache, and offline-ready Web UI.</p>
  </div>
  <div class="ngx-card">
    <h3>Multi-Protocol Reverse Proxy</h3>
    <p>Route HTTP/1.1, HTTP/2, HTTP/3, WebSocket, gRPC, and FastCGI traffic across weighted load-balanced upstream pools.</p>
  </div>
  <div class="ngx-card">
    <h3>Resilience Pipeline</h3>
    <p>Hot-toggleable Rate Limiting, Circuit Breakers, Retries, Timeouts, CORS, Compression, and Request/Response Transforms.</p>
  </div>
  <div class="ngx-card">
    <h3>Enterprise Security</h3>
    <p>JWT/JWKS, API Keys, OAuth2 Introspection, mTLS, automated Let's Encrypt TLS, custom RBAC roles, and mutation audit logs.</p>
  </div>
  <div class="ngx-card">
    <h3>Full-Surface Parity</h3>
    <p>Operate identically through YAML/JSON config files (hot-reloaded), the Web Console, CLI, REST Admin API, or MCP Server.</p>
  </div>
  <div class="ngx-card">
    <h3>Pluggable Enterprise Backends</h3>
    <p>Scale beyond defaults by swapping SQLite for PostgreSQL/MySQL/SQL Server, Memory for Redis, and Static for Consul/Kubernetes.</p>
  </div>
</div>

---

## Architecture Overview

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

---

## Where to Go Next

- **[Installation & Downloads](getting-started/installation.md)** — Download executables, verify SHA256 checksums, install via `go install`, or deploy with `systemd`.
- **[Quick Start](getting-started/quickstart.md)** — Boot NGateX, initialize your admin account, and proxy your first API in under 5 minutes.
- **[MCP Server](reference/mcp-server.md)** — Download `ngatex-mcp` and connect Claude Desktop, Cursor, or remote SSE clients.
- **[Configuration Reference](configuration/overview.md)** — Learn the 4-tier configuration precedence, hot reload, and every YAML/JSON key.
- **[Operations Guides](operations/routing-and-upstreams.md)** — Configure routes, upstream load balancing, resilience policies, security/RBAC, observability, and backups.
