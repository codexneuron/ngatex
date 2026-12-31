# Storage, Cache & Discovery Providers

Every infrastructure subsystem in NGateX sits behind a Go interface in `internal/<domain>`. You can start with zero external dependencies (SQLite + In-Memory + Static) and switch to enterprise backends solely via configuration.

---

## Storage Providers

NGateX persists routes, upstream services, users, API keys, workspaces/projects, and audit logs in the configured storage provider.

=== "SQLite (Default)"

    Uses pure-Go `modernc.org/sqlite` — no C compiler or system SQLite library required.

    ```yaml
    database:
      driver: "sqlite"
      dsn: "/var/lib/ngatex/ngatex.db"
    ```

    Recommended for single-node deployments, edge gateways, and local development. Supports built-in snapshot backups via `ngatex backup create` and the Web Console.

=== "PostgreSQL"

    Uses `pgx/v5` for high-concurrency multi-node clusters.

    ```yaml
    database:
      driver: "postgres"
      dsn: "postgres://ngatex:strong-password@db.internal:5432/ngatex?sslmode=require"
    ```

    Or via environment variables:

    ```bash
    export NGATEX_DATABASE_DRIVER=postgres
    export NGATEX_DATABASE_DSN="postgres://ngatex:strong-password@db.internal:5432/ngatex?sslmode=require"
    ```

=== "MySQL / MariaDB"

    Uses `go-sql-driver/mysql`.

    ```yaml
    database:
      driver: "mysql"
      dsn: "ngatex:strong-password@tcp(db.internal:3306)/ngatex?parseTime=true&tls=true"
    ```

=== "Microsoft SQL Server"

    Uses `microsoft/go-mssqldb`.

    ```yaml
    database:
      driver: "mssql"
      dsn: "sqlserver://ngatex:strong-password@db.internal:1433?database=ngatex&encrypt=true"
    ```

---

## Cache Providers

The cache layer powers fast rate-limiting counters, lookup acceleration, and shared runtime state.

=== "In-Memory (Default)"

    Zero-configuration local process cache with sub-microsecond latency.

    ```yaml
    cache:
      driver: "memory"
    ```

=== "Redis"

    Recommended when running multiple NGateX gateway instances behind a load balancer so rate limits and cached state are shared across nodes.

    ```yaml
    cache:
      driver: "redis"
      redis_url: "redis://:redis-password@redis.internal:6379/0"
    ```

    Or via environment variables:

    ```bash
    export NGATEX_CACHE_DRIVER=redis
    export NGATEX_CACHE_REDIS_URL="redis://:redis-password@redis.internal:6379/0"
    ```

---

## Service Discovery Providers

Control how NGateX resolves upstream service endpoints:

| Driver | Use Case | Example Configuration |
| :--- | :--- | :--- |
| `static` (default) | Manually defined upstream endpoint lists in config/DB | `discovery: { driver: "static" }` |
| `consul` | Dynamic HashiCorp Consul service catalog | `discovery: { driver: "consul", address: "http://127.0.0.1:8500" }` |
| `kubernetes` | Kubernetes Service / Endpoint discovery | `discovery: { driver: "kubernetes" }` |
| `etcd` | etcd key-value endpoint registry | `discovery: { driver: "etcd", address: "http://127.0.0.1:2379" }` |
