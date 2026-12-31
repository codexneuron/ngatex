# Installation & Downloads

NGateX is distributed as a self-contained static binary (`CGO_ENABLED=0`) with the CLI, gateway server, embedded Web Management Console, and built-in MCP server compiled in. We also publish a dedicated standalone **`ngatex-mcp`** executable for lightweight MCP client deployments.

---

## Direct Executable Downloads

All buttons below link directly to the **latest** GitHub Release binaries.

### NGateX Gateway & CLI (`ngatex`)

<div class="ngx-dl-grid" markdown="1">
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Windows (x64)</div>
<div class="ngx-dl-arch">ngatex-windows-amd64.exe</div>
[Download Executable](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-windows-amd64.exe){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux (x64)</div>
<div class="ngx-dl-arch">ngatex-linux-amd64</div>
[Download Executable](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-linux-amd64){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux (ARM64)</div>
<div class="ngx-dl-arch">ngatex-linux-arm64</div>
[Download Executable](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-linux-arm64){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS (Apple Silicon)</div>
<div class="ngx-dl-arch">ngatex-darwin-arm64</div>
[Download Executable](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-darwin-arm64){ .md-button .md-button--primary }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS (Intel)</div>
<div class="ngx-dl-arch">ngatex-darwin-amd64</div>
[Download Executable](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-darwin-amd64){ .md-button .md-button--primary }
</div>
</div>

### Standalone MCP Server (`ngatex-mcp`)

<div class="ngx-dl-grid" markdown="1">
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Windows (x64)</div>
<div class="ngx-dl-arch">ngatex-mcp-windows-amd64.exe</div>
[Download MCP .exe](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-windows-amd64.exe){ .md-button }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux (x64)</div>
<div class="ngx-dl-arch">ngatex-mcp-linux-amd64</div>
[Download MCP Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-linux-amd64){ .md-button }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">Linux (ARM64)</div>
<div class="ngx-dl-arch">ngatex-mcp-linux-arm64</div>
[Download MCP Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-linux-arm64){ .md-button }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS (Apple Silicon)</div>
<div class="ngx-dl-arch">ngatex-mcp-darwin-arm64</div>
[Download MCP Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-darwin-arm64){ .md-button }
</div>
<div class="ngx-dl-card" markdown="1">
<div class="ngx-dl-os">macOS (Intel)</div>
<div class="ngx-dl-arch">ngatex-mcp-darwin-amd64</div>
[Download MCP Binary](https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-darwin-amd64){ .md-button }
</div>
</div>

!!! note "Checksums & Full Archives"
    Verify downloaded files against [`checksums.txt`](https://github.com/saim-sahabir/ngatex/releases/latest/download/checksums.txt), or browse full `.tar.gz` / `.zip` bundles (which include both binaries and starter `configs/config.yaml`) on the [GitHub Releases](https://github.com/saim-sahabir/ngatex/releases/latest) page.

---

## Command-Line Installation

=== "Linux (amd64 / arm64)"

    ```bash
    # Download latest NGateX & MCP binaries (swap amd64 for arm64 on ARM servers)
    curl -fLo ngatex https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-linux-amd64
    curl -fLo ngatex-mcp https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-linux-amd64

    chmod +x ngatex ngatex-mcp
    sudo mv ngatex ngatex-mcp /usr/local/bin/

    ngatex version
    ```

=== "macOS (Apple Silicon / Intel)"

    ```bash
    # Use darwin-arm64 for Apple Silicon or darwin-amd64 for Intel
    curl -fLo ngatex https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-darwin-arm64
    curl -fLo ngatex-mcp https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-darwin-arm64

    chmod +x ngatex ngatex-mcp
    sudo mv ngatex ngatex-mcp /usr/local/bin/

    ngatex version
    ```

=== "Windows (PowerShell)"

    ```powershell
    New-Item -ItemType Directory -Force -Path "C:\NGateX" | Out-Null

    Invoke-WebRequest `
      -Uri "https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-windows-amd64.exe" `
      -OutFile "C:\NGateX\ngatex.exe"

    Invoke-WebRequest `
      -Uri "https://github.com/saim-sahabir/ngatex/releases/latest/download/ngatex-mcp-windows-amd64.exe" `
      -OutFile "C:\NGateX\ngatex-mcp.exe"

    C:\NGateX\ngatex.exe version
    ```

---

## Install with `go install`

If you have **Go 1.24+** installed:

```bash
# Install the main gateway + CLI binary
go install github.com/saim-sahabir/ngatex/cmd/ngatex@latest

# Install the standalone MCP server binary
go install github.com/saim-sahabir/ngatex/cmd/ngatex-mcp@latest
```

Ensure `$(go env GOPATH)/bin` is on your `PATH`, then verify:

```bash
ngatex version
```

---

## Build from Source

Building from source requires **Go 1.24+** (tested with Go 1.26) and Git:

```bash
git clone https://github.com/saim-sahabir/ngatex.git
cd ngatex

# Run test suite
go test ./...

# Build static binaries
CGO_ENABLED=0 go build -trimpath \
  -ldflags="-s -w -X github.com/saim-sahabir/ngatex/internal/cli.Version=v0.2.0" \
  -o ngatex ./cmd/ngatex

CGO_ENABLED=0 go build -trimpath \
  -ldflags="-s -w -X main.version=0.2.0" \
  -o ngatex-mcp ./cmd/ngatex-mcp
```

---

## Running as a Linux `systemd` Service

For production Linux deployments, run NGateX under a dedicated non-root user with `systemd`:

```ini
# /etc/systemd/system/ngatex.service
[Unit]
Description=NGateX API Gateway
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=ngatex
Group=ngatex
WorkingDirectory=/var/lib/ngatex
ExecStart=/usr/local/bin/ngatex start -c /etc/ngatex/config.yaml
Restart=on-failure
RestartSec=5
LimitNOFILE=65536

# Optional environment overrides
Environment=NGATEX_LOG_LEVEL=info
Environment=NGATEX_LOG_FORMAT=json

[Install]
WantedBy=multi-user.target
```

Enable and start the service:

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin ngatex
sudo mkdir -p /etc/ngatex /var/lib/ngatex
sudo chown -R ngatex:ngatex /var/lib/ngatex

sudo systemctl daemon-reload
sudo systemctl enable --now ngatex
sudo systemctl status ngatex
```

!!! tip "Binding Privileged Ports (80 / 443)"
    To bind ports `80` or `443` without running as `root`, grant `CAP_NET_BIND_SERVICE` to the binary:
    ```bash
    sudo setcap cap_net_bind_service=+ep /usr/local/bin/ngatex
    ```
