# Technology Stack

**Analysis Date:** 2026-05-03

## Languages

**Primary:**
- Go 1.21+ - CLI application, primary language for the entire codebase

## Runtime

**Environment:**
- Go 1.21+ runtime

**Build:**
- Standard Go toolchain (`go build`, `go test`)
- Makefile for build automation

**Package Manager:**
- Go modules (module name: `github.com/sandwich/burrow`)
- No external dependencies (Go standard library only)
- `.gocache/` directory contains download cache

## Frameworks

**CLI Framework:**
- Custom `cli` package (`internal/cli/`) - minimal flag-based argument parsing using Go's `flag` package

**Testing:**
- Go `testing` package (standard library)
- Table-driven test pattern
- Mock HTTP server approach for integration testing
- Config: Run with `go test ./...`

**Build/Dev:**
- Make for build orchestration (`Makefile`)
- Git-based version injection via ldflags (`-X main.version`, `-X main.commit`, `-X main.date`)

## Key Dependencies

**Zero external dependencies:**
This project uses only Go standard library:
- `encoding/json` - JSON marshaling for API payloads and contract files
- `encoding/xml` - XML parsing for sitemap.xml parsing
- `net/http` - HTTP client for Bunny.net API calls
- `net/url` - URL parsing and resolution
- `flag` - Command-line flag parsing
- `os` - File I/O, environment variables, process execution
- `os/exec` - External process execution (credential stores, optional LLM analyzer)
- `context` - Context passing through CLI/API flows
- `regexp` - Endpoint pattern extraction from HTML documentation
- `crypto/sha256` - Content hashing for snapshots
- `bufio`, `bytes`, `io` - Stream processing and buffering

## Configuration

**Environment:**
- `BUNNY_API_KEY` - Bunny.net API authentication key (optional, prompts if not set)
- `BURROW_CONFIG_DIR` - Override config directory location (defaults to `$HOME/.config/burrow` on Linux/macOS)
- `BURROW_CREDENTIAL_STORE` - Force specific credential store: `keychain|secret-tool|pass|registry|file`
- `BURROW_BASE_URL` - Bunny.net API base URL (default: `https://api.bunny.net`)
- `BURROW_LLM_ANALYZER` - Path to external analyzer executable (optional, heuristic analyzer included)

**Configuration File:**
- Location: `$BURROW_CONFIG_DIR/config.json` (typically `~/.config/burrow/config.json`)
- Format: JSON
- Contents: `{"base_url": "https://..."}` (base_url is optional)
- Read/write handled by `internal/config/Manager`

## Platform Requirements

**Development:**
- Go 1.21+ installed
- UNIX-like shell (bash/zsh) for Makefile (Windows support via WSL or PowerShell)
- GNU `make`
- Git (for version injection)

**Production/CLI Usage:**
- Go 1.21+ runtime to build from source
- Cross-platform support: Linux, macOS, Windows
- Credential store requirements vary by platform:
  - **macOS**: `security` command (Keychain) - built-in
  - **Linux**: `secret-tool` (systemd secret service), `pass` (password manager), or file fallback
  - **Windows**: `reg` command + `powershell` for registry storage (built-in), or file fallback
  - **Any platform**: File-based fallback at `$BURROW_CONFIG_DIR/credentials.json`

## Build Configuration

**Makefile targets:**
- `make build` - Compile binary to `bin/burrow` with version info
- `make test` - Run full test suite (`go test ./...`)
- `make coverage` - Generate coverage report
- `make install` - Install to `$GOBIN` / `$GOPATH/bin`

**Version Injection:**
- VERSION: Can override (default: `dev`)
- COMMIT: Git short hash auto-extracted
- DATE: ISO 8601 UTC timestamp
- Example: `make build VERSION=v1.0.0`

## Code Organization

**Entry Point:**
- `cmd/burrow/main.go` - Main CLI binary

**Binaries:**
- `burrow` - Primary CLI tool
- `burrow-analyzer` - Optional heuristic analyzer executable (referenced by `BURROW_LLM_ANALYZER`)

**Core Packages:**
- `internal/bunny/` - Bunny.net HTTP API client
- `internal/cli/` - CLI runner and command framework
- `internal/config/` - Configuration file management
- `internal/credentials/` - Multi-platform credential storage
- `internal/contracts/` - API contract data model and I/O
- `internal/scrape/` - Endpoint extraction from HTML/XML
- `internal/openapi/` - OpenAPI/Swagger spec parsing
- `internal/burrow/` - Command implementations (auth, api, contracts, endpoints, scrape, doctor, config)

---

*Stack analysis: 2026-05-03*
