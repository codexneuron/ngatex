# Security, Auth, RBAC & TLS

NGateX is built with a banking-friendly security posture combining pluggable authentication chains, role-based access control, TLS/mTLS encryption, and complete audit logging.

---

## Authentication Chain

Configure one or more authentication providers under `auth` in `config.yaml` or via **Security Policies** in the Web Console.

### 1. JWT Authentication

Validates `Authorization: Bearer <token>` headers using symmetric (`HS256`) or asymmetric (`RS256` / `ES256` via JWKS) verification:

```yaml
auth:
  jwt:
    enabled: true
    secret: "replace-with-strong-32-byte-secret"
    algorithm: "HS256"       # HS256 | RS256 | ES256
    jwks_url: ""             # e.g. https://idp.example.com/.well-known/jwks.json
    issuer: "https://idp.example.com"
```

### 2. API Keys

Authenticate machine-to-machine clients via a configurable header (default `X-API-Key`). Keys are stored in the configured database provider and can be created or revoked live:

```yaml
auth:
  api_key:
    enabled: true
    header_name: "X-API-Key"
```

Manage API keys via CLI:

```bash
# Issue a new API key
ngatex apikey create --name "billing-worker" --key "ngx_live_your_generated_key"

# List active keys
ngatex apikey list

# Revoke a key by ID
ngatex apikey revoke <key-id>
```

### 3. OAuth2 Token Introspection

Validate opaque OAuth2 access tokens against an RFC 7662 introspection endpoint:

```yaml
auth:
  oauth2:
    enabled: true
    introspection_url: "https://auth.example.com/oauth2/introspect"
    client_id: "ngatex-gateway"
    client_secret: "replace-with-client-secret"
```

### 4. Mutual TLS (mTLS)

Verify client X.509 certificates against your trusted internal Certificate Authority bundle:

```yaml
auth:
  mtls:
    enabled: true
    ca_file: "/etc/ngatex/certs/client-ca.pem"
```

---

## Role-Based Access Control (RBAC)

NGateX ships with 3 built-in roles and supports custom roles defined in `config.yaml` or managed at runtime via the Web Console and Admin API:

| Built-in Role | Permissions | Typical Usage |
| :--- | :--- | :--- |
| `SuperAdmin` | `read`, `write`, `delete`, `admin` | Full control including user management, role permissions, and backups |
| `Admin` | `read`, `write`, `delete` | Manage routes, services, features, policies, and API keys |
| `Viewer` | `read` | Read-only access to dashboards, routes, metrics, and audit logs |

### Custom Roles

Define least-privilege roles in `config.yaml`:

```yaml
roles:
  - name: "operator"
    permissions: ["read", "write"]
  - name: "auditor"
    permissions: ["read"]
```

Or manage users & roles via CLI:

```bash
# Create an operator account
ngatex user add --username ops-lead --password "StrongPassword!2026" --role Admin

# List users
ngatex user list

# Inspect RBAC roles
ngatex rbac list
```

---

## TLS & Automated Let's Encrypt

Enable HTTPS termination on the public gateway listener using either local PEM files or automated Let's Encrypt certificates:

=== "Local Certificate Files"

    ```yaml
    tls:
      enabled: true
      cert_file: "/etc/ngatex/certs/fullchain.pem"
      key_file: "/etc/ngatex/certs/privkey.pem"
      auto_cert: false
    ```

=== "Automatic Let's Encrypt (AutoCert)"

    ```yaml
    tls:
      enabled: true
      auto_cert: true
    ```

---

## Audit Logging

Every administrative mutation (route changes, service updates, user/role edits, API key issuance/revocation, policy updates, and config reloads) is automatically recorded with actor identity, action, target resource, timestamp, and client IP.

Inspect audit logs via:

- **Web Console:** **Audit Logs** tab
- **CLI:** `ngatex logs`
- **REST API:** `GET /api/v1/audit`

---

## Production Hardening Checklist

1. **Generate a unique JWT secret** (`openssl rand -hex 32`) — never run in production with sample or default secrets.
2. **Restrict `server.admin_port` (`8081`)** to private VPC networks, localhost, or a VPN using firewall rules.
3. **Enable TLS/HTTPS** on public listeners (and **mTLS** for internal service-to-service or banking workloads).
4. **Apply least-privilege RBAC** — reserve `SuperAdmin` strictly for break-glass/user administration and create scoped `Viewer` / `operator` accounts for daily use.
5. **Enable Rate Limiting and Circuit Breakers** globally and override per route for high-cost endpoints.
6. **Schedule automated database backups** and monitor `/api/v1/audit` and `/api/metrics`.
