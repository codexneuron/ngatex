# Web Management Console

The NGateX Management Console is compiled directly into the `ngatex` binary using Go `embed.FS`. Every CSS and JavaScript asset is bundled offline—no internet access or external CDN is required, making it safe for air-gapped and banking environments.

By default, the console is served on `http://<host>:8081` (configured via `server.admin_port`).

---

## Theme Support (Dark & Light Modes)

Switch seamlessly between Dark Mode and Light Mode at any time using the theme toggle button in the top navigation bar. Your preference is saved locally in browser storage.

<div class="ngx-gallery" markdown="1">
<figure markdown="1">
![NGateX Dashboard in Dark Mode](../screenshots/dashboard.png){ .ngx-screenshot }
<figcaption>System Dashboard &mdash; Dark Mode</figcaption>
</figure>
<figure markdown="1">
![NGateX Dashboard in Light Mode](../screenshots/dashboard-light.png){ .ngx-screenshot }
<figcaption>System Dashboard &mdash; Light Mode</figcaption>
</figure>
</div>

---

## Key Console Views

### Route Rules & Upstream Services

Manage path-to-upstream routing rules, HTTP method filters, versioning, prefix stripping, and load-balanced upstream endpoint pools with live search and filtering.

<div class="ngx-gallery" markdown="1">
<figure markdown="1">
![Route Rules (Dark Mode)](../screenshots/routes.png){ .ngx-screenshot }
<figcaption>Route Rules &mdash; Dark Mode</figcaption>
</figure>
<figure markdown="1">
![Route Rules (Light Mode)](../screenshots/routes-light.png){ .ngx-screenshot }
<figcaption>Route Rules &mdash; Light Mode</figcaption>
</figure>
</div>

![Upstream Services Pool Table](../screenshots/upstreams.png){ .ngx-screenshot }

### Feature Nodes & Security Policies

Toggle resilience middleware live and configure authentication providers (JWT/JWKS, API Keys, OAuth2 Introspection, and mTLS) from dedicated cards.

<div class="ngx-gallery" markdown="1">
<figure markdown="1">
![Resilience Feature Nodes](../screenshots/features.png){ .ngx-screenshot }
<figcaption>Resilience Feature Nodes</figcaption>
</figure>
<figure markdown="1">
![Security and Authentication Policies](../screenshots/security.png){ .ngx-screenshot }
<figcaption>Security &amp; Authentication Policies</figcaption>
</figure>
</div>

---

## Productivity Features

- **Command Palette (`Ctrl+K`)** — Jump directly to any view, route, or setting from the top search bar.
- **Multi-Workspace Switcher** — Isolate routes, upstreams, and API keys by project workspace (`default` or custom workspaces).
- **Visual & Raw JSON Config Editor** — Edit gateway configuration visually or inspect/edit raw JSON with one-click **Hot Reload**.
- **Listener Ports Modal** — Inspect and validate active public and admin ports directly from the top bar (**Ports** button).
- **Role-Based Navigation** — Sensitive sections such as **Admin Users** and **Role Permissions** are restricted to `SuperAdmin` accounts and enforced server-side via RBAC middleware.
