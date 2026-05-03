# External Integrations

**Analysis Date:** 2026-05-03

## APIs & External Services

**Bunny.net CDN API:**
- Service: Bunny.net content delivery and API management
- Purpose: Core API integration - all burrow operations target the Bunny.net API
- Base URL: `https://api.bunny.net` (configurable via `BURROW_BASE_URL` or `config.json`)
- SDK/Client: Custom HTTP client in `internal/bunny/client.go`
- Auth: API key via `AccessKey` HTTP header
- HTTP Methods: GET, POST, PUT, PATCH, DELETE (generic API caller)
- Example endpoints (from contract pattern):
  - `GET /pullzone`
  - `GET /pullzone/{id}`
  - `POST /pullzone`
  - `GET /stream` (uses different base URL: `https://video.bunnycdn.com`)
- Contract discovery: Local JSON contract at `contracts/contract.json` lists available endpoints

**Bunny.net API Documentation (scraping):**
- Service: Bunny.net API reference docs (web)
- Purpose: Auto-discovery of API endpoints and documentation
- URL patterns: Configurable URLs for contract sync and scraping
- Approach: HTML scraping with regex pattern extraction (`internal/scrape/extract.go`)
- Regex pattern: `(?i)\b(get|post|put|patch|delete|head|options)\b\s+(?:https?://[^\s"'<>/]+)?(/[^\s"'<>]+)`
- Supports: Sitemap-based discovery (`burrow scrape sitemap`)

**OpenAPI Document Import:**
- Service: OpenAPI 3.0 / Swagger 2.0 specification import
- Purpose: Contract generation from standardized API specs
- Parser: `internal/openapi/openapi.go`
- Supported formats: JSON OpenAPI 3.0 and Swagger 2.0
- Fields extracted: method, path, baseURL (from servers), operationID, summary, description
- Sources: File-based (`--file ./openapi.json`) or URL-based (`--url https://...`)

## Data Storage

**Contracts (Local JSON):**
- Type: Local filesystem JSON
- File path: `contracts/contract.json` (repository-committed) + `$BURROW_CONFIG_DIR/contract.json`
- Client: `internal/contracts/` package
- Format: JSON with schema version 1
- Structure:
  ```json
  {
    "version": 1,
    "updated_at": "2026-05-03T...",
    "sources": [
      {
        "url": "https://docs.bunny.net/...",
        "fetched_at": "2026-05-03T...",
        "sha256": "..."
      }
    ],
    "endpoints": [
      {
        "id": "op-123",
        "method": "GET",
        "path": "/pullzone/{id}",
        "base_url": "https://api.bunny.net",
        "docs_url": "https://docs.bunny.net/...",
        "description": "Get pull zone details"
      }
    ]
  }
  ```

**Configuration (Local JSON):**
- Type: Local filesystem JSON
- File path: `$BURROW_CONFIG_DIR/config.json` (e.g., `~/.config/burrow/config.json`)
- Client: `internal/config/Manager`
- Format: Minimal JSON
- Contents: `{"base_url": "https://api.bunny.net"}`
- Fallback: Auto-created if missing with defaults

**Credentials (Multi-backend):**
- Type: Secure credential storage with platform-specific backends
- Secret name: `bunny_api_key`
- Storage backends (auto-selected by platform):
  - **macOS**: Keychain (`security` command) via `internal/credentials/keychain_store.go`
  - **Linux**: systemd Secret Service (`secret-tool` command) via `internal/credentials/secret_tool_store.go`
  - **Linux fallback**: Unix password manager (`pass` command) via `internal/credentials/pass_store.go`
  - **Windows**: Registry (HKCU\Software\burrow) via `internal/credentials/registry_store.go`
  - **Any platform fallback**: Encrypted JSON file at `$BURROW_CONFIG_DIR/credentials.json` via `internal/credentials/file_store.go`
- Override: Set `BURROW_CREDENTIAL_STORE=keychain|secret-tool|pass|registry|file` to force specific store

**Scrape Snapshots (Local files):**
- Type: Cached HTML snapshots from documentation scrapes
- File path: Temp directory (implementation detail in `scrape_cmd.go`)
- Format: Raw HTML + SHA256 hash
- Purpose: Avoid re-fetching same content during contract sync/analysis

## Authentication & Identity

**Auth Provider:**
- Type: API key-based authentication (Bunny.net)
- Bunny API Key: Retrieved from:
  1. Environment variable `BUNNY_API_KEY` (if set)
  2. Credential store (selected per platform above)
  3. User prompt if not found
- Implementation: `internal/credentials/Manager.ResolveAPIKey()`
- Header: `AccessKey: <api-key>` on all HTTP requests to Bunny.net

**Credential Management:**
- `burrow auth login` - Prompt for API key and store securely
- `burrow auth login --stdin` - Read API key from stdin
- `burrow auth status` - Show credential source and stored state
- `burrow auth logout` - Delete stored credential (falls back to environment/prompt)
- Multi-store support allows portable credential configuration

## Monitoring & Observability

**Error Tracking:**
- None - errors logged to stderr via CLI

**Logs:**
- Approach: Simple stderr/stdout printing
- Config diagnostics: `burrow doctor` command checks:
  - Config file readable/writable
  - Credentials resolvable
  - Network connectivity to Bunny.net API (optional `--check-auth`)
  - System credential store availability

## CI/CD & Deployment

**Hosting:**
- Distributed as source (GitHub repository)
- Build from source: `go build ./cmd/burrow` or `make build`
- Install to system: `go install ./cmd/burrow` or `make install`

**CI Pipeline:**
- Service: GitHub Actions
- Config: `.github/workflows/ci.yml`
- Matrix: Ubuntu, macOS, Windows with Go 1.21.x
- Steps:
  - Checkout code
  - Setup Go 1.21.x
  - Format check (`gofmt -l .`)
  - Test suite (`go test ./...`)
- On: Push and pull request (all branches)
- Fail-fast: Disabled (all matrix combos run independently)

## Environment Configuration

**Required env vars:**
- `BUNNY_API_KEY` - API key for Bunny.net (optional if using credential store)

**Optional env vars:**
- `BURROW_CONFIG_DIR` - Config directory override (defaults to `$HOME/.config/burrow` or platform equivalent)
- `BURROW_CREDENTIAL_STORE` - Force credential store backend
- `BURROW_BASE_URL` - Bunny.net API base URL override
- `BURROW_LLM_ANALYZER` - Path to external analyzer executable

**Secrets location:**
- Depends on credential store (see "Credentials" section above)
- File fallback: `$BURROW_CONFIG_DIR/credentials.json` (JSON with key field)
- WARNING: File store is plaintext - use platform credential stores when possible

## Webhooks & Callbacks

**Incoming:**
- None - CLI is command-driven

**Outgoing:**
- None - Direct API calls only

## External Tool Integration

**Optional LLM Analyzer:**
- Protocol: Subprocess stdin/stdout JSON
- Input format: `{"url": "...", "html": "...", "contract": {...}}`
- Output format: Updated contract JSON (same structure as above)
- Reference implementation: `cmd/burrow-analyzer/` (heuristic regex-based, no LLM)
- Invoked by: `internal/burrow/scrape_cmd.go` when `BURROW_LLM_ANALYZER` is set
- Purpose: Enhanced endpoint extraction from documentation

**External Credential Store Commands:**
- Used dynamically based on platform:
  - `security` - macOS Keychain CLI
  - `secret-tool` - Linux Secret Service CLI
  - `pass` - Unix password manager CLI
  - `reg`/`powershell` - Windows Registry CLI
- Called by: Credential store implementations
- Fallback: File store if no external command available

---

*Integration audit: 2026-05-03*
