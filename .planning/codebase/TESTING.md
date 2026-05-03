# Testing Patterns

**Analysis Date:** 2026-05-03

## Test Framework

**Runner:**
- Go's built-in `testing` package (Go 1.21)
- Config: No separate config file; tests invoked via `go test ./...`
- Test parallelization enabled via `t.Parallel()` calls

**Assertion Library:**
- Go's `testing.T` with manual assertions (`if got != expected { t.Fatalf(...) }`)
- No external assertion library (e.g., testify, assert)
- Errors checked via `if err != nil` pattern

**Run Commands:**
```bash
go test ./...              # Run all tests
go test -run TestName ./path  # Run specific test
go test ./... -v           # Verbose output
go tool cover -html=coverage.out  # View coverage report
```

Makefile targets:
```bash
make test                  # Run all tests (go test ./...)
make coverage              # Generate and display coverage (coverage.out)
```

## Test File Organization

**Location:**
- Co-located with source: `client.go` → `client_test.go` in same package `internal/bunny/`
- Same package as implementation: `package bunny` in both `client.go` and `client_test.go`
- Allows testing unexported functions and package-internal state

**Naming:**
- Test files: `*_test.go` suffix
- Test functions: `TestName_Variant` pattern (e.g., `TestManager_LoadMissingReturnsDefault`)
- Helper/mock files: `*_test.go` suffix (e.g., `http_mock_test.go`)
- Subtests in table-driven tests: lowercase, descriptive (e.g., `"darwin keychain"`, `"fallback file"`)

**Structure:**
```
internal/
├── bunny/
│   ├── client.go
│   ├── client_test.go
├── config/
│   ├── config.go
│   ├── config_test.go
├── credentials/
│   ├── credentials.go
│   ├── credentials_test.go
│   ├── file_store.go
│   ├── file_store_test.go
│   ├── select_test.go
├── burrow/
│   ├── api_cmd.go
│   ├── api_cmd_test.go
│   ├── api_cmd_helpers_test.go
│   ├── http_mock_test.go
```

## Test Structure

**Suite Organization:**

Tests use simple flat structure with `t.Run()` for table-driven tests:

```go
func TestSelectStore_OSDefaults(t *testing.T) {
	t.Parallel()
	
	tests := []struct {
		name     string
		goos     string
		found    map[string]bool
		wantName string
	}{
		{
			name:     "darwin keychain",
			goos:     "darwin",
			found:    map[string]bool{"security": true},
			wantName: "keychain",
		},
		// more cases...
	}
	
	for _, tt := range tests {
		tt := tt  // capture loop variable
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// test body
		})
	}
}
```

**Patterns:**

- **Setup:** `t.TempDir()` for file operations; manual struct initialization for dependencies
- **Teardown:** Implicit via `t.TempDir()` cleanup; no explicit cleanup needed
- **Assertion:** Direct comparison with `if got != expected { t.Fatalf(...) }`

Example from `internal/config/config_test.go`:
```go
func TestManager_SaveThenLoad(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	m := Manager{Dir: dir}
	if err := m.Save(Config{BaseURL: "http://example.test"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	cfg, err := m.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BaseURL != "http://example.test" {
		t.Fatalf("expected base_url, got %q", cfg.BaseURL)
	}
}
```

## Mocking

**Framework:** Manual interfaces; Go's `interface{}` structural typing

**Patterns:**

1. **Interface-based mocking:** Define minimal interfaces; implement in tests

From `internal/bunny/client_test.go`:
```go
type doerFunc func(*http.Request) (*http.Response, error)

func (f doerFunc) Do(r *http.Request) (*http.Response, error) { return f(r) }

// Usage:
c, err := NewClient("https://api.bunny.net", "k", doerFunc(func(r *http.Request) (*http.Response, error) {
	return nil, nil
}))
```

2. **Struct-based mocks:** Implement interface in test file

From `internal/credentials/credentials_test.go`:
```go
type memStore struct {
	m map[string]string
}

func (s *memStore) Name() string { return "mem" }
func (s *memStore) Get(ctx context.Context, key string) (string, error) {
	_ = ctx
	if s.m == nil {
		s.m = map[string]string{}
	}
	v := s.m[key]
	if v == "" {
		return "", ErrNotFound
	}
	return v, nil
}
```

3. **HTTP mocking:** `roundTripperFunc` implements `http.RoundTripper` in `internal/burrow/http_mock_test.go`

```go
type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func newResponse(req *http.Request, statusCode int, contentType string, body string) *http.Response {
	h := make(http.Header)
	if contentType != "" {
		h.Set("Content-Type", contentType)
	}
	return &http.Response{
		StatusCode: statusCode,
		Status:     fmt.Sprintf("%d %s", statusCode, http.StatusText(statusCode)),
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}
```

**What to Mock:**
- External dependencies: HTTP clients, file stores, credential managers
- Inject via constructor parameters or struct fields
- Use interface types (e.g., `Doer`, `Store`) to allow test implementations

**What NOT to Mock:**
- Standard library (e.g., `context`, `time`, `os.TempDir`)
- Business logic: test actual behavior, not mocked internals
- Example: `contracts.Validate()` tests actual validation logic, not mocked validation

## Fixtures and Factories

**Test Data:**

Minimal fixture patterns; data inlined in tests:

From `internal/contracts/contracts_test.go`:
```go
func TestUpsertEndpoints_AddsAndNormalizes(t *testing.T) {
	t.Parallel()

	c := Default()  // Use factory function (Default())
	added, updated := c.UpsertEndpoints([]Endpoint{
		{Method: "get", Path: "/a"},
		{Method: "POST", Path: "/b"},
	})
```

**Location:**
- No separate fixtures directory
- Data created inline with `Default()` factory functions in source code
- Example: `contracts.Default()`, `config.Default()` in `internal/contracts/contracts.go`, `internal/config/config.go`
- Mocks defined in test file alongside tests (e.g., `memStore` in `credentials_test.go`)

## Coverage

**Requirements:** No enforced coverage targets

**View Coverage:**
```bash
make coverage                    # Runs: go test ./... -coverprofile=coverage.out
                                 #       go tool cover -func=coverage.out
go tool cover -html=coverage.out # Open in browser
```

- Coverage file: `coverage.out` (generated in root)
- CI does not enforce minimum coverage threshold

## Test Types

**Unit Tests:**
- Scope: Single package or function
- Approach: Direct call with minimal setup; test one behavior per test
- Example: `TestManager_LoadMissingReturnsDefault` tests `config.Manager.Load()` in isolation

**Integration Tests:**
- Scope: Multiple components working together
- Approach: Test actual I/O (file system, HTTP), not mocked
- Example: `TestScrape_EnqueueThenRun_UpdatesContract` in `internal/burrow/scrape_cmd_test.go` tests:
  - App setup with temp config dir
  - HTTP client mocking (controlled external interaction)
  - File system operations (loading contract)
  - Multiple command invocations in sequence

```go
func TestScrape_EnqueueThenRun_UpdatesContract(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(...)}

	if code := app.Run(context.Background(), []string{"scrape", "enqueue", ...}); code != 0 {
		t.Fatalf(...)
	}

	contract, err := contracts.Load(filepath.Join(cfgDir, "contract.json"))
	// assertions...
}
```

**E2E Tests:**
- Not used in this codebase
- Integration tests serve the role of end-to-end verification

## Common Patterns

**Async Testing:**
- `context.Background()` passed explicitly for context handling
- No goroutine-specific testing patterns; all tests run synchronously
- Timeout tests not observed; context used for cancellation readiness

**Error Testing:**
Pattern: Test error conditions by checking `err != nil` or `errors.Is()`

From `internal/credentials/credentials_test.go`:
```go
func TestManager_ResolveAPIKey_NotFound(t *testing.T) {
	t.Parallel()

	m := Manager{Store: &memStore{}, Env: func(string) string { return "" }}
	_, err := m.ResolveAPIKey(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected errors.Is(ErrNotFound), got %v", err)
	}
}
```

Error wrapping checked with `errors.Is()` for sentinel errors.

**Table-Driven Pattern:**
Most tests that have multiple cases use table-driven structure with `t.Run()`:

```go
tests := []struct {
	name     string
	input    string
	expected string
}{
	{"case 1", "input1", "output1"},
	{"case 2", "input2", "output2"},
}

for _, tt := range tests {
	tt := tt
	t.Run(tt.name, func(t *testing.T) {
		t.Parallel()
		// test body using tt fields
	})
}
```

## Code Coverage Summary

- **Total source lines:** ~4,032 (excluding tests)
- **Total test lines:** ~1,584
- **Test-to-code ratio:** ~39% (1,584 / 4,032)
- **Coverage approach:** Functional testing via integration-style tests; not aiming for line coverage targets

---

*Testing analysis: 2026-05-03*
