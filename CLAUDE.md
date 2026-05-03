<!-- GSD:project-start source:PROJECT.md -->
## Project

**burrow**

`burrow` is a public, open-source command-line tool for the Bunny.net platform, written in Go. It gives developers and operators a fast, scriptable, well-distributed way to interact with the entire Bunny.net REST API — from generic ad-hoc calls to typed, contract-driven endpoint invocation — without writing curl/Postman boilerplate or leaking API keys into shell history.

**Core Value:** **A trustworthy, scriptable Bunny.net CLI that anyone can install in one command and use safely in CI.** If the binary is hard to install, leaks credentials, hangs on bad responses, or returns ad-hoc text instead of structured output, the project has failed.

### Constraints

- **Tech stack:** Go 1.21+, standard library only at runtime (current invariant). Build/release tooling can use third-party tools (goreleaser, golangci-lint).
- **Cross-platform:** Must run on linux, macOS, and Windows. Conditional compilation already used for credential stores; preserve that pattern.
- **Security:** API keys must never appear on disk in plaintext when an OS-native store is available; never logged; never sent over plaintext HTTP.
- **No telemetry:** Zero phone-home behavior, ever.
- **Backwards compatibility:** Once v1 ships under a semver tag, breaking changes require a major-version bump.
- **Bus factor:** Single-maintainer project today. Architecture and docs must keep contributor onboarding cheap.
<!-- GSD:project-end -->

<!-- GSD:stack-start source:codebase/STACK.md -->
## Technology Stack

## Languages
- Go 1.21+ - CLI application, primary language for the entire codebase
## Runtime
- Go 1.21+ runtime
- Standard Go toolchain (`go build`, `go test`)
- Makefile for build automation
- Go modules (module name: `github.com/sandwich/burrow`)
- No external dependencies (Go standard library only)
- `.gocache/` directory contains download cache
## Frameworks
- Custom `cli` package (`internal/cli/`) - minimal flag-based argument parsing using Go's `flag` package
- Go `testing` package (standard library)
- Table-driven test pattern
- Mock HTTP server approach for integration testing
- Config: Run with `go test ./...`
- Make for build orchestration (`Makefile`)
- Git-based version injection via ldflags (`-X main.version`, `-X main.commit`, `-X main.date`)
## Key Dependencies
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
- `BUNNY_API_KEY` - Bunny.net API authentication key (optional, prompts if not set)
- `BURROW_CONFIG_DIR` - Override config directory location (defaults to `$HOME/.config/burrow` on Linux/macOS)
- `BURROW_CREDENTIAL_STORE` - Force specific credential store: `keychain|secret-tool|pass|registry|file`
- `BURROW_BASE_URL` - Bunny.net API base URL (default: `https://api.bunny.net`)
- `BURROW_LLM_ANALYZER` - Path to external analyzer executable (optional, heuristic analyzer included)
- Location: `$BURROW_CONFIG_DIR/config.json` (typically `~/.config/burrow/config.json`)
- Format: JSON
- Contents: `{"base_url": "https://..."}` (base_url is optional)
- Read/write handled by `internal/config/Manager`
## Platform Requirements
- Go 1.21+ installed
- UNIX-like shell (bash/zsh) for Makefile (Windows support via WSL or PowerShell)
- GNU `make`
- Git (for version injection)
- Go 1.21+ runtime to build from source
- Cross-platform support: Linux, macOS, Windows
- Credential store requirements vary by platform:
## Build Configuration
- `make build` - Compile binary to `bin/burrow` with version info
- `make test` - Run full test suite (`go test ./...`)
- `make coverage` - Generate coverage report
- `make install` - Install to `$GOBIN` / `$GOPATH/bin`
- VERSION: Can override (default: `dev`)
- COMMIT: Git short hash auto-extracted
- DATE: ISO 8601 UTC timestamp
- Example: `make build VERSION=v1.0.0`
## Code Organization
- `cmd/burrow/main.go` - Main CLI binary
- `burrow` - Primary CLI tool
- `burrow-analyzer` - Optional heuristic analyzer executable (referenced by `BURROW_LLM_ANALYZER`)
- `internal/bunny/` - Bunny.net HTTP API client
- `internal/cli/` - CLI runner and command framework
- `internal/config/` - Configuration file management
- `internal/credentials/` - Multi-platform credential storage
- `internal/contracts/` - API contract data model and I/O
- `internal/scrape/` - Endpoint extraction from HTML/XML
- `internal/openapi/` - OpenAPI/Swagger spec parsing
- `internal/burrow/` - Command implementations (auth, api, contracts, endpoints, scrape, doctor, config)
<!-- GSD:stack-end -->

<!-- GSD:conventions-start source:CONVENTIONS.md -->
## Conventions

## Naming Patterns
- Test files: `*_test.go` suffix (e.g., `client_test.go`, `config_cmd_test.go`)
- Package structures follow domain: `internal/bunny`, `internal/credentials`, `internal/burrow` (core CLI logic)
- Underscores used to separate concerns in files: `api_cmd.go`, `contracts_cmd.go`, `http_mock_test.go`
- Receivers use concise variable names: `(c *Client)`, `(m Manager)`, `(s FileStore)`
- Constructor functions: `NewClient()`, `NewApp()`, etc. Return the struct type or error tuple
- Helper functions in test files: `newResponse()`, `roundTripperFunc()` (lowercase for unexported)
- Interface implementations are implicit (no explicit "implements" declarations)
- Short variable names for local scope: `err`, `got`, `want`, `found`, `ok`
- Abbreviations used: `ctx` (context), `m` (map/manager), `s` (store), `c` (client)
- Error variables: `err` (singular), prefixed with context when returned: `fmt.Errorf("Load: %w", err)`
- Single-letter receivers common in methods
- Structs for configuration/state: `Config{}`, `Contract{}`, `Endpoint{}`
- Interfaces for abstraction: `Store`, `Doer` (verb-based)
- JSON struct tags: snake_case for JSON keys: `json:"base_url,omitempty"`, `json:"updated_at,omitempty"`
- Unexported internal types: `appDeps`, `memStore`, `roundTripperFunc`
## Code Style
- gofmt enforced by CI (`.github/workflows/ci.yml` runs `gofmt -l .` check)
- Standard Go formatting: 1 tab indentation (Go convention)
- No explicit formatter config needed — gofmt is the standard
- CI only enforces gofmt; no `.golangci.yml` or other linter config present
- No strict style requirements beyond Go's built-in formatting
## Import Organization
- No aliases used; full module path `github.com/sandwich/burrow/internal/...` consistently used
- Internal packages imported by full path
## Error Handling
- Sentinel errors used for specific conditions: `var ErrNotFound = errors.New("credential not found")` in `internal/credentials/credentials.go`
- Errors checked with `errors.Is()` for sentinel errors, type assertion for custom error types
- Error wrapping with `fmt.Errorf("context: %w", err)` to add context
- Custom error type for exit codes: `ExitCodeError` in `internal/cli/cli.go` with `Unwrap()` method
- Validation errors return early with descriptive messages
- HTTP errors captured via custom types in tests: `roundTripperFunc` allows request/response inspection
## Logging
- No structured logging; uses simple `fmt.Fprintf()` for output
- App struct has `Out`, `Err`, `In` fields for I/O redirection (testable design)
- Error output to `a.Err`, success output to `a.Out`
- Underscore ignores on `fmt.Fprintf` calls (idiomatic Go pattern for discarding return values)
## Comments
- Minimal use; code is self-documenting
- Comments explain WHY, not WHAT
- Package-level comments rare; only on `package main` or exported types with non-obvious purpose
- No JSDoc/godoc comments observed in test files or simple implementations
## Function Design
- Receiver pattern preferred over static functions for state management
- Context (`ctx`) always first parameter when needed
- Interfaces used for dependency injection: `Doer`, `Store`, `Runner`
- Error as last return value: `(value, error)` or `(value1, value2, error)` tuples
- Boolean to indicate success/presence: `(value, ok bool)` in lookup patterns
- Explicit nil returns for errors (Go convention): `return nil, err`
## Module Design
- Unexported types for internal use: `appDeps`, `memStore` (lowercase)
- Exported constructors and interface implementations
- Constants exported when needed: `ExitOK`, `ExitError`, `ExitUsage` in `internal/cli/cli.go`
- No barrel files (index.go or __init__.go patterns) used
- Each file is standalone or pairs with test file
- Domains mirror file structure: `internal/bunny` for Bunny.net client, `internal/cli` for CLI framework
- Shared utilities in `internal/executil`, `internal/scrape`, etc.
<!-- GSD:conventions-end -->

<!-- GSD:architecture-start source:ARCHITECTURE.md -->
## Architecture

## Pattern Overview
- Single entry point dispatches to command handlers via a custom CLI framework
- Credentials and configuration are abstracted and pluggable (supports multiple credential stores)
- Contract and endpoint definitions are JSON-persisted domain models
- Scraping and analysis pipeline supports optional LLM-assisted endpoint extraction
- HTTP client wraps the Bunny.net API with header management and URL resolution
## Layers
- Purpose: Route user input to domain operations and format output
- Location: `cmd/burrow/main.go`, `cmd/burrow-analyzer/main.go`
- Contains: Simple bootstrap that instantiates App and delegates to burrow.NewApp()
- Depends on: `internal/burrow` for the app orchestrator
- Used by: User invocation via shell
- Purpose: Parse command-line arguments, manage subcommand trees, format help/error output
- Location: `internal/cli/cli.go`
- Contains: Command/Runner structs, flag parsing, exit code handling
- Depends on: Standard library only
- Used by: All command implementations; called by App.Run()
- Pattern: Flag parsing with custom interspersed flag support (allows flags after positional args)
- Purpose: Initialize dependencies, construct command tree, coordinate CLI framework
- Location: `internal/burrow/app.go`, `internal/burrow/commands.go`
- Contains: App struct (injectable OS/HTTP/time/Env), command constructors (authCommand, apiCommand, etc.)
- Depends on: cli, config, credentials, bunny, contracts, scrape, openapi
- Used by: Entry point; delegates to command handlers
- Pattern: Dependency injection via appDeps struct; command handlers access App and appDeps
- Purpose: Implement specific user workflows (auth, contracts, scraping, endpoints, API calls)
- Location: `internal/burrow/*_cmd.go`
- Contains: Command closures with flag definitions and business logic
- Depends on: cli, config, credentials, bunny, contracts, scrape, openapi, executil
- Used by: CLI framework via App.Run()
- Pattern: Closure over (a *App, deps appDeps) captures shared dependencies
- Purpose: Represent contracts, endpoints, configuration, credentials as structured data with persistence
- Locations:
- Depends on: Standard library only
- Used by: Command handlers; analyzers
- Pattern: JSON marshaling with atomic writes (temp file → rename)
- Purpose: Encapsulate Bunny.net API HTTP interaction (URL resolution, auth headers)
- Location: `internal/bunny/client.go`
- Contains: Client struct (BaseURL, AccessKey, HTTP Doer); NewRequest() method
- Depends on: Standard library (net/http, net/url)
- Used by: api_cmd, endpoints_cmd (when calling endpoints)
- Pattern: Adapter pattern over http.Client; separates Bunny API concerns from CLI
- Purpose: Resolve API keys from environment or secure OS stores with pluggable backends
- Location: `internal/credentials/*_store.go`
- Contains:
- Depends on: executil for CLI tools; conditional compilation for Windows
- Used by: credentials.Manager; app initialization
- Pattern: Strategy pattern with OS-specific implementations
- Purpose: Reusable helpers for cross-cutting concerns
- Locations:
- Depends on: Standard library
- Used by: Command handlers for specialized operations
## Data Flow
## State Management
- Credentials: Stored in OS credential store or plaintext file (`BURROW_CREDENTIAL_STORE` env var selects backend)
- Configuration: JSON at `~/.config/burrow/config.json` (or `BURROW_CONFIG_DIR`)
- Contracts: JSON at `contracts/contract.json` or custom path
- Scrape Queue: JSON at `~/.config/burrow/scrape-queue.json`
- App struct holds BuildInfo, injected io.Writer/Reader/Env/Exec/HTTP
- appDeps holds initialized Config Manager, Credentials Manager, HTTP Client
- Commands access state via closure over (a *App, deps appDeps)
- No global state; all state is explicit and testable
## Key Abstractions
- Purpose: Machine-readable definition of API endpoints (method, path, base_url, description)
- Examples: `internal/contracts/contracts.go`
- Pattern: Value type with validation; UpsertEndpoints() for atomic merges
- Persistence: JSON with atomic writes (write to temp, rename to target)
- Purpose: Abstract platform-specific secure credential storage
- Examples: `internal/credentials/*_store.go`
- Pattern: Strategy interface (Get/Set/Delete) with SelectStore() factory
- Platform Support: macOS Keychain, Linux freedesktop/secret-tool, Windows Registry, fallback plaintext
- Purpose: Represent a command with flags, subcommands, and execution handler
- Examples: `internal/cli/cli.go`
- Pattern: Struct with Name, Aliases, Summary, Flags func, Run func, Subcommands slice
- Traversal: Runner.runCommand() recursively handles subcommand trees
- Purpose: Encapsulate Bunny.net API specifics
- Examples: `internal/bunny/client.go`
- Pattern: NewRequest() builds http.Request with AccessKey header; Does not execute (caller owns http.Client.Do)
- Purpose: Persistent job queue for async endpoint discovery
- Examples: `internal/scrape/queue.go`
- Pattern: Job struct with ID (timestamp + random), Status (pending/running/done/failed), attempts, snapshot path
- No background runner; execution is imperative via `burrow scrape run`
## Entry Points
- Location: `cmd/burrow/main.go`
- Triggers: User executes `burrow` command
- Responsibilities:
- Location: `cmd/burrow-analyzer/main.go`
- Triggers: `BURROW_LLM_ANALYZER` subprocess invocation during `burrow scrape run`
- Responsibilities:
## Error Handling
- `cli.ExitCodeError{Code: cli.ExitUsage, Err: error}` for usage violations (exit 2)
- `cli.ExitCodeError{Code: cli.ExitError, Err: error}` for runtime errors (exit 1)
- `cli.ExitOK` (exit 0) for successful operations
- Command handlers return bare errors; CLI framework calls handleError() to format and exit
- Unwrap() support allows middleware to inspect nested errors
- Missing API key: credentials.ResolveAPIKey() returns ErrNotFound
- Invalid contract: contracts.Validate() returns detailed field/index errors
- Invalid credentials store selection: credentials.SelectStore() falls back to file store
- HTTP failures: Wrapped with context (parse URL, read response body, etc.)
## Cross-Cutting Concerns
- Contracts: contracts.Validate() checks version, HTTP methods, URL formats, duplicates
- Endpoints: Regex pattern in scrape.ExtractEndpoints() sanitizes path (trim punctuation, query strings)
- OpenAPI: openapi.ExtractEndpoints() validates HTTP methods, parses JSON spec
- Credential resolution: credentials.Manager.ResolveAPIKey() checks env first, then store
- API headers: bunny.Client.NewRequest() sets AccessKey header if key is non-empty
- Optional: --no-auth flag on api/endpoints calls skips header injection
<!-- GSD:architecture-end -->

<!-- GSD:workflow-start source:GSD defaults -->
## GSD Workflow Enforcement

Before using Edit, Write, or other file-changing tools, start work through a GSD command so planning artifacts and execution context stay in sync.

Use these entry points:
- `/gsd:quick` for small fixes, doc updates, and ad-hoc tasks
- `/gsd:debug` for investigation and bug fixing
- `/gsd:execute-phase` for planned phase work

Do not make direct repo edits outside a GSD workflow unless the user explicitly asks to bypass it.
<!-- GSD:workflow-end -->



<!-- GSD:profile-start -->
## Developer Profile

> Profile not yet configured. Run `/gsd:profile-user` to generate your developer profile.
> This section is managed by `generate-claude-profile` -- do not edit manually.
<!-- GSD:profile-end -->
