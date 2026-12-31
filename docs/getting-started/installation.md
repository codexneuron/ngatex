# Installation

NGateX is distributed as a self-contained static binary (`CGO_ENABLED=0`) with the CLI, gateway server, embedded Web Management Console, and MCP server compiled in. No external database, cache, or runtime is required by default.

---

## Prebuilt Binaries (Recommended)

Download the latest release archive for your platform from the [GitHub Releases](https://github.com/saim-sahabir/ngatex/releases) page. Each archive contains:

- `ngatex` (or `ngatex.exe`) — Main API Gateway, CLI, Web UI, and built-in MCP server
- `ngatex-mcp` (or `ngatex-mcp.exe`) — Standalone MCP server binary
- `configs/config.yaml` — Annotated starter configuration
- `README.md` & `LICENSE`

=== "Linux (amd64 / arm64)"

    ```bash
    # Replace v0.1.0 and linux_amd64 (or linux_arm64) as needed
    curl -LO https://github.com/saim-sahabir/ngatex/releases/download/v0.1.0/ngatex_v0.1.0_linux_amd64.tar.gz
    curl -LO https://github.com/saim-sahabir/ngatex/releases/download/v0.1.0/checksums.txt

    # Verify checksum
    sha256sum -c checksums.txt --ignore-missing

    # Extract and install
    tar -xzf ngatex_v0.1.0_linux_amd64.tar.gz
    sudo mv ngatex_v0.1.0_linux_amd64/ngatex /usr/local/bin/
    sudo mv ngatex_v0.1.0_linux_amd64/ngatex-mcp /usr/local/bin/

    ngatex version
    ```

=== "macOS (Apple Silicon / Intel)"

    ```bash
    # Use darwin_arm64 for Apple Silicon or darwin_amd64 for Intel
    curl -LO https://github.com/saim-sahabir/ngatex/releases/download/v0.1.0/ngatex_v0.1.0_darwin_arm64.tar.gz
    tar -xzf ngatex_v0.1.0_darwin_arm64.tar.gz

    sudo mv ngatex_v0.1.0_darwin_arm64/ngatex /usr/local/bin/
    sudo mv ngatex_v0.1.0_darwin_arm64/ngatex-mcp /usr/local/bin/

    ngatex version
    ```

=== "Windows (PowerShell)"

    ```powershell
    Invoke-WebRequest `
      -Uri "https://github.com/saim-sahabir/ngatex/releases/download/v0.1.0/ngatex_v0.1.0_windows_amd64.zip" `
      -OutFile "ngatex.zip"

    Expand-Archive -Path "ngatex.zip" -DestinationPath "C:\NGateX" -Force
    C:\NGateX\ngatex_v0.1.0_windows_amd64\ngatex.exe version
    ```

---

## Install with `go install`

If you have **Go 1.24+** installed:

```bash
# Install the main gateway + CLI binary
go install github.com/saim-sahabir/ngatex/cmd/ngatex@latest

# (Optional) Install the standalone MCP server binary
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
  -ldflags="-s -w -X github.com/saim-sahabir/ngatex/internal/cli.Version=v0.1.0" \
  -o ngatex ./cmd/ngatex

CGO_ENABLED=0 go build -trimpath \
  -ldflags="-s -w -X main.version=0.1.0" \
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
