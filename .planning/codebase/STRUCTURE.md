# Codebase Structure

**Analysis Date:** 2026-05-03

## Directory Layout

```
/home/sandwich/Develop/burrow/
├── cmd/                        # Entry points (binaries)
│   ├── burrow/                 # Main CLI binary
│   │   └── main.go             # Bootstrap: App.Run() with BuildInfo
│   └── burrow-analyzer/        # Optional LLM-assisted analyzer
│       └── main.go             # Reads analyzerInput from stdin, outputs contract
├── internal/                   # Core application logic (not importable by external packages)
│   ├── burrow/                 # Application orchestration and command handlers
│   │   ├── app.go              # App struct, dependency injection, command tree
│   │   ├── commands.go         # authCommand definition and auth-related helpers
│   │   ├── api_cmd.go          # Generic HTTP API caller
│   │   ├── config_cmd.go       # Configuration management (base_url)
│   │   ├── contracts_cmd.go    # Load, validate, sync, import contracts
│   │   ├── endpoints_cmd.go    # List, filter, resolve endpoints; call via contract
│   │   ├── scrape_cmd.go       # Scrape queue management and job execution
│   │   ├── doctor_cmd.go       # Diagnostics and connectivity checks
│   │   ├── *_test.go           # Integration/unit tests for commands
│   │   └── http_mock_test.go   # Mock HTTP client for testing
│   ├── cli/                    # CLI framework (command routing, flag parsing)
│   │   ├── cli.go              # Runner, Command, ExitCodeError, flag parsing logic
│   │   └── cli_test.go         # CLI framework tests
│   ├── config/                 # Configuration persistence
│   │   ├── config.go           # Config struct, Load/Save, default base_url
│   │   └── config_test.go      # Config manager tests
│   ├── contracts/              # API endpoint contract definitions and models
│   │   ├── contracts.go        # Contract, Endpoint, Source; Validate, UpsertEndpoints
│   │   └── contracts_test.go   # Contract validation and merge tests
│   ├── credentials/            # Secure credential storage (platform abstraction)
│   │   ├── credentials.go      # Manager interface, ResolveAPIKey, SetAPIKey
│   │   ├── select.go           # SelectStore factory (OS-specific)
│   │   ├── keychain_store.go   # macOS Keychain backend
│   │   ├── secret_tool_store.go # Linux freedesktop/secret-tool backend
│   │   ├── pass_store.go       # pass (password-store) backend
│   │   ├── registry_store.go   # Windows Registry backend (encrypted via DPAPI)
│   │   ├── file_store.go       # Plaintext fallback (for testing/headless)
│   │   ├── *_test.go           # Store implementation tests
│   │   └── select_test.go      # SelectStore tests
│   ├── bunny/                  # Bunny.net HTTP API client wrapper
│   │   ├── client.go           # Client struct, NewRequest (with AccessKey header)
│   │   └── client_test.go      # Client tests
│   ├── scrape/                 # Endpoint discovery and scraping queue
│   │   ├── extract.go          # ExtractEndpoints: HTML regex-based parsing
│   │   ├── queue.go            # Queue, Job, Status; load/save persistence
│   │   ├── extract_test.go     # Extraction tests
│   │   └── queue_test.go       # Queue/Job tests
│   ├── openapi/                # OpenAPI/Swagger spec parsing
│   │   ├── openapi.go          # ExtractEndpoints: JSON spec parser
│   │   └── openapi_test.go     # OpenAPI extraction tests
│   ├── executil/               # OS execution abstraction
│   │   └── runner.go           # Runner interface, OSRunner (exec.Cmd wrapper)
│   └── readme/                 # README-related utilities
│       └── ssr.go              # Server-side template rendering (minimal)
├── contracts/                  # Contract data directory
│   └── contract.json           # Persisted API endpoint definitions
├── go.mod                      # Go module definition (github.com/sandwich/burrow)
├── Makefile                    # Build targets (build, test, coverage, install)
├── README.md                   # User documentation
└── .planning/
    └── codebase/
        ├── ARCHITECTURE.md     # This document (patterns, layers, data flow)
        └── STRUCTURE.md        # This document (file organization, adding new code)
```

## Directory Purposes

**cmd/**
- Purpose: Entry point binaries; minimal bootstrapping
- Contains: main() functions only; each binary gets a subdirectory
- Key files: `cmd/burrow/main.go` (primary CLI), `cmd/burrow-analyzer/main.go` (optional helper)

**internal/**
- Purpose: Private application code not exported outside this module
- Contains: All business logic, CLI implementation, data models
- Pattern: Go convention; packages under internal/ are not importable by external code

**internal/burrow/**
- Purpose: Application orchestration, command routing, and command implementations
- Contains: App struct (orchestrator), command handler closures, dependency initialization
- Key files: `app.go` (App.Run, initDeps), `commands.go` (authCommand), `*_cmd.go` (command implementations)

**internal/cli/**
- Purpose: Reusable CLI framework (command tree, flag parsing, help/error formatting)
- Contains: Runner struct, Command tree traversal, custom flag parser with interspersed support
- Key files: `cli.go` (all CLI logic; ~360 lines)
- Note: Standalone framework; could be extracted to separate package/module

**internal/config/**
- Purpose: Configuration file management and defaults
- Contains: Config struct (BaseURL), Manager with Load/Save, default resolution
- Key files: `config.go` (~75 lines; minimal)

**internal/contracts/**
- Purpose: API contract (endpoint) model and persistence
- Contains: Contract/Endpoint/Source types, validation, UpsertEndpoints merge logic
- Key files: `contracts.go` (~200 lines; core domain model)

**internal/credentials/**
- Purpose: Platform-abstracted secure credential storage
- Contains: Store interface, Manager, platform-specific implementations (keychain, secret-tool, pass, registry, file)
- Key files:
  - `credentials.go` (Manager interface)
  - `select.go` (factory function)
  - Per-platform stores (keychain_store.go, secret_tool_store.go, etc.)

**internal/bunny/**
- Purpose: Bunny.net HTTP API client abstraction
- Contains: Client struct, NewRequest() method (builds http.Request with AccessKey header)
- Key files: `client.go` (~75 lines; minimal adapter)

**internal/scrape/**
- Purpose: Endpoint discovery via HTML scraping and job queue persistence
- Contains: Queue/Job types, scrape.ExtractEndpoints (regex), load/save logic
- Key files:
  - `queue.go` (Job struct with status, persistence)
  - `extract.go` (regex-based endpoint extraction)

**internal/openapi/**
- Purpose: Parse OpenAPI/Swagger specs into endpoint definitions
- Contains: Spec parser, ExtractEndpoints function
- Key files: `openapi.go` (~140 lines; supports both OpenAPI 3.0 and Swagger 2.0)

**internal/executil/**
- Purpose: Execution abstraction for external tools
- Contains: Runner interface (LookPath, Run), OSRunner implementation
- Key files: `runner.go` (~30 lines; minimal)
- Used by: credentials secret-tool/pass stores, prompt secret input via stty

**internal/readme/**
- Purpose: README rendering (minimal, not heavily used)
- Contains: SSR stub
- Key files: `ssr.go` (placeholder)

**contracts/**
- Purpose: Persisted API endpoint contract data
- Contains: contract.json (starts empty; populated by `burrow contracts sync/import`)
- Note: Not committed to git; generated/synchronized locally

## Key File Locations

**Entry Points:**
- `cmd/burrow/main.go`: Single entry point; creates App, calls Run(ctx, args)
- `cmd/burrow-analyzer/main.go`: Optional subprocess for LLM-assisted analysis

**Configuration & Persistence:**
- `internal/config/config.go`: Config type and Manager
- `internal/contracts/contracts.go`: Contract/Endpoint types, validation, upsert
- `internal/scrape/queue.go`: Job queue persistence
- `internal/credentials/credentials.go`: API key resolution

**Command Implementations:**
- `internal/burrow/app.go`: App struct, dependency injection, command tree
- `internal/burrow/*_cmd.go`: Individual command handlers (api_cmd, config_cmd, contracts_cmd, endpoints_cmd, scrape_cmd, doctor_cmd, auth_cmd)

**Platform Abstraction:**
- `internal/credentials/*_store.go`: Platform-specific credential stores (keychain, secret-tool, pass, registry, file)
- `internal/executil/runner.go`: OS execution wrapper

**API Parsing & Extraction:**
- `internal/scrape/extract.go`: HTML regex extraction
- `internal/openapi/openapi.go`: OpenAPI/Swagger parsing
- `internal/bunny/client.go`: Bunny.net HTTP client

**Testing:**
- `internal/burrow/*_test.go`: Integration tests for commands
- `internal/burrow/http_mock_test.go`: Mock HTTP client
- `internal/cli/cli_test.go`: CLI framework tests
- `internal/*/test*.go`: Unit tests (22 test files total)

## Naming Conventions

**Files:**
- Command handlers: `{domain}_cmd.go` (e.g., `api_cmd.go`, `contracts_cmd.go`)
- Command tests: `{domain}_cmd_test.go` or `{domain}_{feature}_test.go` (e.g., `contracts_sync_test.go`)
- Mock/helper tests: `{purpose}_mock_test.go` (e.g., `http_mock_test.go`)
- Store implementations: `{platform}_store.go` (e.g., `keychain_store.go`, `registry_store.go`)

**Directories:**
- Internal packages: lowercase, no underscores (Go convention)
- Entry point binaries: hyphenated (burrow, burrow-analyzer)
- Data directories: lowercase (contracts)

**Type Names:**
- Public types: PascalCase (App, Command, Contract, Endpoint, Client, Manager, Store)
- Interfaces: PascalCase (Runner, Store, Doer)
- Error types: Typically wrapped in ExitCodeError or returned as bare error
- Constants: UPPER_CASE with package prefix if public (ExitOK, ExitUsage, ExitError)

**Functions & Methods:**
- Constructors: NewType (NewApp, NewClient, NewRequest, NewJob)
- Query methods: Query or GetQuery (ResolveAPIKey, LoadConfig)
- Mutation methods: SetQuery or Action (SetAPIKey, DeleteAPIKey, UpsertEndpoints, UpsertSource)
- Helpers: lowercase, descriptive (filterEndpoints, promptSecret, buildRequestBody)

## Where to Add New Code

**New Feature (e.g., new CLI command):**
1. Create `internal/burrow/{domain}_cmd.go` with command handler function
2. Import command into `internal/burrow/app.go`, add to r.Commands slice in App.Run()
3. Implement flag struct fields, command definition, Run closure
4. Add integration test: `internal/burrow/{domain}_cmd_test.go`
5. Test with `make test` or `go test ./...`

**New Data Model:**
1. Create new file in relevant domain package (e.g., `internal/contracts/new_model.go`)
2. Define struct, add Validate() method if needed
3. Add Load/Save functions for persistence (follow pattern in contracts.go or config.go)
4. Add tests: `internal/{domain}/{model}_test.go`

**New Credential Store Backend:**
1. Create `internal/credentials/{platform}_store.go`
2. Implement Store interface (Get, Set, Delete, Name)
3. Update `internal/credentials/select.go` to detect and select your store
4. Add tests: `internal/credentials/{platform}_store_test.go`
5. Update README.md with setup instructions

**Utility/Helper:**
1. Determine appropriate package:
   - Cross-cutting: Create new package under internal/ (e.g., `internal/newutil/`)
   - Command-specific: Add to relevant command file
   - Reusable in multiple domains: Create new domain package
2. Write public function with clear name (e.g., ParseXML, ExtractData)
3. Add tests in same package

**Testing:**
- Unit tests: Colocate with source file, name `*_test.go`
- Integration tests: In same file as command (e.g., api_cmd_test.go)
- Mock/fixtures: `*_mock_test.go` or use table-driven tests in test file

## Special Directories

**contracts/:**
- Purpose: Stores persisted contract.json
- Generated: Yes, via `burrow contracts sync/import`
- Committed: No, local-only (not in .gitignore by default; may be user-specific)

**go.mod:**
- Purpose: Go module manifest (no external dependencies as of analysis)
- Committed: Yes
- Key constraint: go 1.21+

**.planning/codebase/:**
- Purpose: GSD agent-generated architecture documentation
- Generated: Yes, by mapper agent
- Committed: Yes (reference documents for future agents)

## Import Organization

**Import Order (observe current style):**
1. Standard library (context, os, encoding/json, net/http, etc.)
2. Internal packages (github.com/sandwich/burrow/internal/...)
3. Third-party packages (if any; currently none)

**Import Paths:**
- Always use `github.com/sandwich/burrow/internal/{package}`
- Example: `import "github.com/sandwich/burrow/internal/cli"`

**No Path Aliases:**
- No alias imports observed (standard Go style)
- Avoid `import foo "long/path"` unless necessary for conflict resolution

## Build Output

**Output Directory:**
- Binary: `bin/burrow` (built by `make build`)
- Install target: `$GOBIN/burrow` or `$GOPATH/bin/burrow` (via `make install`)

**Flags Injected:**
- `-X main.version={VERSION}` (defaults to "dev")
- `-X main.commit={GIT_COMMIT}` (short hash or "none")
- `-X main.date={BUILD_DATE}` (ISO 8601 UTC)

---

*Structure analysis: 2026-05-03*
