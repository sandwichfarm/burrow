# Architecture Research

**Domain:** Go CLI — v1 hardening and public OSS release integration for burrow (Bunny.net CLI)
**Researched:** 2026-05-03
**Confidence:** HIGH (existing codebase read directly; Go stdlib and goreleaser docs confirmed via official sources)

---

## Standard Architecture

### System Overview (existing, as-found)

```
┌───────────────────────────────────────────────────────────────┐
│  Entry Points: cmd/burrow/main.go, cmd/burrow-analyzer/main.go │
└───────────────────────────┬───────────────────────────────────┘
                            │
┌───────────────────────────▼───────────────────────────────────┐
│  Application Orchestrator: internal/burrow/app.go              │
│  (App struct, initDeps, command tree construction)             │
└──┬───────────┬───────────┬──────────────────┬─────────────────┘
   │           │           │                  │
   ▼           ▼           ▼                  ▼
*_cmd.go    appDeps    cli.Runner         BuildInfo
(command    (Config,   (subcommand        (version,commit,
handlers)   Creds,     routing, flags,    date via ldflags)
            HTTP)      help/error)
   │
   ├─ internal/bunny/client.go      (Bunny.net HTTP adapter)
   ├─ internal/contracts/           (Contract/Endpoint model)
   ├─ internal/credentials/         (platform credential stores)
   ├─ internal/scrape/              (HTML extraction, job queue)
   ├─ internal/readme/ssr.go        (ReadMe SSR props parser)
   ├─ internal/openapi/             (OpenAPI spec parser)
   ├─ internal/config/              (config.json manager)
   └─ internal/executil/            (OS exec abstraction)
```

### New Components Being Integrated (v1 hardening)

Each new concern maps to a specific layer. None require new binaries or structural changes to the existing tree.

```
internal/
├── bunny/
│   ├── client.go              (EXISTING — request builder)
│   └── transport.go           (NEW — rate-limited RoundTripper)
├── httputil/                  (NEW package)
│   └── limit.go               (bounded reader helpers)
├── format/                    (NEW package)
│   └── format.go              (output formatter interface)
├── contracts/
│   ├── contracts.go           (EXISTING — model + merge logic)
│   └── embedded.go            (NEW — go:embed bundled contract)
├── scrape/
│   ├── extract.go             (EXISTING — regex extractor)
│   └── htmlparse.go           (NEW — golang.org/x/net/html parser)
└── readme/
    └── ssr.go                 (EXISTING — upgrade to html parser)

contracts/
└── contract.json              (EXISTING, now ALSO embedded via go:embed)

.github/
├── workflows/
│   ├── ci.yml                 (NEW — test + lint on push)
│   └── release.yml            (NEW — goreleaser on tag push)
└── .goreleaser.yaml           (NEW — release artifact config)
```

---

## Component Boundaries

### 1. Bounded HTTP Reads — `internal/httputil/`

**Where it lives:** New package `internal/httputil/limit.go`

**Why a new package (not inline):** The pattern is needed in at least four command files (`api_cmd.go`, `contracts_cmd.go`, `endpoints_cmd.go`, `scrape_cmd.go`). A single helper prevents drift.

**What it contains:**

```go
// ReadLimited reads up to maxBytes from r.
// Returns an error (wrapping io.ErrUnexpectedEOF semantics) if the limit is hit.
func ReadLimited(r io.Reader, maxBytes int64) ([]byte, error)

// DefaultMaxBody is 32 MiB — generous for API responses, bounded against abuse.
const DefaultMaxBody int64 = 32 * 1024 * 1024
```

**Implementation note:** Use `io.LimitReader(r, maxBytes+1)` then check if exactly `maxBytes+1` bytes were read — if so, the body was truncated. `http.MaxBytesReader` targets server-side request limiting and has quirks when used on client response bodies (known Go issue #46826); `io.LimitReader` is the correct client-side tool.

**Depends on:** `io` (stdlib only). Zero new module dependencies.

**Used by:** All command handlers that call `io.ReadAll(resp.Body)` — replace every call site with `httputil.ReadLimited(resp.Body, httputil.DefaultMaxBody)`.

**Streaming downloads:** For `burrow api GET` writing to `--out <file>`, the response body should be streamed to disk via `io.Copy(destFile, io.LimitReader(resp.Body, limit))` rather than buffered. The `--out` flag path in `api_cmd.go` should use this pattern. Memory stays O(bufsize) regardless of response size.

---

### 2. Per-Host Rate Limiting — `internal/bunny/transport.go`

**Where it lives:** `internal/bunny/transport.go` — alongside `client.go` in the same package.

**Rationale for placement:** The rate limiter is an HTTP transport concern wrapping `http.Client`. `bunny.Client` already owns the `Doer` interface. A `RateLimitedTransport` is cleanly a bunny-layer concern because it is calibrated to Bunny.net's rate limits. If scrape jobs need separate limits for the docs site, they get their own transport instance.

**Implementation pattern:**

```go
// transport.go in package bunny

type RateLimitedTransport struct {
    Base      http.RoundTripper  // wraps http.DefaultTransport
    mu        sync.Mutex
    limiters  map[string]*hostLimiter
    rps       float64
    burst     int
}

type hostLimiter struct {
    lim       *rate.Limiter   // golang.org/x/time/rate
    retryAfter time.Time
}

func (t *RateLimitedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    // 1. Acquire token for req.URL.Host (blocks if rate exceeded)
    // 2. Delegate to t.Base.RoundTrip(req)
    // 3. On 429: parse Retry-After header, update hostLimiter.retryAfter
    // 4. Return response and nil error (caller handles 429 status)
}
```

**Stdlib constraint — `x/time/rate` evaluation:** `golang.org/x/time/rate` is maintained by the Go team, licensed BSD-3-Clause, has zero external dependencies (imports 5 stdlib packages only), and as of v0.15.0 (published 2026-02-11) is actively maintained with 14,000+ dependent packages. It is part of the "extended standard library" sub-repositories (x/...) which are official Go team projects without the strict Go 1 compatibility guarantee but with equivalent quality. **Verdict: acceptable exception to the stdlib-only runtime constraint.** The alternative — implementing a token bucket from scratch — introduces correctness risk with no benefit. Document the exception in go.mod as the only runtime dep added.

**Retry-After header parsing:** Parse `Retry-After` as both integer seconds and HTTP-date format (`time.RFC1123`). If present, block the host until that time before retrying.

**Wiring:** In `app.go`'s `NewApp()`, replace:
```go
HTTP: &http.Client{Timeout: 30 * time.Second}
```
with:
```go
HTTP: &http.Client{
    Timeout: 30 * time.Second,
    Transport: bunny.NewRateLimitedTransport(http.DefaultTransport, bunny.DefaultRPS, bunny.DefaultBurst),
}
```

This propagates through `appDeps.HTTP` to all command handlers automatically — no command-level changes needed.

**Retry/backoff:** Implement exponential backoff with jitter in the transport for 5xx responses (not 429, which is handled via Retry-After). Backoff logic lives in `transport.go`, not in command handlers, so it applies uniformly to all HTTP calls.

**Depends on:** `golang.org/x/time/rate`, `sync`, `net/http`, `time` (stdlib).

---

### 3. Output Format Abstraction — `internal/format/`

**Where it lives:** New package `internal/format/format.go`

**Why a new package:** The formatter is used by multiple command handlers (`endpoints_cmd.go`, `contracts_cmd.go`, `api_cmd.go`). Keeping it isolated from `internal/burrow/` prevents circular imports and makes the interface testable independently.

**Interface design:**

```go
// format.go in package format

type Format string

const (
    FormatJSON  Format = "json"
    FormatYAML  Format = "yaml"
    FormatTable Format = "table"
    FormatTSV   Format = "tsv"
)

// Formatter writes structured data to w in the requested format.
type Formatter interface {
    Write(w io.Writer, v any) error
}

func New(f Format) (Formatter, error)
```

**YAML without external deps:** The stdlib has no YAML encoder. Options:
- Implement a minimal YAML serializer for the simple key-value/list output burrow emits (MEDIUM complexity, HIGH confidence it covers the use cases)
- Accept `gopkg.in/yaml.v3` as a second runtime dep alongside `x/time/rate` (LOW complexity, known quality)

Recommended: Accept `gopkg.in/yaml.v3`. It is the de facto standard in the Go ecosystem, BSD licensed, and the output formats requirement is explicit in the project goals. Document it alongside `x/time/rate` as a deliberate minimal dep exception.

**Flag design — global vs per-command:** Use a global `--output` flag registered on each leaf command that supports structured output (not a top-level persistent flag, since the custom CLI framework `internal/cli/cli.go` does not implement persistent/inherited flags). The flag struct pattern already used in command handlers accommodates this cleanly.

**Default per command:**
- `endpoints list` → `table` (human-readable default)
- `contracts show --json` → existing flag; migrate to `--output json`
- `api` → raw body passthrough (no change; `--pretty` stays)
- New read commands → `table`

**Data flow — `--output yaml` through the stack:**

```
User: burrow endpoints list --output yaml
  │
  ▼
endpointsCommand flag parse → outputFmt = "yaml"
  │
  ▼
format.New("yaml") → yamlFormatter{}
  │
  ▼
endpointsCommand.Run: collects []contracts.Endpoint
  │
  ▼
yamlFormatter.Write(a.Out, endpoints) → stdout
```

The command handler owns the data collection. The formatter owns serialization. The command handler never calls `json.Marshal` or `yaml.Marshal` directly — it always delegates to the formatter.

**Depends on:** `io`, `encoding/json` (stdlib), `gopkg.in/yaml.v3` (new dep), `text/tabwriter` (stdlib for table format).

---

### 4. Embedded Contract — `internal/contracts/embedded.go`

**Where it lives:** `internal/contracts/embedded.go` — same package as the contract model.

**Why same package:** Embedding is a data-loading concern, not a command concern. The contracts package already owns `Load()` and `Save()`. Adding `LoadBundled()` keeps the persistence interface coherent.

**Pattern:**

```go
// embedded.go in package contracts

import _ "embed"

//go:embed data/contract.json
var bundledContractJSON []byte

// LoadBundled returns the contract bundled at build time.
// Returns a zero-value Contract if the embedded data is empty.
func LoadBundled() (Contract, error) {
    if len(bundledContractJSON) == 0 {
        return Default(), nil
    }
    return decode(bundledContractJSON)
}
```

The embedded file lives at `internal/contracts/data/contract.json` (a new subdirectory, separate from the top-level `contracts/contract.json` which is user-owned state). This is a critical distinction:

| Path | Owner | Purpose |
|------|-------|---------|
| `internal/contracts/data/contract.json` | Committed to git; embedded in binary | Bundled curated Bunny.net endpoints — ships with binary |
| `contracts/contract.json` (repo root) | User state; not embedded | User's local working contract |

**Overlay/merge semantics for `contracts sync`:**

```
contracts sync flow with bundled contract:

1. Load user contract from disk (contracts/contract.json)
   → If missing, start from LoadBundled()
2. Fetch fresh endpoints from Bunny docs
3. UpsertEndpoints(fetched) into user contract
   → UpsertEndpoints is already merge-safe (adds new, preserves user metadata)
4. Save merged contract to disk
```

User-added entries always win because `UpsertEndpoints` only upserts by method+path key and never deletes. The bundled contract is the initial seed — once the user has run `sync` once, their on-disk file is the source of truth.

**`burrow endpoints list` out-of-the-box:** Command handler resolution order:
1. Load from `--path` flag if specified
2. Load from default path (`~/.config/burrow/contract.json` or configured path)
3. If file not found → fall back to `LoadBundled()` and print a notice to stderr

**Depends on:** `embed` (stdlib, Go 1.16+). Zero new deps.

---

### 5. HTML Extraction Strategy — `internal/scrape/htmlparse.go` and `internal/readme/ssr.go`

**Where changes live:**
- `internal/readme/ssr.go` — upgrade `extractDataInitialProps` to use `golang.org/x/net/html`
- `internal/scrape/htmlparse.go` — new file with DOM-walk based extraction as fallback to regex

**Current brittleness (confirmed by reading code):**
`ssr.go:extractDataInitialProps` uses `strings.Index` for `id="ssr-props"` followed by manual quote-index tracking to find `data-initial-props="..."`. This fails if attribute order changes, if the attribute appears in another tag, or if any whitespace varies. `scrape/extract.go` uses a regex that requires whitespace between HTTP method and path and will miss `POST/api/foo`.

**Recommended strategy — two-tier with freeze fallback:**

**Tier 1 (SSR props path, used by `contracts sync`):**
Replace string search in `ssr.go` with `golang.org/x/net/html` tokenizer:

```go
// Parse HTML with tokenizer to find <script id="ssr-props">
// Extract data-initial-props attribute value
// Unmarshal JSON
```

The tokenizer API (not full parse tree) is sufficient and faster. Walk tokens until `id="ssr-props"` script tag is found, then read attributes from the same token. This handles attribute order variation and is immune to tag nesting issues.

**Tier 2 (regex path, used by `scrape run`):**
Keep `scrape/extract.go` regex as a fast first pass. Add `scrape/htmlparse.go` with a DOM-walk extraction that finds `<code>` blocks and pre-formatted text likely to contain API method+path pairs. Use as fallback when regex yields zero results.

**"Freeze at known version + alert" pattern:**
Add a version-fingerprint check in `contracts sync`: hash the raw `ssr-props` JSON shape (field names, not values). If the shape changes from the last-seen hash, print a warning to stderr:
```
warning: Bunny docs structure changed (hash: prev=abc123 now=def456).
Sync may be incomplete. Please file an issue or run `burrow contracts import-openapi`.
```
Store the last-seen hash in `~/.config/burrow/config.json` (add a `DocsShapeHash` field to `Config`). This gives operators an early warning without blocking the tool.

**Stdlib constraint:** `golang.org/x/net/html` is another x/ sub-repository (Go team maintained, BSD licensed). It is the standard HTML parsing library for Go — no alternative exists in stdlib. **Verdict: acceptable third runtime dep exception.** Add to go.mod alongside `x/time/rate` and `gopkg.in/yaml.v3`.

**Depends on:** `golang.org/x/net/html` (new dep), `strings`, `encoding/json` (stdlib).

---

### 6. Release Artifact Architecture — goreleaser

**Where it lives:** `.goreleaser.yaml` at repo root; `.github/workflows/release.yml`

**What goreleaser produces for this project:**
- Cross-compiled binaries: `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`, `windows/arm64`
- Archives: `.tar.gz` (Linux/macOS), `.zip` (Windows)
- Checksums file: `burrow_checksums.txt` (SHA256 by default)
- SBOM: via Syft (invoked by goreleaser's `sboms:` stanza); one SBOM per archive
- Cosign signature: signs the checksums file (keyless via Sigstore/GitHub OIDC — no key management)
- Homebrew tap: goreleaser generates and pushes a formula to a `sandwich/homebrew-burrow` tap repo
- AUR: goreleaser has AUR publisher support; generates PKGBUILD
- Changelog: auto-generated from git commits between tags

**Version metadata flow (existing Makefile already works):**
The Makefile already injects `-X main.version -X main.commit -X main.date`. goreleaser replicates this via its `ldflags:` stanza:
```yaml
builds:
  - ldflags:
      - -X main.version={{.Version}}
      - -X main.commit={{.Commit}}
      - -X main.date={{.Date}}
```
No change to `cmd/burrow/main.go` is needed — goreleaser adopts the existing variable names.

**CI/CD split:**
- `ci.yml`: runs on every push/PR — `go test ./...`, `golangci-lint run`, `govulncheck ./...`
- `release.yml`: triggers on `v*` tag push — runs `goreleaser release --clean`

**No runtime behavior changes.** goreleaser is a build/release tool only.

---

### 7. Test Architecture for New Code Paths

**Framework stays the same:** stdlib `testing`, table-driven tests with `t.Run()`, `t.TempDir()` for file ops, manual interface mocks. No new test framework introduced.

**httptest.NewServer for bounded read tests:**

```go
// internal/httputil/limit_test.go
func TestReadLimited_TruncatesLargeBody(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // write 40MB of zeros — exceeds 32MB limit
        w.Write(make([]byte, 40*1024*1024))
    }))
    defer srv.Close()
    resp, _ := http.Get(srv.URL)
    defer resp.Body.Close()
    _, err := httputil.ReadLimited(resp.Body, httputil.DefaultMaxBody)
    if err == nil {
        t.Fatal("expected truncation error")
    }
}
```

**Rate limiter transport tests:** Mock the `http.RoundTripper` interface (pattern already exists in `http_mock_test.go` as `roundTripperFunc`). Test cases:
- 429 with `Retry-After: 5` → assert next request for same host waits ~5s (use `time.Now` injection)
- 5xx with backoff → assert exponential delay between retries
- Per-host isolation → 429 on host A does not delay host B

**Credential store tests without real OS keychains:** The existing `memStore` pattern in `credentials_test.go` already covers this. For failure modes, add table-driven cases for: `Get` returns error, `Set` returns error, `SelectStore` env override. Use the existing `roundTripperFunc` and `memStore` patterns — no new mock infrastructure.

**Formatter tests:**
```go
// internal/format/format_test.go
func TestFormatter_JSON(t *testing.T) {
    f, _ := format.New(format.FormatJSON)
    var buf bytes.Buffer
    err := f.Write(&buf, map[string]string{"key": "val"})
    // assert buf.String() is valid JSON with correct value
}
```

**Embedded contract tests:**
```go
// internal/contracts/embedded_test.go
func TestLoadBundled_ReturnsNonEmptyContract(t *testing.T) {
    c, err := contracts.LoadBundled()
    if err != nil { t.Fatal(err) }
    if len(c.Endpoints) == 0 { t.Fatal("bundled contract has no endpoints") }
}
```

This test acts as a compile-time + runtime guard: if the embedded file is corrupt or empty, it fails in CI before release.

**HTML parser tests:** Existing `internal/readme/` has no unit tests (confirmed gap in TESTING.md). Add `ssr_test.go` with fixture HTML strings covering: happy path, missing `id="ssr-props"`, attribute order variation, malformed JSON in attribute. Inline fixture strings are sufficient — no external fixture files needed given the existing codebase pattern.

---

## Data Flow Diagrams

### Bounded Read Flow (new)

```
resp.Body (net.Conn reader)
  │
  ▼
io.LimitReader(resp.Body, DefaultMaxBody+1)  [httputil.ReadLimited]
  │
  ├─ bytes read < limit → return bytes, nil
  └─ bytes read == limit+1 → return nil, ErrBodyTooLarge
```

Command handler replaces `io.ReadAll(resp.Body)` with `httputil.ReadLimited(resp.Body, httputil.DefaultMaxBody)`. Error propagates up to CLI framework as `cli.ExitCodeError{Code: cli.ExitError}`.

### 429 / Rate Limit Flow (new)

```
Command handler calls http.Client.Do(req)
  │
  ▼
RateLimitedTransport.RoundTrip(req)
  │
  ├─ Acquire token for req.URL.Host
  │   └─ rate.Limiter.Wait(ctx) [blocks if rate exceeded]
  │
  ▼
Base transport.RoundTrip(req) → resp
  │
  ├─ resp.StatusCode == 429
  │   ├─ Parse Retry-After header
  │   ├─ Update hostLimiter.retryAfter
  │   └─ Return resp (caller sees 429; command handler surfaces error)
  │
  ├─ resp.StatusCode >= 500
  │   ├─ Exponential backoff with jitter
  │   ├─ Retry up to MaxRetries times
  │   └─ Return final resp or error
  │
  └─ resp.StatusCode 2xx/3xx/4xx (not 429/5xx)
      └─ Return resp, nil immediately
```

The transport is transparent to command handlers. All HTTP calls — `bunny api`, `contracts sync`, `scrape run` — go through the same transport because they all use `appDeps.HTTP`.

### `--output yaml` Flow (new)

```
User: burrow endpoints list --output yaml
  │
  ▼
endpointsCommand (flag parse) → outputFmt = "yaml"
  │
  ▼
format.New("yaml") → yamlFormatter{} [internal/format]
  │
  ▼
endpointsCommand.Run:
  contracts.Load(path) → []Endpoint
  │
  ▼
yamlFormatter.Write(a.Out, endpoints)
  │
  ▼
gopkg.in/yaml.v3 marshal → stdout
```

No change to `internal/contracts/` or `internal/cli/`. The formatter is constructed in the command handler closure, receives `a.Out` (which is `os.Stdout` by default, or `bytes.Buffer` in tests).

### Bundled Contract Resolution Flow (new)

```
User: burrow endpoints list   (no --path flag, no contract.json on disk)
  │
  ▼
endpointsCommand.Run
  │
  ▼
contracts.Load(defaultPath) → os.ErrNotExist
  │
  ▼
contracts.LoadBundled()
  │
  ├─ bundledContractJSON (go:embed) → decode → Contract{Endpoints: [...]}
  │
  ▼
[prints notice to a.Err: "Using bundled contract. Run `burrow contracts sync` to update."]
  │
  ▼
list endpoints → stdout
```

### HTML Extraction Fallback Flow (updated)

```
contracts sync fetches page HTML
  │
  ▼
Tier 1: readme.ParseInitialProps(html)   [x/net/html tokenizer, ssr.go]
  │
  ├─ success → HubProps.Document.API.{Method,Path} → Endpoint
  │
  └─ error (ssr-props missing, shape changed)
      │
      ▼
      Tier 2: scrape.ExtractEndpoints(html, docsURL)  [regex, extract.go]
        │
        ├─ results > 0 → use regex results
        │
        └─ results == 0
            │
            ▼
            scrape.ExtractEndpointsDOM(html, docsURL) [DOM walk, htmlparse.go]
              │
              └─ results → merge into contract (may be empty; log warning)
```

Shape-change detection: after Tier 1 parse, compare `sha256(canonicalFieldNames(HubProps))` against stored hash in `config.json`. If different, print warning to stderr before continuing.

---

## Build Order Dependencies

The following ordering is required for phase planning. Items later in the list depend on items earlier.

```
1. internal/httputil/limit.go
   → No dependencies on new code. Can land first.
   → Unblocks: fixing io.ReadAll call sites (4 files)

2. internal/bunny/transport.go (RateLimitedTransport)
   → Depends on: go.mod adding golang.org/x/time/rate
   → Unblocks: all HTTP calls get rate limiting via app.go wiring

3. internal/contracts/data/contract.json + embedded.go
   → Depends on: curated Bunny endpoints being researched/authored
   → Unblocks: `endpoints list` working out-of-the-box

4. internal/format/format.go
   → Depends on: go.mod adding gopkg.in/yaml.v3
   → Unblocks: --output flag on endpoints list, contracts show

5. internal/readme/ssr.go (x/net/html upgrade)
   → Depends on: go.mod adding golang.org/x/net/html
   → Can land in parallel with #3 and #4

6. internal/scrape/htmlparse.go (DOM fallback)
   → Depends on: #5 (x/net/html already in go.mod)

7. .goreleaser.yaml + .github/workflows/
   → Depends on: go.mod being stable (all deps added in #2, #4, #5)
   → Should be last — validates full build against release matrix

8. Expanded test suite
   → Can land alongside each item above (test first if preferred)
   → Embedded contract test (#3) should land before goreleaser (#7)
```

**Critical path:** `httputil` → `transport` → `format` + `html` → goreleaser.

---

## Backward Compatibility

**Observable to existing users — must stay stable:**

| Surface | Status | Notes |
|---------|--------|-------|
| `BURROW_CREDENTIAL_STORE` env var | Stable | No change |
| `BURROW_BASE_URL`, `BURROW_CONFIG_DIR` env vars | Stable | No change |
| `burrow api METHOD PATH` invocation | Stable | Only internals change (rate limiter, bounded read) |
| `burrow auth login/logout/status` | Stable | No change |
| `burrow contracts sync/validate/init` | Stable | Sync adds rate limiting and better HTML parsing, same flags |
| `burrow endpoints list/call/resolve` | Additive | `--output` flag added; `table` default matches existing text format |
| `contracts/contract.json` schema | Stable | Version field stays at 1; format unchanged |
| Exit codes (0/1/2) | Stable | ExitOK/ExitError/ExitUsage unchanged |

**Breaking changes (require major version bump — none planned for v1):**
- None. All changes are additive (new flags, new env vars) or internal (transport swap, reader swap).

**New env vars added (additive, not breaking):**
- None planned. Rate limiting config via constants; output format via `--output` flag.

**Flags renamed:** `contracts show --json` → migrate to `contracts show --output json`. Keep `--json` as a deprecated alias pointing to `--output json` for one release cycle.

---

## Architectural Patterns

### Pattern 1: Transport Middleware (RoundTripper wrapping)

**What:** Implement `http.RoundTripper` interface to add cross-cutting behavior (rate limiting, retry, logging) without modifying callers.

**When to use:** Any HTTP concern that applies to all outbound requests. The pattern is already implicit in how `appDeps.HTTP` is passed to commands — swapping the transport in `NewApp()` is the only change needed.

**Trade-offs:** The transport cannot see command-level context (which command is running). Acceptable here because rate limits should apply uniformly.

### Pattern 2: Formatter Interface at Command Boundary

**What:** Command handler constructs a `format.Formatter` from the `--output` flag value, then passes it `any` data to serialize. No command knows about JSON/YAML encoding directly.

**When to use:** Any command that returns structured data to stdout.

**Trade-offs:** Commands must collect all output data before passing to formatter (no streaming row-by-row for table output). For lists of endpoints (<10,000 items), this is fine.

### Pattern 3: Layered Contract Resolution

**What:** `contracts.Load(path)` → if `os.ErrNotExist` → `contracts.LoadBundled()`. Callers never know which source was used beyond a stderr notice.

**When to use:** Any feature that needs a non-empty contract to be useful out-of-the-box.

**Trade-offs:** The bundled contract can be stale. The stderr notice pointing to `contracts sync` is the mitigation.

---

## Anti-Patterns

### Anti-Pattern 1: Unbounded io.ReadAll (current state)

**What people do:** `body, err := io.ReadAll(resp.Body)` directly against HTTP responses.

**Why it's wrong:** A slow-drip or huge response exhausts heap. Four current call sites in the codebase.

**Do this instead:** `httputil.ReadLimited(resp.Body, httputil.DefaultMaxBody)`.

### Anti-Pattern 2: Per-Command HTTP Client Construction

**What people do:** Each `*_cmd.go` creates its own `http.Client` or transport.

**Why it's wrong:** Rate limiting, retry, and timeout configuration drift between commands. Already partially present in `api_cmd.go` which creates a short-lived client with per-call timeout.

**Do this instead:** Inject one `*http.Client` via `appDeps.HTTP`. Per-command timeout overrides go through `http.Request` context deadlines, not a new client.

### Anti-Pattern 3: Format Logic Inside Command Handlers

**What people do:** `json.MarshalIndent(data, "", "  ")` inline in `*_cmd.go`.

**Why it's wrong:** Adding YAML requires touching every command handler; JSON pretty-printing is duplicated.

**Do this instead:** `format.New(outputFmt).Write(a.Out, data)` — one call per command handler, all format logic in `internal/format/`.

---

## Scaling Considerations

This is a CLI tool, not a server. "Scaling" means user count and contract size, not request throughput.

| Concern | Now (scaffold) | v1 (post-hardening) | Post-v1 |
|---------|---------------|---------------------|---------|
| Contract size | Empty | ~50-200 bundled endpoints | No issue until >10k endpoints |
| Concurrent invocations | Races on config.json | Atomic writes already in place | No change needed |
| HTTP request volume | Unbounded during sync | Rate-limited, bounded | Per-host config if needed |
| Binary size | Minimal | +contract.json embed + x/ deps ≈ +1-2MB | Acceptable |

---

## Sources

- Existing codebase: `/home/sandwich/Develop/burrow/internal/` (read directly, HIGH confidence)
- Go stdlib `io.LimitReader`: pkg.go.dev/io (stdlib)
- Go issue #46826 — `http.MaxBytesReader` streaming bug (confirms client-side use of `io.LimitReader` over `MaxBytesReader`)
- `golang.org/x/time/rate` v0.15.0: pkg.go.dev/golang.org/x/time/rate — Go team maintained, zero external deps, last published 2026-02-11
- `golang.org/x/net/html`: pkg.go.dev/golang.org/x/net/html — HTML5 tokenizer and parser, Go team maintained
- goreleaser artifact types: goreleaser.com/customization/checksum and goreleaser.com/customization/sign — confirmed SBOM, cosign, Homebrew, AUR support
- goreleaser supply chain example: github.com/goreleaser/example-supply-chain — keyless cosign + Syft SBOM pattern
- go:embed: pkg.go.dev/embed — stable since Go 1.16; `embed.FS` implements `io.FS`
- `gopkg.in/yaml.v3`: de facto standard Go YAML library (BSD licensed, no transitive external deps)

---

*Architecture research for: burrow v1 hardening + release integration*
*Researched: 2026-05-03*
