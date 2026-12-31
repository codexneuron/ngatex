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
[Get Started](getting-started/installation.md){ .md-button .md-button--primary }
[Quick Start](getting-started/quickstart.md){ .md-button }
[CLI Reference](reference/cli.md){ .md-button }
[GitHub Repository](https://github.com/saim-sahabir/ngatex){ .md-button }
</div>

</div>

![NGateX System Dashboard](screenshots/dashboard.png){ .ngx-screenshot }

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

- **[Installation](getting-started/installation.md)** — Download prebuilt binaries for Linux, macOS, or Windows, install via `go install`, or build from source.
- **[Quick Start](getting-started/quickstart.md)** — Boot NGateX, initialize your admin account, and proxy your first API in under 5 minutes.
- **[Configuration Reference](configuration/overview.md)** — Learn the 4-tier configuration precedence, hot reload, and every YAML/JSON key.
- **[Operations Guides](operations/routing-and-upstreams.md)** — Configure routes, upstream load balancing, resilience policies, security/RBAC, observability, and backups.
- **[CLI](reference/cli.md), [REST API](reference/rest-api.md), & [MCP Server](reference/mcp-server.md)** — Complete command, endpoint, and automation references.
