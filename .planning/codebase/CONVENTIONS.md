# Coding Conventions

**Analysis Date:** 2026-05-03

## Naming Patterns

**Files:**
- Test files: `*_test.go` suffix (e.g., `client_test.go`, `config_cmd_test.go`)
- Package structures follow domain: `internal/bunny`, `internal/credentials`, `internal/burrow` (core CLI logic)
- Underscores used to separate concerns in files: `api_cmd.go`, `contracts_cmd.go`, `http_mock_test.go`

**Functions:**
- Receivers use concise variable names: `(c *Client)`, `(m Manager)`, `(s FileStore)`
- Constructor functions: `NewClient()`, `NewApp()`, etc. Return the struct type or error tuple
- Helper functions in test files: `newResponse()`, `roundTripperFunc()` (lowercase for unexported)
- Interface implementations are implicit (no explicit "implements" declarations)

**Variables:**
- Short variable names for local scope: `err`, `got`, `want`, `found`, `ok`
- Abbreviations used: `ctx` (context), `m` (map/manager), `s` (store), `c` (client)
- Error variables: `err` (singular), prefixed with context when returned: `fmt.Errorf("Load: %w", err)`
- Single-letter receivers common in methods

**Types:**
- Structs for configuration/state: `Config{}`, `Contract{}`, `Endpoint{}`
- Interfaces for abstraction: `Store`, `Doer` (verb-based)
- JSON struct tags: snake_case for JSON keys: `json:"base_url,omitempty"`, `json:"updated_at,omitempty"`
- Unexported internal types: `appDeps`, `memStore`, `roundTripperFunc`

## Code Style

**Formatting:**
- gofmt enforced by CI (`.github/workflows/ci.yml` runs `gofmt -l .` check)
- Standard Go formatting: 1 tab indentation (Go convention)
- No explicit formatter config needed — gofmt is the standard

**Linting:**
- CI only enforces gofmt; no `.golangci.yml` or other linter config present
- No strict style requirements beyond Go's built-in formatting

## Import Organization

**Order:**
1. Standard library imports (e.g., `context`, `io`, `net/http`)
2. External/third-party imports (none currently in project)
3. Internal imports (e.g., `github.com/sandwich/burrow/internal/...`)

Example from `internal/burrow/app.go`:
```go
import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/config"
	"github.com/sandwich/burrow/internal/credentials"
	"github.com/sandwich/burrow/internal/executil"
)
```

**Path Aliases:**
- No aliases used; full module path `github.com/sandwich/burrow/internal/...` consistently used
- Internal packages imported by full path

## Error Handling

**Patterns:**
- Sentinel errors used for specific conditions: `var ErrNotFound = errors.New("credential not found")` in `internal/credentials/credentials.go`
- Errors checked with `errors.Is()` for sentinel errors, type assertion for custom error types
- Error wrapping with `fmt.Errorf("context: %w", err)` to add context
- Custom error type for exit codes: `ExitCodeError` in `internal/cli/cli.go` with `Unwrap()` method

Example error handling from `internal/credentials/credentials.go`:
```go
v, err := m.Store.Get(ctx, SecretName)
if err != nil {
	if errors.Is(err, ErrNotFound) {
		return Resolved{}, fmt.Errorf("%w: no API key; run \"burrow auth login\"", err)
	}
	return Resolved{}, err
}
```

- Validation errors return early with descriptive messages
- HTTP errors captured via custom types in tests: `roundTripperFunc` allows request/response inspection

## Logging

**Framework:** Console-based output via injected `io.Writer` fields

**Patterns:**
- No structured logging; uses simple `fmt.Fprintf()` for output
- App struct has `Out`, `Err`, `In` fields for I/O redirection (testable design)
- Error output to `a.Err`, success output to `a.Out`

Example from `internal/burrow/commands.go`:
```go
_, _ = fmt.Fprintf(a.Out, "Stored API key in %s\n", storeName)
if storeName == "file" {
	_, _ = fmt.Fprintln(a.Err, "Warning: using file credential storage fallback (plaintext)...")
}
```

- Underscore ignores on `fmt.Fprintf` calls (idiomatic Go pattern for discarding return values)

## Comments

**When to Comment:**
- Minimal use; code is self-documenting
- Comments explain WHY, not WHAT
- Package-level comments rare; only on `package main` or exported types with non-obvious purpose
- No JSDoc/godoc comments observed in test files or simple implementations

Example: `internal/config/config.go` has no function-level comments—logic is clear from variable names.

## Function Design

**Size:** Small, focused functions; most 5-15 lines

**Parameters:**
- Receiver pattern preferred over static functions for state management
- Context (`ctx`) always first parameter when needed
- Interfaces used for dependency injection: `Doer`, `Store`, `Runner`

**Return Values:**
- Error as last return value: `(value, error)` or `(value1, value2, error)` tuples
- Boolean to indicate success/presence: `(value, ok bool)` in lookup patterns
- Explicit nil returns for errors (Go convention): `return nil, err`

Example from `internal/bunny/client.go`:
```go
func NewClient(baseURL string, accessKey string, httpClient Doer) (*Client, error) {
	// validation...
	return &Client{...}, nil
}

func (c *Client) NewRequest(ctx context.Context, method, pathOrURL string, body io.Reader) (*http.Request, error) {
	// construction...
	return req, nil
}
```

## Module Design

**Exports:**
- Unexported types for internal use: `appDeps`, `memStore` (lowercase)
- Exported constructors and interface implementations
- Constants exported when needed: `ExitOK`, `ExitError`, `ExitUsage` in `internal/cli/cli.go`

**Barrel Files:**
- No barrel files (index.go or __init__.go patterns) used
- Each file is standalone or pairs with test file

**Package Organization:**
- Domains mirror file structure: `internal/bunny` for Bunny.net client, `internal/cli` for CLI framework
- Shared utilities in `internal/executil`, `internal/scrape`, etc.

---

*Convention analysis: 2026-05-03*
