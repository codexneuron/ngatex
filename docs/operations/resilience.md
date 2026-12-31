# Resilience & Traffic Middleware

NGateX executes a configurable **Feature Node** pipeline before proxying requests to upstream services. Every feature node can be enabled, disabled, or tuned live without restarting the gateway.

---

## Built-in Feature Nodes

| Feature Node | Key | Purpose |
| :--- | :--- | :--- |
| **Rate Limit** | `rate_limit` | Token-bucket request throttling (global and per-route) to protect backends against spikes and abuse. |
| **Circuit Breaker** | `circuit_breaker` | Stops forwarding requests to degraded upstreams after consecutive failures, recovering automatically after a cooldown window. |
| **Retry** | `retry` | Retries transient upstream failures with `fixed` or `exponential` backoff. |
| **Timeout** | `timeout` | Enforces upper bounds on upstream response latency (`default_ms`, overridable per route via `timeout_ms`). |
| **CORS** | `cors` | Handles preflight `OPTIONS` requests and sets `Access-Control-Allow-*` headers cleanly. |
| **Compression** | `compression` | Compresses responses larger than `min_length` bytes when the client supports gzip/deflate. |
| **Transform** | `transform` | Applies request and response header/payload transformations. |

---

## Live Feature Toggling

=== "Web Console"

    Navigate to **Feature Nodes** in the sidebar. Toggle any card on or off immediately, or click **Configure Node Options** to adjust live parameters.

=== "CLI"

    ```bash
    # List all feature nodes and their current status
    ngatex feature list

    # Enable or disable a feature live
    ngatex feature enable rate_limit
    ngatex feature disable transform
    ```

=== "REST Admin API"

    ```bash
    # List features
    curl http://localhost:8081/api/v1/features \
      -H "Authorization: Bearer $TOKEN"

    # Enable a feature
    curl -X PUT http://localhost:8081/api/v1/features/circuit_breaker/enable \
      -H "Authorization: Bearer $TOKEN"

    # Disable a feature
    curl -X PUT http://localhost:8081/api/v1/features/compression/disable \
      -H "Authorization: Bearer $TOKEN"
    ```

---

## Tuning Rate Limits

Configure global rate limiting in `config.yaml`, the **Rate Limiter** console tab, or via REST API:

```yaml
features:
  rate_limit:
    enabled: true
    requests_per_second: 500
    burst: 1000
    trust_proxy: true    # Enable only when NGateX sits behind a trusted reverse proxy/LB
```

Update live via API:

```bash
curl -X PUT http://localhost:8081/api/v1/ratelimits \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"enabled": true, "requests_per_second": 500, "burst": 1000, "trust_proxy": true}'
```

For fine-grained control, set `rate_limit_rps` and `rate_limit_burst` on individual routes—route limits take precedence over the global rate limit for that path.

---

## Tuning Circuit Breakers

Prevent cascading failures when an upstream becomes slow or unreachable:

```yaml
features:
  circuit_breaker:
    enabled: true
    threshold: 5         # Consecutive failures before tripping open
    timeout: "30s"       # Time before transitioning to half-open probe state
```

Update live via API:

```bash
curl -X PUT http://localhost:8081/api/v1/circuitbreakers \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"enabled": true, "threshold": 5, "timeout": "30s"}'
```
