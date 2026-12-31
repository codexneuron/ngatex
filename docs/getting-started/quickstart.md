# Quick Start

This guide walks you through launching NGateX, creating your administrator account, registering an upstream service, configuring your first route, and sending live traffic through the gateway.

---

## 1. Create a Configuration File

Create a `config.yaml` file (or start from `configs/config.yaml` in the repository):

```yaml
server:
  host: "0.0.0.0"
  port: 8080          # Public gateway proxy port
  admin_port: 8081    # Management Console & REST Admin API port
  graceful_timeout: 15

database:
  driver: "sqlite"
  dsn: "ngatex.db"

cache:
  driver: "memory"

logging:
  level: "info"
  format: "json"

auth:
  jwt:
    enabled: true
    secret: "replace-with-a-strong-random-32-byte-secret"
```

!!! warning "JWT Signing Secret Required"
    NGateX requires `auth.jwt.secret` to be configured on startup so Admin API sessions and RBAC tokens can be signed securely. Always generate a strong random secret before production use (e.g., `openssl rand -hex 32`).

---

## 2. Start the Gateway

```bash
ngatex start -c config.yaml
```

You should see structured JSON startup logs confirming:

- Configuration loaded (`server.port: 8080`, `admin_port: 8081`)
- Storage initialized (`sqlite`)
- Cache initialized (`memory`)
- Feature nodes registered
- Management Console & Admin API listening on `:8081`
- Gateway reverse proxy listening on `:8080`

To stop a running server gracefully at any time:

```bash
ngatex stop
```

---

## 3. Initialize Your Administrator Account

Open the Management Console in your browser at **`http://localhost:8081`**.

On a fresh database, NGateX automatically redirects to `/setup.html`:

1. Enter an **Admin Username** (e.g. `admin`), optional **Email**, and a strong **Password**.
2. Click **Complete Setup**.
3. NGateX creates the initial `SuperAdmin` account, issues a signed JWT session, and opens the **System Dashboard**.

Alternatively, initialize via the REST API:

```bash
curl -X POST http://localhost:8081/api/v1/setup \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"YourStrongPassword!"}'
```

---

## 4. Register an Upstream Service & Route

You can add upstreams and routes using the **Web Console**, **CLI**, or **REST Admin API**.

=== "Web Console"

    1. Open **Upstreams** in the left sidebar and click **+ Add Service**.
    2. Create a service named `payments-cluster` with endpoints `10.0.10.11:8080` and `10.0.10.12:8080` using `round_robin` load balancing.
    3. Open **Route Rules** and click **+ Add Route**.
    4. Set **Path** to `/api/v1/payments/*`, **Methods** to `GET, POST`, and **Upstream** to `payments-cluster`.
    5. Save — the route table hot-reloads immediately with zero downtime.

=== "CLI"

    ```bash
    # Add an upstream service pool
    ngatex service add \
      --id payments-cluster \
      --name "Payments Core Cluster" \
      --load-balancer round_robin \
      --endpoints '[{"address":"127.0.0.1","port":9090,"weight":1}]'

    # Add a proxy route pointing to that service
    ngatex route add \
      --id payments-api \
      --path "/api/v1/payments/*" \
      --methods "GET,POST" \
      --upstream "payments-cluster" \
      --timeout-ms 5000

    # Verify routes
    ngatex route list
    ```

=== "REST Admin API"

    ```bash
    # 1. Authenticate and capture a JWT bearer token
    TOKEN=$(curl -s -X POST http://localhost:8081/api/v1/auth/login \
      -H "Content-Type: application/json" \
      -d '{"username":"admin","password":"YourStrongPassword!"}' | jq -r .token)

    # 2. Create a route
    curl -X POST http://localhost:8081/api/v1/routes \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d '{
        "id": "payments-api",
        "path": "/api/v1/payments/*",
        "methods": "GET,POST",
        "upstream": "http://127.0.0.1:9090",
        "strip_prefix": false,
        "timeout_ms": 5000
      }'
    ```

---

## 5. Send Traffic & Verify Health

```bash
# Check gateway health
curl http://localhost:8081/api/health

# Send a proxied request through the public gateway port
curl -i http://localhost:8080/api/v1/payments/status

# Inspect Prometheus metrics
curl http://localhost:8081/api/metrics
```

---

## Next Steps

- Review the full [Configuration Reference](../configuration/overview.md) and [Storage/Cache Providers](../configuration/providers.md).
- Enable [Rate Limiting & Circuit Breakers](../operations/resilience.md) to protect upstream services.
- Harden your deployment with [TLS, mTLS, JWT, and RBAC](../operations/security.md).
- Connect AI assistants or IDE workflows using the built-in [MCP Server](../reference/mcp-server.md).
