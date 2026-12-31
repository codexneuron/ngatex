# Configuration Reference

NGateX supports both **YAML** (`.yaml` / `.yml`) and **JSON** (`.json`) configuration files with live file watching and hot reload.

---

## 4-Tier Configuration Resolution

Configuration values are resolved in strict precedence order from highest to lowest:

| Priority | Layer | Description |
| :---: | :--- | :--- |
| **1 (Highest)** | **Environment Variables** | `NGATEX_*` environment variables override all other layers. |
| **2** | **Runtime Overrides** | Live changes applied via the Web Console, CLI, or REST Admin API. |
| **3** | **Configuration File** | Values declared in `config.yaml` or `config.json`. |
| **4 (Lowest)** | **Built-in Defaults** | Safe zero-config defaults (`0.0.0.0:8080`, SQLite `ngatex.db`, in-memory cache). |

---

## Environment Variables

The following environment variables are supported out of the box:

| Variable | Config Field | Example |
| :--- | :--- | :--- |
| `NGATEX_SERVER_HOST` | `server.host` | `0.0.0.0` |
| `NGATEX_SERVER_PORT` | `server.port` | `8080` |
| `NGATEX_DATABASE_DRIVER` | `database.driver` | `sqlite` \| `postgres` \| `mysql` \| `mssql` |
| `NGATEX_DATABASE_DSN` | `database.dsn` | `postgres://user:pass@localhost:5432/ngatex?sslmode=disable` |
| `NGATEX_CACHE_DRIVER` | `cache.driver` | `memory` \| `redis` |
| `NGATEX_CACHE_REDIS_URL` | `cache.redis_url` | `redis://localhost:6379` |
| `NGATEX_LOG_LEVEL` | `logging.level` | `debug` \| `info` \| `warn` \| `error` |
| `NGATEX_LOG_FORMAT` | `logging.format` | `json` \| `text` |

---

## Complete Annotated `config.yaml`

```yaml
# Listener & shutdown settings
server:
  host: "0.0.0.0"
  port: 8080
  ports: []                   # Optional additional public listener ports (e.g. [8080, 8443])
  admin_port: 8081            # Management Console & REST Admin API port (defaults to port + 1)
  graceful_timeout: 15        # Seconds to wait for in-flight requests on shutdown

# Storage provider
database:
  driver: "sqlite"            # sqlite | postgres | mysql | mssql
  dsn: "ngatex.db"            # File path (SQLite) or driver DSN

# Cache provider
cache:
  driver: "memory"            # memory | redis
  redis_url: ""               # Required when driver is "redis" (e.g. redis://localhost:6379)

# Structured logging
logging:
  level: "info"               # debug | info | warn | error
  format: "json"              # json | text

# TLS / Certificates
tls:
  enabled: false
  cert_file: ""               # Path to PEM certificate chain
  key_file: ""                # Path to PEM private key
  auto_cert: false            # Enable automatic Let's Encrypt ACME certificates

# Service discovery
discovery:
  driver: "static"            # static | consul | kubernetes | etcd
  address: ""                 # Optional discovery backend address

# Middleware & resilience feature pipeline
features:
  rate_limit:
    enabled: true
    requests_per_second: 500
    burst: 1000
    trust_proxy: false        # Honor X-Forwarded-For / X-Real-IP behind a load balancer
  circuit_breaker:
    enabled: true
    threshold: 5              # Consecutive failures before opening circuit
    timeout: "30s"            # Open state cooldown duration
  retry:
    enabled: false
    max_retries: 3
    backoff: "exponential"    # fixed | exponential
  timeout:
    enabled: true
    default_ms: 30000         # Default upstream timeout in milliseconds
  cors:
    enabled: true
    allowed_origins: ["https://app.example.com"]
    allowed_methods: ["GET", "POST", "PUT", "DELETE", "OPTIONS"]
    allowed_headers: ["Content-Type", "Authorization", "X-API-Key"]
    max_age: 86400
  compression:
    enabled: true
    min_length: 1024          # Minimum response size in bytes before compressing
  transform:
    enabled: false

# Authentication providers
auth:
  jwt:
    enabled: true
    secret: "replace-with-strong-secret"
    jwks_url: ""              # Optional JWKS endpoint for RS256/ES256
    issuer: ""                # Optional expected JWT issuer claim
    algorithm: "HS256"        # HS256 | RS256 | ES256
  oauth2:
    enabled: false
    introspection_url: ""
    client_id: ""
    client_secret: ""
  api_key:
    enabled: false
    header_name: "X-API-Key"
  mtls:
    enabled: false
    ca_file: ""               # Path to client CA PEM bundle

# Custom RBAC roles (in addition to built-in SuperAdmin, Admin, Viewer)
roles:
  - name: "operator"
    permissions: ["read", "write"]
  - name: "auditor"
    permissions: ["read"]

# Upstream service pools
services:
  - id: "payments-cluster"
    project_id: "default"
    name: "Payments Core Cluster"
    load_balancer: "round_robin"   # round_robin | least_connections | random | weighted
    endpoints:
      - address: "10.0.10.11"
        port: 8080
        weight: 1
      - address: "10.0.10.12"
        port: 8080
        weight: 1

# Proxy route rules
routes:
  - id: "payments-api"
    project_id: "default"
    path: "/api/v1/payments/*"
    methods: ["GET", "POST", "PUT"]
    upstream: "payments-cluster"   # Service ID or direct http(s):// URL
    strip_prefix: false
    version: "v1"
    timeout_ms: 5000
    manage_redirects: false
    rate_limit_rps: 250
    rate_limit_burst: 500
```

---

## Hot Reload

NGateX supports hot reloading configuration changes without dropping active connections:

- **Web Console:** Open **Configuration** and click **Hot Reload** (or save changes in the Visual Form / Raw JSON editor).
- **CLI:**
  ```bash
  ngatex config reload
  ```
- **REST API:**
  ```bash
  curl -X POST http://localhost:8081/api/v1/config/reload \
    -H "Authorization: Bearer $TOKEN"
  ```

### Port Validation & Rebinding

Before changing `server.port` or `server.admin_port`, validate port availability:

```bash
curl "http://localhost:8081/api/v1/config/validate-port?port=8090" \
  -H "Authorization: Bearer $TOKEN"
```

Note that `server.port` and `server.admin_port` must be distinct valid TCP ports (`1–65535`).
