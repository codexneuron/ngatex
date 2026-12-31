# Contributing to NGateX

Thank you for your interest in contributing to **NGateX**! We welcome bug reports, feature requests, documentation improvements, and pull requests.

## Prerequisites

- **Go** 1.24 or later (1.26 recommended)
- **Git**

## Getting Started

1. **Fork** the repository on GitHub and clone your fork:
   ```bash
   git clone https://github.com/<your-username>/ngatex.git
   cd ngatex
   ```
2. **Create a feature branch** from `main`:
   ```bash
   git checkout -b feat/your-feature-name
   ```
3. **Run the existing test suite** to verify your environment:
   ```bash
   go test ./...
   ```

## Architecture & Coding Guidelines

- **Provider interfaces:** Storage, cache, certificate, and service discovery backends sit behind Go interfaces in `internal/<domain>`. Keep core gateway packages decoupled from concrete drivers.
- **Surface parity:** Whenever you add a configurable capability, aim to expose it consistently across the config file, REST Admin API (`internal/uiapi`), CLI (`internal/cli`), and Management UI (`web/`) / MCP tools (`mcp_server/`).
- **Tests:** Add unit or integration tests covering new behavior and bug fixes.
- **Formatting & linting:** Run `gofmt` and `go vet ./...` before committing.
- **No secrets or local artifacts:** Never commit local `config.yaml` files with real credentials/IPs, SQLite `.db` files, or compiled binaries.

## Verification Before Opening a PR

```bash
gofmt -s -w .
go vet ./...
go test -race ./...
go build ./cmd/ngatex
go build ./cmd/ngatex-mcp
```

## Submitting a Pull Request

1. Push your branch to your fork:
   ```bash
   git push -u origin feat/your-feature-name
   ```
2. Open a Pull Request against `main`, filling out the PR template with a clear summary, motivation, and test results.
3. Keep pull requests focused and reasonably sized so they are easy to review.

## Reporting Issues

- For bugs, please use the **Bug Report** issue template and include Go version, OS, config snippet (redacted), and steps to reproduce.
- For security vulnerabilities, **do not** open a public issue — please follow [SECURITY.md](SECURITY.md).
