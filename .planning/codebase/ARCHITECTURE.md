# Architecture

**Analysis Date:** 2026-05-03

## Pattern Overview

**Overall:** Modular CLI application with clear separation of concerns between command routing, domain logic (Bunny.net API interaction), configuration/credential management, and contract/endpoint data models.

**Key Characteristics:**
- Single entry point dispatches to command handlers via a custom CLI framework
- Credentials and configuration are abstracted and pluggable (supports multiple credential stores)
- Contract and endpoint definitions are JSON-persisted domain models
- Scraping and analysis pipeline supports optional LLM-assisted endpoint extraction
- HTTP client wraps the Bunny.net API with header management and URL resolution

## Layers

**Entry Point (Commands):**
- Purpose: Route user input to domain operations and format output
- Location: `cmd/burrow/main.go`, `cmd/burrow-analyzer/main.go`
- Contains: Simple bootstrap that instantiates App and delegates to burrow.NewApp()
- Depends on: `internal/burrow` for the app orchestrator
- Used by: User invocation via shell

**CLI Framework (Meta-layer):**
- Purpose: Parse command-line arguments, manage subcommand trees, format help/error output
- Location: `internal/cli/cli.go`
- Contains: Command/Runner structs, flag parsing, exit code handling
- Depends on: Standard library only
- Used by: All command implementations; called by App.Run()
- Pattern: Flag parsing with custom interspersed flag support (allows flags after positional args)

**Application Layer (Orchestrator):**
- Purpose: Initialize dependencies, construct command tree, coordinate CLI framework
- Location: `internal/burrow/app.go`, `internal/burrow/commands.go`
- Contains: App struct (injectable OS/HTTP/time/Env), command constructors (authCommand, apiCommand, etc.)
- Depends on: cli, config, credentials, bunny, contracts, scrape, openapi
- Used by: Entry point; delegates to command handlers
- Pattern: Dependency injection via appDeps struct; command handlers access App and appDeps

**Command Handlers (Domain Operations):**
- Purpose: Implement specific user workflows (auth, contracts, scraping, endpoints, API calls)
- Location: `internal/burrow/*_cmd.go`
- Contains: Command closures with flag definitions and business logic
  - `api_cmd.go`: Generic HTTP API calls to Bunny.net
  - `contracts_cmd.go`: Load, validate, sync, import endpoints
  - `endpoints_cmd.go`: List, filter, resolve, and call endpoints from contract
  - `scrape_cmd.go`: Enqueue, run, process scrape jobs; integrate with optional LLM analyzer
  - `config_cmd.go`: Get/set configuration (base_url)
  - `doctor_cmd.go`: Diagnostic checks (auth status, config, connectivity)
  - `auth_cmd.go`: Store/retrieve API credentials securely
- Depends on: cli, config, credentials, bunny, contracts, scrape, openapi, executil
- Used by: CLI framework via App.Run()
- Pattern: Closure over (a *App, deps appDeps) captures shared dependencies

**Data Model / Domain Types:**
- Purpose: Represent contracts, endpoints, configuration, credentials as structured data with persistence
- Locations:
  - `internal/contracts/contracts.go`: Contract, Endpoint, Source; validation and upsert logic
  - `internal/config/config.go`: Config struct; load/save from JSON
  - `internal/credentials/credentials.go`: Manager interface with platform abstraction
  - `internal/scrape/queue.go`: Queue, Job, Status; scrape job persistence
- Depends on: Standard library only
- Used by: Command handlers; analyzers
- Pattern: JSON marshaling with atomic writes (temp file → rename)

**HTTP Client / API Abstraction:**
- Purpose: Encapsulate Bunny.net API HTTP interaction (URL resolution, auth headers)
- Location: `internal/bunny/client.go`
- Contains: Client struct (BaseURL, AccessKey, HTTP Doer); NewRequest() method
- Depends on: Standard library (net/http, net/url)
- Used by: api_cmd, endpoints_cmd (when calling endpoints)
- Pattern: Adapter pattern over http.Client; separates Bunny API concerns from CLI

**Credential Storage (Platform Abstraction):**
- Purpose: Resolve API keys from environment or secure OS stores with pluggable backends
- Location: `internal/credentials/*_store.go`
- Contains:
  - Store interface (Get, Set, Delete, Name)
  - Implementations: keychain_store.go (macOS), secret_tool_store.go (systemd/freedesktop), pass_store.go, registry_store.go (Windows), file_store.go (plaintext fallback)
  - SelectStore() function chooses appropriate backend
- Depends on: executil for CLI tools; conditional compilation for Windows
- Used by: credentials.Manager; app initialization
- Pattern: Strategy pattern with OS-specific implementations

**Utilities / Support:**
- Purpose: Reusable helpers for cross-cutting concerns
- Locations:
  - `internal/executil/runner.go`: Execution abstraction (LookPath, Run) for external tools
  - `internal/scrape/extract.go`: Regex-based endpoint extraction from HTML
  - `internal/openapi/openapi.go`: OpenAPI/Swagger spec parsing to endpoints
  - `internal/readme/ssr.go`: Server-side template rendering (referenced but minimal)
- Depends on: Standard library
- Used by: Command handlers for specialized operations

## Data Flow

**Authentication Flow:**

1. User: `burrow auth login [--key KEY|--stdin|--env]`
2. authCommand reads key from arg/stdin/env/tty prompt
3. credentials.Manager.SetAPIKey() delegates to selected Store.Set()
4. Store (keychain/secret-tool/pass/registry/file) persists securely
5. Confirmation printed

**Configuration Flow:**

1. User: `burrow config set --base-url <url>`
2. configCommand reads existing config via config.Manager.Load()
3. Modifies Config.BaseURL
4. Saves via config.Manager.Save()
5. User: `burrow api GET /path` uses resolved base URL (flag > env > config default)

**Contract Sync Flow:**

1. User: `burrow contracts sync`
2. contractsCommand fetches Bunny docs index via HTTP
3. Parses HTML, extracts endpoints via scrape.ExtractEndpoints()
4. Calls contracts.Load() to read existing contract
5. Calls Contract.UpsertEndpoints() to merge (adds new, preserves existing metadata)
6. Optionally calls optional LLM analyzer via BURROW_LLM_ANALYZER subprocess if set
7. Saves merged contract via contracts.Save()

**Scrape Job Execution Flow:**

1. User: `burrow scrape enqueue --url <docs-url>`
2. scrapeCommand loads queue via scrape.Load()
3. Creates Job with unique ID, pending status
4. Saves queue
5. User: `burrow scrape run`
6. Loads pending jobs, fetches HTML for each via HTTP
7. Calls scrape.ExtractEndpoints() or openapi.ExtractEndpoints()
8. Passes to optional LLM analyzer (stdin: analyzerInput JSON, stdout: updated contract)
9. Saves job snapshot, updates job status (done/failed)
10. Merges into contract

**API Call Flow:**

1. User: `burrow api GET /path [--json body|--file path|--stdin]`
2. apiCommand resolves base URL, API key
3. Builds request body and headers
4. Creates bunny.Client via NewClient()
5. Calls Client.NewRequest() to construct http.Request with auth headers
6. Executes via http.Client.Do()
7. Formats response (plain or pretty-printed JSON)
8. Writes to stdout/file

**Endpoint Resolution Flow:**

1. User: `burrow endpoints call GET /path/{id} --param id=123`
2. endpointsCommand loads contract, filters endpoints
3. Finds matching endpoint definition
4. Interpolates path parameters into endpoint.Path
5. Optionally resolves endpoint.BaseURL (Bunny API may use different base URLs per service)
6. Calls endpoint via bunny.Client similar to api_cmd

## State Management

**Persistent State:**
- Credentials: Stored in OS credential store or plaintext file (`BURROW_CREDENTIAL_STORE` env var selects backend)
- Configuration: JSON at `~/.config/burrow/config.json` (or `BURROW_CONFIG_DIR`)
- Contracts: JSON at `contracts/contract.json` or custom path
- Scrape Queue: JSON at `~/.config/burrow/scrape-queue.json`

**Runtime State:**
- App struct holds BuildInfo, injected io.Writer/Reader/Env/Exec/HTTP
- appDeps holds initialized Config Manager, Credentials Manager, HTTP Client
- Commands access state via closure over (a *App, deps appDeps)
- No global state; all state is explicit and testable

## Key Abstractions

**Contract:**
- Purpose: Machine-readable definition of API endpoints (method, path, base_url, description)
- Examples: `internal/contracts/contracts.go`
- Pattern: Value type with validation; UpsertEndpoints() for atomic merges
- Persistence: JSON with atomic writes (write to temp, rename to target)

**Credential Store:**
- Purpose: Abstract platform-specific secure credential storage
- Examples: `internal/credentials/*_store.go`
- Pattern: Strategy interface (Get/Set/Delete) with SelectStore() factory
- Platform Support: macOS Keychain, Linux freedesktop/secret-tool, Windows Registry, fallback plaintext

**CLI Command:**
- Purpose: Represent a command with flags, subcommands, and execution handler
- Examples: `internal/cli/cli.go`
- Pattern: Struct with Name, Aliases, Summary, Flags func, Run func, Subcommands slice
- Traversal: Runner.runCommand() recursively handles subcommand trees

**HTTP Client Abstraction:**
- Purpose: Encapsulate Bunny.net API specifics
- Examples: `internal/bunny/client.go`
- Pattern: NewRequest() builds http.Request with AccessKey header; Does not execute (caller owns http.Client.Do)

**Scrape Queue:**
- Purpose: Persistent job queue for async endpoint discovery
- Examples: `internal/scrape/queue.go`
- Pattern: Job struct with ID (timestamp + random), Status (pending/running/done/failed), attempts, snapshot path
- No background runner; execution is imperative via `burrow scrape run`

## Entry Points

**Main CLI:**
- Location: `cmd/burrow/main.go`
- Triggers: User executes `burrow` command
- Responsibilities:
  - Create App with injected BuildInfo
  - Call App.Run(ctx, os.Args[1:])
  - Exit with code returned by runner

**Analyzer (Optional):**
- Location: `cmd/burrow-analyzer/main.go`
- Triggers: `BURROW_LLM_ANALYZER` subprocess invocation during `burrow scrape run`
- Responsibilities:
  - Read JSON from stdin (analyzerInput: url, html, contract)
  - Extract endpoints via scrape.ExtractEndpoints()
  - Merge into contract via Contract.UpsertEndpoints()
  - Write updated contract JSON to stdout
  - Reference implementation: heuristic (no LLM); custom implementations can integrate AI models

## Error Handling

**Strategy:** Errors propagate via error return values; CLI framework wraps into ExitCodeError with specific exit codes

**Patterns:**
- `cli.ExitCodeError{Code: cli.ExitUsage, Err: error}` for usage violations (exit 2)
- `cli.ExitCodeError{Code: cli.ExitError, Err: error}` for runtime errors (exit 1)
- `cli.ExitOK` (exit 0) for successful operations
- Command handlers return bare errors; CLI framework calls handleError() to format and exit
- Unwrap() support allows middleware to inspect nested errors

**Common Error Cases:**
- Missing API key: credentials.ResolveAPIKey() returns ErrNotFound
- Invalid contract: contracts.Validate() returns detailed field/index errors
- Invalid credentials store selection: credentials.SelectStore() falls back to file store
- HTTP failures: Wrapped with context (parse URL, read response body, etc.)

## Cross-Cutting Concerns

**Logging:** None built-in; commands print diagnostics to stderr (a.Err)

**Validation:** 
- Contracts: contracts.Validate() checks version, HTTP methods, URL formats, duplicates
- Endpoints: Regex pattern in scrape.ExtractEndpoints() sanitizes path (trim punctuation, query strings)
- OpenAPI: openapi.ExtractEndpoints() validates HTTP methods, parses JSON spec

**Authentication:**
- Credential resolution: credentials.Manager.ResolveAPIKey() checks env first, then store
- API headers: bunny.Client.NewRequest() sets AccessKey header if key is non-empty
- Optional: --no-auth flag on api/endpoints calls skips header injection

**Configuration Resolution (Priority Order):**
1. Command-line flag (--base-url, --config-dir, etc.)
2. Environment variable (BURROW_BASE_URL, BURROW_CONFIG_DIR, BURROW_CREDENTIAL_STORE)
3. Config file (~/.config/burrow/config.json)
4. Hardcoded default (BaseURL: "https://api.bunny.net")

---

*Architecture analysis: 2026-05-03*
