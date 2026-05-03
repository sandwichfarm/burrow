# Phase 1: HTTP Stability + Credential Hardening - Context

**Gathered:** 2026-05-03
**Status:** Ready for planning

<domain>
## Phase Boundary

The CLI becomes safe to run against arbitrary servers. All HTTP response bodies are read through a bounded helper that caps memory; outbound calls go through a per-host rate-limited transport with smart `Retry-After`-aware backoff (idempotent methods only); HTML extraction in `contracts sync` upgrades from string-search to `golang.org/x/net/html` with regex fallback and shape-change detection; credential-store fallback to plaintext is surfaced explicitly to users via `auth login` and `doctor`. Tests cover each new surface: bounded reads, retry transport, HTML parsing fallbacks, and credential-store failure modes.

**In scope:** STAB-01..06, TEST-01, TEST-02, TEST-06, TEST-07.
**Out of scope:** Output formatting (Phase 3), contract bundling (Phase 2), shell completions (Phase 4), release infrastructure (Phase 5).

</domain>

<decisions>
## Implementation Decisions

### Bounded HTTP Read Configuration
- Default response size cap: **100 MB** — generous for OpenAPI specs (10–30 MB typical) while still safely bounded
- Cap is **configurable via env var `BURROW_MAX_RESPONSE_SIZE`** (accepts integer bytes; falls back to default if unset/invalid)
- On exceeding cap: **truncate-and-error** — the helper returns a typed `ErrTruncated` (sentinel via `errors.Is`) with bytes-read context; no partial-read-and-continue, no streaming-to-disk
- Helper lives in **new `internal/httputil` package** (matches REQ STAB-01 verbatim)

### Rate Limiter Defaults & Scope
- Default rate: **5 requests/sec per host** — conservative given LOW-confidence on Bunny's published thresholds
- Burst capacity (token bucket size): **10** — allows short bursts (paginated reads) without immediate throttling
- Scope: **process-local** — no cross-process file locking; CLI is short-lived and command chaining is rare; simpler implementation
- Override mechanism: **env vars `BURROW_RATE_LIMIT` (req/sec, integer or float) and `BURROW_RATE_BURST` (integer)** — enables CI tuning and emergency overrides without re-compiling

### HTML Shape-Change Detection (STAB-04)
- Hash target: **sorted JSON of SSR top-level prop key presence map** (e.g., `{"apiDefinitions":true,"sidebar":true,...}`) — stable across content updates, sensitive to structural changes
- Baseline: **hardcoded constant in `internal/readme/ssr.go`** — versioned with the code; no runtime files to manage
- On mismatch: **emit warning to stderr + continue best-effort parsing** (matches REQ STAB-04 wording: "emitting a clear warning before any user-visible failure")
- Detection cadence: **every fetch** — runs on already-parsed DOM, near-zero cost

### Credential Store Warnings & CI Detection
- Plaintext-fallback warning emission: **every `auth login` and every `doctor` invocation** — fresh visibility at each touchpoint
- CI signals (auto-skip macOS Keychain): **`CI=true` OR `GITHUB_ACTIONS=true`** — exactly what STAB-06 specifies
- `doctor` reporting on file-store: **severity WARNING with remediation hint** ("install secret-tool, keyring, or pass for OS-native storage")
- User suppression: **none** — security info is critical; no opt-out env var

### Method-Based Retry Gating (STAB-03)
- `GET`/`HEAD`/`OPTIONS`: retry on `429` and `5xx`
- `POST`/`PUT`/`PATCH`/`DELETE`: **no auto-retry**, even on `429`
- Backoff defaults: **500ms base, 60s cap, full-jitter, ≤5 retries** (REQ STAB-02)
- `Retry-After`: parse both integer seconds and HTTP-date forms

### Claude's Discretion
- Internal naming of error types (`ErrTruncated`, `ErrRetryExhausted`, etc.) — pick descriptive names following existing `internal/credentials` sentinel pattern
- Test fixture organization (`testdata/` subdirectory per package — Go convention)
- Whether to introduce a unified `internal/bunny/transport.go` or split rate-limit and retry into separate `RoundTripper` middleware (recommend stacked middleware for testability)
- Per-host bookkeeping in rate limiter: `map[host]*tokenBucket` with `sync.Mutex` (or `sync.RWMutex`) — pick what reads cleanest
- Logging format for warnings — match existing `Warning: ...` prefix on stderr seen in `internal/burrow/commands.go`

</decisions>

<code_context>
## Existing Code Insights

### Reusable Assets
- **`internal/credentials/`** — sentinel error pattern (`var ErrNotFound = errors.New(...)`), `Store` interface, `SelectStore()` factory, conditional-compile per-OS files (`*_linux.go`, `*_darwin.go`, `*_windows.go`). Reuse this exact shape for new `httputil` errors and any new transport-layer types.
- **`internal/bunny/Client`** — already wraps `http.Client` with header injection. Will gain a `Transport` field (or inject via injected `Doer`) so we layer `RateLimitedTransport` underneath.
- **`internal/burrow/app.go`** — central HTTP client construction (line ~55). Single point to install the new transport across all commands (api, contracts, scrape, doctor).
- **Mock RoundTripper test pattern** — `roundTripperFunc` helper already exists in test files (e.g., `internal/bunny/client_test.go`). Reuse for transport tests (TEST-02).
- **`internal/readme/ssr.go`** — current string-search SSR extraction (lines 73-116). Replace with `golang.org/x/net/html` walker + regex fallback; preserve the public function signatures so callers don't change.
- **`internal/scrape/extract.go`** — existing endpoint regex extractor; not directly affected by Phase 1 but referenced by `contracts sync` flow.
- **`internal/burrow/doctor_cmd.go`** — extend with credential-store severity reporting and CI-skip notice for STAB-05/06.

### Established Patterns
- **Error wrapping:** `fmt.Errorf("ContextLabel: %w", err)` — use everywhere new errors are returned
- **Sentinel errors:** package-level `var ErrXxx = errors.New(...)` then `errors.Is()` at call sites
- **Logging:** `fmt.Fprintf(a.Err, ...)` for warnings on stderr; `fmt.Fprintf(a.Out, ...)` for stdout
- **Dependency injection:** `Doer` interface (HTTP client abstraction) already used; preserve for transport tests
- **Atomic writes** for state files (`os.WriteFile` + temp + `os.Rename`) — used by config and contracts; if rate limiter ever persists state, follow same pattern
- **Conditional compilation:** `_linux.go`/`_darwin.go`/`_windows.go` suffixes for credential-store backends — preserved
- **Test format:** table-driven `t.Run("name", func(t *testing.T){...})` with mock RoundTripper for HTTP

### Integration Points
- **HTTP client construction in `internal/burrow/app.go` (line ~55)** — new transport wraps the existing client here; all commands inherit the change automatically
- **`internal/bunny/Client.Do()` (or equivalent caller path)** — ensure response bodies route through `httputil.BoundedRead` instead of `io.ReadAll`. Same applies in `api_cmd.go`, `contracts_cmd.go`, `endpoints_cmd.go`, `scrape_cmd.go`
- **`internal/credentials/SelectStore()`** — extend to detect CI env (skip Keychain on `CI=true`/`GITHUB_ACTIONS=true`) and to surface a `fellBackToFile bool` to callers for warning emission
- **`internal/burrow/auth_cmd.go`** — emit plaintext-fallback warning after successful `auth login` if the resolved store is `file`
- **`internal/burrow/doctor_cmd.go`** — report active store, flag `file` as security concern, document `BUNNY_API_KEY` as CI auth pattern
- **`go.mod`** — add `golang.org/x/net` as the first runtime dep (documented exception to stdlib-only invariant via STAB-04 requirement)

</code_context>

<specifics>
## Specific Ideas

- **Bounded read API shape:** `httputil.BoundedRead(r io.Reader, cap int64) ([]byte, error)` returning `nil, ErrTruncated` (wrapped with bytes-read context) when the cap is exceeded. Mirror existing `io.ReadAll` ergonomics for drop-in replacement.
- **Transport stacking order:** outermost = `RateLimitedTransport` (delays before send), innermost = base `http.Transport`. Retry logic sits between them so retries also pay the rate-limit cost.
- **Full-jitter formula:** `sleep = random(0, min(cap, base * 2^attempt))` per AWS Architecture Blog "Exponential Backoff and Jitter" — no exponential-with-deterministic-jitter variant.
- **`Retry-After` parser:** try integer-seconds first; if it fails, try `time.Parse(http.TimeFormat, value)` and compute the duration; if both fail, fall back to standard backoff (no special handling).
- **HTML parser fallback chain:** `golang.org/x/net/html` walker (primary) → existing regex-based attribute search (fallback) → return empty result + warning. Never panic.
- **Shape-hash baseline:** pre-commit, run a small helper to compute the current Bunny docs page hash and bake it as `const expectedShapeHash = "..."` in `internal/readme/ssr.go`. Updating the hash is a deliberate code change (PR-reviewable).
- **CI detection helper:** `func IsCI() bool { return os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true" }` — single source of truth, used by credential-store selector and doctor.
- **Test fixtures location:** `internal/readme/testdata/*.html` for SSR fixtures; `internal/scrape/testdata/*.html` for endpoint extraction; `internal/credentials/testdata/` only if needed.

</specifics>

<deferred>
## Deferred Ideas

- **Cross-process rate limit state via file lock** — discussed and rejected for v1 (process-local is sufficient); revisit only if users report parallel-CLI throttling pain
- **`BURROW_INSECURE_SKIP_VERIFY` env var** — mentioned in CONCERNS.md but not in v1 requirements; defer to a security-hardening follow-up if needed
- **Concurrent fetch in `contracts sync`** — flagged in CONCERNS.md as a perf opportunity but Phase 2 territory (sync semantics work, not stability work)
- **HTML snapshot cache** — flagged in CONCERNS.md but defer until users report sync re-fetch pain
- **Suppress-warning env var (`BURROW_SUPPRESS_PLAINTEXT_WARNING`)** — explicitly rejected for security reasons in this phase

</deferred>
