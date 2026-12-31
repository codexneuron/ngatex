# Security Policy

## Supported Versions

NGateX is currently under active development. Security fixes are applied to the `main` branch and included in the latest release.

| Version | Supported |
| :--- | :--- |
| `main` (latest) | :white_check_mark: |

## Reporting a Vulnerability

**Please do not report security vulnerabilities through public GitHub issues.**

If you discover a security vulnerability in NGateX, please report it privately using GitHub Security Advisories:

- Open a private advisory at: https://github.com/saim-sahabir/ngatex/security/advisories/new

Please include as much of the following information as possible to help us triage and resolve the issue quickly:

- Type of vulnerability (e.g., authentication bypass, RBAC escalation, SSRF, injection, TLS/mTLS issue)
- Affected component or file path
- Step-by-step reproduction instructions or a minimal proof of concept
- Potential impact and any suggested remediation

We will acknowledge receipt of your report as promptly as possible and coordinate disclosure once a fix is ready.

## Production Hardening Checklist

When deploying NGateX in production:

1. **Set a strong JWT signing secret** via `auth.jwt.secret` or environment variables — never rely on default development secrets.
2. **Enable TLS / HTTPS** (and **mTLS** where appropriate) for both public gateway traffic and the Admin API.
3. **Restrict access to the Admin API (`admin_port`)** to trusted internal networks or VPNs.
4. **Use least-privilege RBAC roles** and rotate API keys regularly.
5. **Enable audit logging** and monitor unusual administrative actions.
