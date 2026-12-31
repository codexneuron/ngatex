# Observability, Operations & Backups

NGateX provides built-in health checks, Prometheus metrics, OpenTelemetry tracing, structured JSON logging, traffic analytics, and point-in-time database backups.

---

## Health Checks & Status

Use the unauthenticated health probe for Kubernetes liveness/readiness checks or external load balancers:

```bash
curl http://localhost:8081/api/health
```

For detailed runtime status (version, active storage/cache drivers, listeners, and counts):

```bash
# CLI
ngatex status

# REST API
curl http://localhost:8081/api/v1/status -H "Authorization: Bearer $TOKEN"
```

---

## Prometheus Metrics

NGateX exposes standard Prometheus scrape metrics on `/api/metrics` (and a JSON summary on `/api/metrics/summary`):

```yaml
# Example prometheus.yml scrape config
scrape_configs:
  - job_name: "ngatex"
    metrics_path: "/api/metrics"
    static_configs:
      - targets: ["ngatex.internal:8081"]
```

Inspect metrics from the CLI:

```bash
ngatex metrics
```

---

## OpenTelemetry Distributed Tracing

NGateX initializes OpenTelemetry tracing on startup and exposes collected spans at `/api/traces` as well as in the Web Console's **Metrics** / **Analytics** views.

---

## Structured Logging

Configure log verbosity and output format in `config.yaml` or via environment variables:

```yaml
logging:
  level: "info"    # debug | info | warn | error
  format: "json"   # json | text
```

Or override at runtime:

```bash
NGATEX_LOG_LEVEL=debug NGATEX_LOG_FORMAT=text ngatex start -c config.yaml
```

---

## Traffic Analytics

Query real-time throughput, error rates, and latency percentiles (P95/P99):

```bash
# CLI
ngatex analytics

# REST API
curl http://localhost:8081/api/v1/analytics -H "Authorization: Bearer $TOKEN"
```

---

## Database Backups & Restore

When using the default SQLite storage provider, NGateX provides one-command snapshot backups and restores without stopping the server.

=== "CLI"

    ```bash
    # Create a timestamped snapshot backup
    ngatex backup create

    # Create a backup at a custom path
    ngatex backup create ./backups/pre-upgrade.db

    # List available backup files
    ngatex backup list

    # Restore from a backup snapshot
    ngatex backup restore ngatex_backup_20260820_020035.db
    ```

=== "REST Admin API"

    ```bash
    # List backups
    curl http://localhost:8081/api/v1/backup -H "Authorization: Bearer $TOKEN"

    # Trigger a snapshot backup
    curl -X POST http://localhost:8081/api/v1/backup/create -H "Authorization: Bearer $TOKEN"

    # Restore a backup
    curl -X POST http://localhost:8081/api/v1/backup/restore/<filename> \
      -H "Authorization: Bearer $TOKEN"

    # Delete an old backup
    curl -X DELETE http://localhost:8081/api/v1/backup/<filename> \
      -H "Authorization: Bearer $TOKEN"
    ```

=== "Web Console"

    Open **Backups** in the sidebar to create instant snapshots, inspect sizes/timestamps, restore, or delete old backups.

---

## Graceful Restarts & Lifecycle

NGateX writes its PID file (`ngatex.pid`) on startup and supports graceful draining controlled by `server.graceful_timeout` (default `15` seconds):

```bash
# Start server
ngatex start -c config.yaml

# Gracefully stop server
ngatex stop

# Restart server
ngatex restart -c config.yaml
```

You can also trigger a live system reload from the Admin API:

```bash
curl -X POST http://localhost:8081/api/v1/system/restart \
  -H "Authorization: Bearer $TOKEN"
```
