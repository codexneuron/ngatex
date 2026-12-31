# Routing, Upstreams & Load Balancing

NGateX routes incoming requests from the public gateway listener (`server.port`) through the feature and authentication chains to target upstream URLs or load-balanced service pools.

---

## Route Rules

Each route defines how a request path is matched and forwarded:

| Field | Type | Description |
| :--- | :--- | :--- |
| `id` | `string` | Unique identifier for the route (e.g. `payments-api`). |
| `project_id` | `string` | Workspace / project namespace (defaults to `default`). |
| `path` | `string` | URL path prefix or wildcard pattern (e.g. `/api/v1/payments/*`). |
| `methods` | `[]string` | Allowed HTTP methods (e.g. `["GET", "POST"]`). Empty allows all methods. |
| `upstream` | `string` | Either a registered **Service ID** (e.g. `payments-cluster`) or a direct target URL (e.g. `http://10.0.2.40:9000`). |
| `strip_prefix` | `bool` | Removes the matched path prefix before forwarding to the upstream. |
| `version` | `string` | Optional API version tag (`v1`, `v2`, etc.). |
| `timeout_ms` | `int` | Route-specific upstream timeout in milliseconds (`0` inherits global timeout). |
| `manage_redirects` | `bool` | Rewrites upstream `Location` redirect headers to match the gateway's external host and protocol. |
| `rate_limit_rps` | `int` | Per-route requests-per-second cap (`0` inherits global rate limit). |
| `rate_limit_burst` | `int` | Per-route burst allowance (`0` inherits global burst). |

### Prefix Stripping Example

With `path: "/api/v2/orders/*"` and `upstream: "http://orders-service:7070"`:

- `strip_prefix: false` → `GET /api/v2/orders/123` proxies to `http://orders-service:7070/api/v2/orders/123`
- `strip_prefix: true` → `GET /api/v2/orders/123` proxies to `http://orders-service:7070/123`

### Managing Routes via CLI

```bash
# List routes (optionally filtered by workspace)
ngatex route list --project default

# Add a route
ngatex route add \
  --id orders-api \
  --path "/api/v2/orders/*" \
  --methods "GET,POST,PATCH" \
  --upstream "orders-mesh" \
  --strip-prefix \
  --timeout-ms 4000

# Update a route
ngatex route update orders-api --timeout-ms 6000 --manage-redirects

# Delete a route
ngatex route delete orders-api
```

---

## Upstream Services & Load Balancing

Group multiple backend instances into a named **Service** so routes can reference the logical service ID instead of hardcoded hostnames.

### Supported Load Balancing Strategies

| Strategy | Behavior |
| :--- | :--- |
| `round_robin` | Distributes requests evenly across healthy endpoints in sequence (default). |
| `least_connections` | Routes traffic to the endpoint with the fewest active connections. |
| `random` | Selects an endpoint at random per request. |
| `weighted` | Distributes traffic proportionally based on each endpoint's `weight`. |

### Managing Services via CLI

```bash
# Create an upstream service pool
ngatex service add \
  --id users-pool \
  --name "Identity & Users Service" \
  --load-balancer least_connections \
  --endpoints '[{"address":"10.0.20.21","port":8090,"weight":1},{"address":"10.0.20.22","port":8090,"weight":2}]'

# List all services
ngatex service list

# Update load balancing strategy
ngatex service update users-pool --load-balancer weighted

# Delete a service
ngatex service delete users-pool
```

---

## Multi-Protocol Proxy Support

The `internal/proxy` layer supports:

- **HTTP/1.1 & HTTP/2** — Standard REST, JSON, and streaming APIs.
- **HTTP/3 (QUIC)** — Low-latency UDP-based proxying when enabled with TLS.
- **WebSocket** — Full-duplex `Upgrade: websocket` connection proxying.
- **gRPC** — HTTP/2 trailer-preserving gRPC upstream proxying.
- **FastCGI** — Direct FastCGI application proxying.

---

## Multi-Workspace Isolation

Use **Workspaces** (projects) to separate environments or teams (for example, `default`, `staging`, `payments-team`). Routes, upstream services, and API keys can all be scoped by `project_id`:

```bash
# Create a workspace
ngatex project add --id staging --name "Staging Environment"

# List routes in a specific workspace
ngatex route list --project staging
```
