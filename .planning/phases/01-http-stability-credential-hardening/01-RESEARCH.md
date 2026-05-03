# Phase 1: HTTP Stability + Credential Hardening - Research

**Researched:** 2026-05-03
**Domain:** HTTP transport hardening, robust HTML parsing, credential-store UX
**Confidence:** HIGH (stack and patterns), MEDIUM (Bunny rate-limit thresholds — empirical validation deferred to execution)

## Summary

Phase 1 hardens every outbound HTTP path in `burrow` against three failure modes: unbounded response bodies (memory exhaustion), unthrottled outbound calls (rate-limit bans), and brittle HTML scraping (silent contract drift). It also makes the existing plaintext credential fallback **visible** to users at `auth login` and `doctor`, and adds a CI-aware short-circuit so macOS Keychain isn't probed inside GitHub Actions.

The work is bounded and well-scoped: every concrete code site is already inventoried in `.planning/codebase/CONCERNS.md`; every primitive (`io.LimitReader`, `golang.org/x/net/html.Parse`, `golang.org/x/time/rate.Limiter`, `http.ParseTime`) is well-understood and stable; the codebase already has the abstractions needed to insert middleware (`Doer` interface, mock `roundTripperFunc`, `App.HTTP` central construction). Phase 1 should land as a **single new package (`internal/httputil`) plus targeted edits at six concrete call sites and one credential-store factory**.

**Primary recommendation:** Stack two `http.RoundTripper` middlewares — outer `RateLimitedTransport` (per-host token bucket via `golang.org/x/time/rate`), inner `RetryTransport` (full-jitter, method-gated, `Retry-After`-aware) — wrapping a cloned `http.DefaultTransport`. Install once in `App.HTTP` construction in `app.go`. Provide a `httputil.BoundedRead(io.Reader, int64) ([]byte, error)` helper that returns `httputil.ErrTruncated` on overflow, and replace every `io.ReadAll(resp.Body)` call site (six total) with it.

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

**Bounded HTTP Read Configuration**
- Default response size cap: **100 MB** — generous for OpenAPI specs (10–30 MB typical) while still safely bounded
- Cap is **configurable via env var `BURROW_MAX_RESPONSE_SIZE`** (accepts integer bytes; falls back to default if unset/invalid)
- On exceeding cap: **truncate-and-error** — the helper returns a typed `ErrTruncated` (sentinel via `errors.Is`) with bytes-read context; no partial-read-and-continue, no streaming-to-disk
- Helper lives in **new `internal/httputil` package**

**Rate Limiter Defaults & Scope**
- Default rate: **5 requests/sec per host** — conservative given LOW-confidence on Bunny's published thresholds
- Burst capacity (token bucket size): **10**
- Scope: **process-local** — no cross-process file locking
- Override mechanism: **env vars `BURROW_RATE_LIMIT` (req/sec, integer or float) and `BURROW_RATE_BURST` (integer)**

**HTML Shape-Change Detection (STAB-04)**
- Hash target: **sorted JSON of SSR top-level prop key presence map** (e.g., `{"apiDefinitions":true,"sidebar":true,...}`) — stable across content updates, sensitive to structural changes
- Baseline: **hardcoded constant in `internal/readme/ssr.go`**
- On mismatch: **emit warning to stderr + continue best-effort parsing**
- Detection cadence: **every fetch**

**Credential Store Warnings & CI Detection**
- Plaintext-fallback warning emission: **every `auth login` and every `doctor` invocation**
- CI signals (auto-skip macOS Keychain): **`CI=true` OR `GITHUB_ACTIONS=true`**
- `doctor` reporting on file-store: **severity WARNING with remediation hint** ("install secret-tool, keyring, or pass for OS-native storage")
- User suppression: **none**

**Method-Based Retry Gating (STAB-03)**
- `GET`/`HEAD`/`OPTIONS`: retry on `429` and `5xx`
- `POST`/`PUT`/`PATCH`/`DELETE`: **no auto-retry**, even on `429`
- Backoff defaults: **500ms base, 60s cap, full-jitter, ≤5 retries**
- `Retry-After`: parse both integer seconds and HTTP-date forms

### Claude's Discretion
- Internal naming of error types (`ErrTruncated`, `ErrRetryExhausted`, etc.) — pick descriptive names following existing `internal/credentials` sentinel pattern
- Test fixture organization (`testdata/` subdirectory per package — Go convention)
- Whether to introduce a unified `internal/bunny/transport.go` or split rate-limit and retry into separate `RoundTripper` middleware (**recommendation: stacked middleware for testability**)
- Per-host bookkeeping in rate limiter: `map[host]*tokenBucket` with `sync.Mutex` (or `sync.RWMutex`)
- Logging format for warnings — match existing `Warning: ...` prefix on stderr seen in `internal/burrow/commands.go`

### Deferred Ideas (OUT OF SCOPE)
- **Cross-process rate limit state via file lock** — discussed and rejected for v1
- **`BURROW_INSECURE_SKIP_VERIFY` env var** — defer to a security-hardening follow-up
- **Concurrent fetch in `contracts sync`** — Phase 2 territory
- **HTML snapshot cache** — defer until users report sync re-fetch pain
- **Suppress-warning env var (`BURROW_SUPPRESS_PLAINTEXT_WARNING`)** — explicitly rejected for security reasons
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| STAB-01 | Bounded-size HTTP body helper in `internal/httputil` with typed truncation error; no `io.ReadAll` at call sites | New `httputil.BoundedRead` wraps `io.LimitReader`; replace every body read at 6 call sites (Code Examples §1, §2) |
| STAB-02 | `RateLimitedTransport` per-host token-bucket + full-jitter exponential backoff (500ms base, 60s cap, ≤5 retries) parsing `Retry-After` (int + HTTP-date) | Use `golang.org/x/time/rate.Limiter` (canonical Go token bucket) + `http.ParseTime` for HTTP-date Retry-After; AWS full-jitter formula (Code Examples §3, §4) |
| STAB-03 | Method-gated retry: GET/HEAD/OPTIONS retry on 429/5xx; POST/PUT/PATCH/DELETE never retry | Boolean check on `req.Method` before entering retry loop; non-retried responses pass through immediately (Code Examples §4) |
| STAB-04 | `contracts sync` HTML extraction uses `golang.org/x/net/html` walker with regex fallback + shape-change detection | Replace string-search in `internal/readme/ssr.go` with token-walker (efficient, no full DOM), keep existing extractor as fallback path; add `shapeHash` computed from sorted top-level prop-key presence map (Code Examples §5, §6) |
| STAB-05 | Plaintext fallback warning at `auth login` and `doctor`; `doctor` flags `file` as security concern | Existing warning at `auth_cmd.go:66` is the pattern; extend to `doctor_cmd.go` and emit at every `auth login` (already does, just verify) |
| STAB-06 | macOS Keychain skipped automatically in CI (`CI=true` or `GITHUB_ACTIONS=true`); `doctor` documents `BUNNY_API_KEY` for CI | Add `IsCI(env func(string)string) bool` helper in `internal/credentials`; gate the `darwin` branch in `SelectStore`; doctor prints "CI detected → skipping keychain" line and a `BUNNY_API_KEY` recommendation when in CI |
| TEST-01 | `internal/httputil` tests: under cap, at cap (truncation error), zero-length, context-cancelled reader | Table-driven test using `bytes.NewReader`, `iotest.ErrReader`, and a custom slow-reader (Validation Architecture §Test Map) |
| TEST-02 | Mock-RoundTripper tests for transport: `Retry-After: 5`, `Retry-After: <HTTP-date>`, 5xx with full-jitter, per-host limiter isolation, POST never retries | Reuse existing `roundTripperFunc` pattern from `internal/burrow/http_mock_test.go`; inject deterministic clock + RNG into transport for reproducible jitter (Code Examples §4) |
| TEST-06 | Fixture-driven tests for SSR parser: well-formed page, SSR missing (regex fallback), DOM-walk fallback, shape-change-detected warning | Four `*.html` fixtures under `internal/readme/testdata/` plus a captured live-page baseline (Validation Architecture §Wave 0) |
| TEST-07 | Per-backend credential-store failure-mode tests via mocked `executil`: keychain unavailable, secret-tool exit-1, pass not installed, registry write failure, file-store fallback warning emitted | Extend existing `fakeRunner` in `internal/credentials/select_test.go`; add stderr-capture assertion in `auth_cmd_test.go` |
</phase_requirements>

## Project Constraints (from CLAUDE.md / AGENTS.md)

These are non-negotiable and the planner MUST NOT propose tasks that violate them:

- **Stdlib-only at runtime** — exception **only** for `golang.org/x/net/html` (explicitly authorized by REQ STAB-04 in REQUIREMENTS.md). **Do not** add `golang.org/x/time/rate` as a runtime dep without explicit approval (see *Open Questions §1* — recommended path is to vendor a tiny in-house token bucket so we keep the stdlib invariant intact).
- **Go 1.21+** baseline; CI matrix runs on `1.21.x` × {ubuntu, macos, windows}. Don't use Go 1.22+ syntax (e.g. `for i := range N`).
- **Cross-platform parity** — credential store conditional compilation (`*_linux.go`, `*_darwin.go`, `*_windows.go`) is preserved. Don't shove Linux-specific logic into a shared file.
- **gofmt enforced by CI** (`.github/workflows/ci.yml` runs `test -z "$(gofmt -l .)"`) — every new file must `gofmt` clean.
- **Atomic writes** for any state file (temp + rename); rate limiter is process-local so no state file needed.
- **No telemetry, ever**.
- **API keys**: never logged, never on disk plaintext when an OS store is available — Phase 1 makes the plaintext-fallback path noisier, doesn't change file-store mechanics.
- **GSD workflow mandatory** for any file edit (CLAUDE.md GSD enforcement clause).

## Standard Stack

### Core (already in stdlib — preferred)
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `net/http` | go1.21 | HTTP client + `RoundTripper` interface for middleware | Already used everywhere; `http.RoundTripper` is the canonical Go middleware seam |
| `io` | go1.21 | `io.LimitReader`, `io.ReadAll` | Stdlib `LimitReader` is exactly what we need (silent EOF at cap → we detect via consumed-byte comparison) |
| `net/http.ParseTime` | go1.21 | Parse `Retry-After` HTTP-date (RFC 1123 / RFC 1123Z / ANSIC) | Accepts all three HTTP/1.1 date forms in one call — exact fit |
| `time` | go1.21 | Sleep with context cancellation, jitter math | `time.NewTimer` + `select{<-ctx.Done(),<-t.C}` is the canonical context-aware sleep (already used in `contracts_cmd.go:476`) |
| `math/rand/v2` | go1.22 — **avoid** | RNG for jitter | go1.22+; **use `math/rand` with a per-Limiter `*rand.Rand` (seeded once)** to stay on Go 1.21 |
| `crypto/sha256` | go1.21 | SSR shape-hash | Already used in `scrape_cmd.go:458`, `contracts_cmd.go:196` |
| `sort` + `encoding/json` | go1.21 | Sorted-key JSON for shape-hash baseline | Stdlib map iteration is non-deterministic; `sort.Strings` then build canonical JSON manually |

### New Runtime Dependency (mandatory exception)
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `golang.org/x/net/html` | v0.53.0 (Apr 2026) | HTML5-spec-compliant tokenizer/parser; walks `<script id="ssr-props">` properly | The **only** Go-blessed HTML parser; 16k+ packages depend on it; explicitly authorized by REQ STAB-04 |

**Verification:** `go list -m -versions golang.org/x/net` (run during execution) should return `v0.53.0` or later. The package is part of the Go subrepositories under `golang.org/x` — not third-party in the strict sense; commonly considered "extended stdlib."

### Considered but Rejected
| Library | Version | Purpose | Reason Rejected |
|---------|---------|---------|-----------------|
| `golang.org/x/time/rate` | v0.15.0 | Canonical token-bucket limiter | Would be a *second* x/* dep beyond what STAB-04 authorizes. Recommendation: implement a ~40-line token bucket in `internal/httputil/ratelimit.go` to stay stdlib-pure. **See Open Questions §1.** |
| `golang.org/x/net/html/charset` | v0.53.0 | Detect non-UTF-8 HTML encoding | Bunny docs are UTF-8; not needed |
| Third-party retry libs (e.g., `cenkalti/backoff`) | — | Pre-built backoff strategies | Adds a transitive dep with no stdlib equivalent; Phase 1 retry logic is ~80 lines and is core enough to own |

**Installation (single command):**
```bash
go get golang.org/x/net/html@latest
go mod tidy
```

This adds **two** lines to `go.mod` (`require golang.org/x/net v0.53.0` plus the indirect `golang.org/x/text` it pulls). `go.sum` will gain entries for both.

**Version verification (run before committing the dep):**
```bash
go list -m -versions golang.org/x/net | tail -3
```

## Architecture Patterns

### Recommended Project Structure

```
internal/
├── httputil/                       # NEW — bounded reads + transport middleware
│   ├── bounded.go                  # BoundedRead, ErrTruncated, MaxBodySize
│   ├── bounded_test.go             # TEST-01
│   ├── ratelimit.go                # tokenBucket (per-host map), envBurst/envRate parsers
│   ├── ratelimit_test.go           # bucket math + per-host isolation
│   ├── retry.go                    # RetryTransport, parseRetryAfter, fullJitter
│   ├── retry_test.go               # TEST-02 partial (stand-alone retry behavior)
│   ├── transport.go                # NewTransport(base, opts) — composes rate + retry
│   ├── transport_test.go           # TEST-02 (composed behavior, mock RoundTripper)
│   └── ci.go                       # IsCI(env func(string)string) bool
├── readme/
│   ├── ssr.go                      # MODIFIED — DOM walker + regex fallback + shape hash
│   ├── ssr_test.go                 # NEW — TEST-06
│   └── testdata/
│       ├── well-formed.html
│       ├── ssr-missing.html        # forces regex fallback
│       ├── malformed.html          # broken markup → both fail
│       └── shape-changed.html      # ssr present but missing top-level keys
├── credentials/
│   ├── select.go                   # MODIFIED — add IsCI gate before darwin/keychain
│   ├── select_test.go              # MODIFIED — TEST-07 expansion
│   └── …
└── burrow/
    ├── app.go                      # MODIFIED — install httputil.NewTransport on App.HTTP
    ├── auth_cmd.go                 # MODIFIED (minor) — keep existing warning, ensure consistency
    ├── doctor_cmd.go               # MODIFIED — emit plaintext warning + CI notice
    ├── api_cmd.go                  # MODIFIED — replace io.ReadAll(resp.Body) at line 137
    ├── contracts_cmd.go            # MODIFIED — replace io.ReadAll at lines 187, 419 (and consider deleting the now-redundant fetchURL retry loop)
    ├── endpoints_cmd.go            # MODIFIED — replace io.ReadAll at line 294
    └── scrape_cmd.go               # MODIFIED — replace io.ReadAll at lines 417, 420, 450, 453
```

### Pattern 1: Stacked `http.RoundTripper` Middleware

**What:** Each layer is an `http.RoundTripper` that wraps another `RoundTripper`. The outermost layer is called first; the innermost calls the actual transport.

**When to use:** Any cross-cutting HTTP behavior (auth headers, rate limit, retry, logging, caching). Composes cleanly, testable in isolation by passing a mock inner `RoundTripper`.

**Order matters:**
- **Outer = RateLimitedTransport** — delays *before* the request is sent so retries also pay the rate-limit cost.
- **Inner = RetryTransport** — sees only successful "should I retry?" decisions; doesn't observe the rate-limit wait.
- **Innermost = base http.Transport** — actual TCP/TLS work. We `Clone()` `http.DefaultTransport` so we don't mutate global state.

```go
// Source: pattern is canonical in Go ecosystem; verified by golang.org/x/oauth2's transport stacking
func NewTransport(opts Options) http.RoundTripper {
    base := http.DefaultTransport.(*http.Transport).Clone()
    // Optional: tune base.TLSHandshakeTimeout, base.ResponseHeaderTimeout here
    retry := &RetryTransport{Base: base, Opts: opts.Retry}
    rate := &RateLimitedTransport{Base: retry, Opts: opts.Rate}
    return rate
}
```

### Pattern 2: Bounded Read via `io.LimitReader` + Post-Hoc Truncation Detection

**What:** Wrap `resp.Body` with `io.LimitReader(body, cap+1)`, read all of it, then check whether we actually saw `cap+1` bytes — if so, the source had more and we truncated.

**Why `cap+1`:** `io.LimitReader` is silent — it returns EOF at the limit, indistinguishable from the source ending exactly at the limit. Reading one byte past the cap lets us detect overflow without a special EOF check.

**Why not `http.MaxBytesReader`:** It's documented for **server-side request bodies only** (verified at pkg.go.dev) — it returns `*http.MaxBytesError` and signals the `ResponseWriter` to close. Not the right primitive on the client side.

```go
// Source: pattern from golang.org/x/oauth2/internal.transport (uses io.LimitReader for safety)
func BoundedRead(r io.Reader, cap int64) ([]byte, error) {
    if cap <= 0 {
        cap = DefaultMaxBodySize
    }
    lr := io.LimitReader(r, cap+1)
    b, err := io.ReadAll(lr)
    if err != nil {
        return nil, err
    }
    if int64(len(b)) > cap {
        return b[:cap], fmt.Errorf("%w: read at least %d bytes (cap %d)", ErrTruncated, len(b), cap)
    }
    return b, nil
}
```

### Pattern 3: HTML Tokenizer Walker (not full DOM Parse)

**What:** `golang.org/x/net/html.NewTokenizer(r)` returns a streaming tokenizer. Loop on `z.Next()`, dispatch on `TokenType`, extract `script` start tags, check attrs for `id="ssr-props"`, then read the next token (raw text/data) for the JSON.

**Why not `html.Parse`:** `Parse` builds a full DOM tree. For finding one `<script>` tag in a multi-megabyte HTML page, the tokenizer is ~10× faster and uses bounded memory. We don't need the tree.

**Token-walker recipe** (verified pattern from `golang.org/x/net/html` docs):

```go
// Source: golang.org/x/net/html v0.53.0 godoc + canonical scraper pattern
func extractDataInitialPropsHTML(htmlDoc []byte) ([]byte, error) {
    z := html.NewTokenizer(bytes.NewReader(htmlDoc))
    for {
        tt := z.Next()
        if tt == html.ErrorToken {
            if z.Err() == io.EOF {
                return nil, ErrSSRNotFound
            }
            return nil, z.Err()
        }
        if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
            continue
        }
        name, hasAttr := z.TagName()
        if string(name) != "script" || !hasAttr {
            continue
        }
        var initial []byte
        var isSSR bool
        for {
            k, v, more := z.TagAttr()
            switch string(k) {
            case "id":
                if string(v) == "ssr-props" {
                    isSSR = true
                }
            case "data-initial-props":
                initial = append(initial[:0], v...) // copy; tokenizer reuses backing array
            }
            if !more {
                break
            }
        }
        if isSSR && initial != nil {
            return initial, nil
        }
    }
}
```

**Critical:** `z.TagAttr()` returns slices that point into the tokenizer's internal buffer — they are reused. Always copy with `append([]byte{}, v...)` (or `string(v)` for strings) before storing.

**Decoding order:** `data-initial-props` value is HTML-attribute-encoded JSON. So:
1. Tokenizer returns `v` already HTML-attribute-decoded for entity references like `&quot;`. **Confirmed by reading the x/net/html source: `TagAttr` returns the unescaped value.** Verify in execution by running a unit test against a fixture containing `&quot;`.
2. If the tokenizer does NOT decode (defensive): apply `html.UnescapeString(string(v))` as the existing code does at `internal/readme/ssr.go:110`.
3. Then `json.Unmarshal` the result.

**Recommendation:** Apply `html.UnescapeString` defensively — it's idempotent on already-decoded text and costs nothing.

### Pattern 4: Token Bucket (Process-Local, Per-Host)

**What:** A `tokenBucket` struct holds: `tokens float64`, `last time.Time`, `rate float64` (tokens/sec), `burst float64`. Method `Wait(ctx)` advances the bucket based on elapsed wall time, and either consumes a token immediately or sleeps until one is available.

**Stdlib-pure implementation** (~40 lines; replaces the `golang.org/x/time/rate` dep we want to avoid):

```go
// Source: standard token-bucket pseudocode from Wikipedia + adapted from go-zero/core/limit
type tokenBucket struct {
    mu     sync.Mutex
    rate   float64       // tokens per second
    burst  float64       // bucket capacity
    tokens float64
    last   time.Time
    now    func() time.Time // injectable for tests
}

func (b *tokenBucket) Wait(ctx context.Context) error {
    b.mu.Lock()
    now := b.now()
    elapsed := now.Sub(b.last).Seconds()
    b.tokens = math.Min(b.burst, b.tokens+elapsed*b.rate)
    b.last = now
    if b.tokens >= 1 {
        b.tokens--
        b.mu.Unlock()
        return nil
    }
    needed := 1 - b.tokens
    waitFor := time.Duration((needed / b.rate) * float64(time.Second))
    b.mu.Unlock()
    t := time.NewTimer(waitFor)
    defer t.Stop()
    select {
    case <-ctx.Done():
        return ctx.Err()
    case <-t.C:
        b.mu.Lock()
        b.tokens-- // we earned a token while sleeping
        b.last = b.now()
        b.mu.Unlock()
        return nil
    }
}
```

**Per-host map** lives on `RateLimitedTransport`:

```go
type RateLimitedTransport struct {
    Base  http.RoundTripper
    Rate  float64
    Burst float64

    mu      sync.Mutex
    buckets map[string]*tokenBucket
    now     func() time.Time
}

func (t *RateLimitedTransport) limiterFor(host string) *tokenBucket {
    t.mu.Lock()
    defer t.mu.Unlock()
    if t.buckets == nil {
        t.buckets = map[string]*tokenBucket{}
    }
    if b, ok := t.buckets[host]; ok {
        return b
    }
    b := &tokenBucket{rate: t.Rate, burst: t.Burst, tokens: t.Burst, last: t.now(), now: t.now}
    t.buckets[host] = b
    return b
}
```

**Map never shrinks** — that's fine; `burrow` is short-lived and the host count per invocation is < 5 in practice (api.bunny.net, video.bunnycdn.com, storage.bunnycdn.com, docs.bunny.net, raw.githubusercontent.com or similar).

### Pattern 5: Method-Gated Retry Loop with Full-Jitter and Retry-After

**Method gate** (REQ STAB-03):
- Retry only if `req.Method ∈ {GET, HEAD, OPTIONS}` AND status ∈ `{429, 500, 502, 503, 504}`.
- Network errors (`err != nil` from `Base.RoundTrip`) — retry only on idempotent methods.

**Full-jitter formula** (AWS Architecture Blog, verified):
```
sleep = random(0, min(cap, base * 2^attempt))
```
- `base = 500ms`
- `cap = 60s`
- `attempt` is 0-indexed (first retry uses `attempt=0` → sleep ∈ [0, 500ms])
- Max 5 retries → 6 attempts total

**Retry-After takes precedence over jitter:**
- If response carries `Retry-After`, parse and use **the larger of** parsed-duration and computed jitter — but cap at the configured max (`60s`).
- Parser: `strconv.Atoi` first (delay-seconds), then `http.ParseTime` (HTTP-date), else fall back to jitter.

**Request body re-use:** A retried POST/PUT would need `req.GetBody` to reset the body — but we **don't retry non-idempotent methods**, so we never need this. Document in code comment.

**Context cancellation:** Sleep via `time.NewTimer` + `select{<-ctx.Done(), <-t.C}` (matches existing pattern in `contracts_cmd.go:476`).

### Pattern 6: Shape-Hash for SSR Top-Level Keys

**Goal:** Detect that ReadMe (the platform Bunny's docs sit on) restructured their SSR props in a way that breaks our `HubProps` struct mapping. Content changes are fine; structural changes need a warning.

**Algorithm:**
1. After successful `json.Unmarshal` into `HubProps`, derive presence map of *non-zero* top-level fields (or, more robustly, parse to `map[string]json.RawMessage` first and use **its** key set).
2. Sort keys alphabetically.
3. Concatenate as `key1:1,key2:1,...` (or marshal as a sorted-keys JSON object) → SHA256 → hex.
4. Compare to `expectedShapeHash` constant in `internal/readme/ssr.go`.
5. On mismatch: `fmt.Fprintf(os.Stderr, "Warning: Bunny docs SSR shape changed (got %s, expected %s) — sync may be incomplete\n", got, want)`. Continue parsing. Do not fail.

**Computing the baseline:** Add a `cmd/burrow-shape-baseline/` *test-only* helper, OR (cleaner) commit a fixture `internal/readme/testdata/well-formed.html` and write a test that fails with the actual hash printed — first run, copy hash into the constant, commit. **Recommend the test-fails-once approach** — it ties the baseline to a versioned fixture rather than a live network fetch.

### Anti-Patterns to Avoid

- **Don't mutate `http.DefaultTransport` in place.** Always `Clone()`. Other Go code in the same process (none today, but defensive) shares the default.
- **Don't use `io.ReadAll` on response bodies.** Even if you "trust" the server, an MITM or misconfiguration can blow up RAM.
- **Don't use a regex to extract HTML attributes.** The current code in `internal/readme/ssr.go` does this and it's exactly what STAB-04 fixes. Use the tokenizer; keep regex only as the fallback path.
- **Don't share the same `*tokenBucket` across hosts.** Per-host isolation is the whole point of the limiter.
- **Don't use `time.Sleep` inside a retry loop.** It can't be cancelled; use `time.NewTimer` + context select.
- **Don't read the response body twice.** Once `BoundedRead` returns, `resp.Body` is exhausted. If you need it for an error message *and* the success path, read once into a buffer.
- **Don't wrap `errors.Is(err, io.EOF)` around bounded reads** — `BoundedRead` only returns `ErrTruncated` on overflow, not EOF; an EOF inside the cap is a legitimate read.
- **Don't bypass the new transport via `&http.Client{}` literals.** Every `httpClient = &http.Client{}` fallback in command code (e.g., `api_cmd.go:99`, `contracts_cmd.go:174`, `scrape_cmd.go:114`, `scrape_cmd.go:218`) becomes a stability hole — these MUST default to `deps.HTTP` and never construct a bare client.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| HTML parsing | Manual `strings.Index` for tag/attr extraction (current `ssr.go`) | `golang.org/x/net/html.NewTokenizer` | Handles entity decoding, attribute order, quote variants, CDATA, comments — all the edge cases we'd otherwise reinvent badly |
| HTTP date parsing | Custom `time.Parse(layout, value)` with one layout | `http.ParseTime` | Accepts all 3 HTTP/1.1 date forms (RFC 1123, RFC 1123Z, ANSIC) in one call |
| HTTP middleware composition | A new bespoke "Doer chain" | `http.RoundTripper` interface stacking | Standard, testable, composes with anyone else's RoundTripper (and with `http.Client.Transport` directly) |
| Bounded reads | Manual byte counting in a `for` loop | `io.LimitReader(r, cap+1)` + post-hoc length check | Stdlib primitive, zero allocation, idiomatic |
| Sleep with cancellation | `time.Sleep` in a goroutine with channels | `time.NewTimer` + `select{<-ctx.Done(), <-t.C}` | Already in the codebase at `contracts_cmd.go:476`; cancellation is automatic |
| CI detection | Probing 8 different env vars | `IsCI()` checking just `CI=true` and `GITHUB_ACTIONS=true` | REQ STAB-06 specifies exactly these two; matches GitHub Actions and most other CI providers (which all set `CI=true`) |

**Could-hand-roll-it-but-shouldn't-yet:** Token bucket. Even though `golang.org/x/time/rate` is canonical, the rate-limiter we need is ~40 lines of stdlib Go and adding *another* x/* dep needs explicit approval (see Open Questions §1). If approval comes, swap our home-grown bucket for `rate.Limiter` in a follow-up.

**Key insight:** The Go HTTP ecosystem has converged on `RoundTripper` middleware as *the* extension pattern (oauth2, opentelemetry, retryhttp, hashicorp/go-cleanhttp all use it). Building a parallel "Doer chain" in `internal/bunny` would fight the grain. We already have `Doer` for narrow client wrapping — keep it; install transport middleware *underneath* `http.Client` via `Client.Transport`.

## Runtime State Inventory

This phase is pure code/config; no rename, no migration, no stored-data shape change. The categories are addressed for completeness:

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| Stored data | None — verified by reading the four state files this project writes (config.json, contract.json, credentials.json, scrape-queue.json). None embed transport behavior or rate-limit configuration. | None |
| Live service config | None — no external service is configured by `burrow`; we only *call* APIs. Bunny.net dashboard, GitHub repo, Homebrew tap (Phase 5) are unaffected. | None |
| OS-registered state | None — `burrow` registers nothing with launchd, systemd, Task Scheduler, pm2, etc. The `security`/`secret-tool`/`pass`/`reg` invocations leave behind only the `bunny_api_key` secret entry, which Phase 1 doesn't rename. | None |
| Secrets / env vars | New env vars introduced (read-only): `BURROW_MAX_RESPONSE_SIZE`, `BURROW_RATE_LIMIT`, `BURROW_RATE_BURST`. Existing env vars consumed (read-only): `CI`, `GITHUB_ACTIONS`, `BURROW_CREDENTIAL_STORE`. No secret keys are renamed; the credential `bunny_api_key` keeps its name. | None — document new env vars in README during this phase |
| Build artifacts / installed packages | `go.mod` and `go.sum` will gain `golang.org/x/net` (and indirect `golang.org/x/text`). Anyone with a stale `go.sum` will see a one-time `go mod tidy` diff. The existing `bin/burrow` binary is rebuilt on `make build` so no stale artifact issue. | One-time `go mod tidy` after the dep is added |

## Common Pitfalls

### Pitfall 1: `io.LimitReader` is silent at the cap
**What goes wrong:** Code reads response, sees `n` bytes ≤ cap, assumes the body fit. Actually it was truncated to exactly `cap` bytes and the rest was discarded.
**Why it happens:** `LimitReader` returns EOF at the limit indistinguishably from the source ending.
**How to avoid:** Always limit to `cap+1`, then check `len(b) > cap` after read.
**Warning signs:** Tests with body sizes exactly equal to `cap` pass when they should fail.

### Pitfall 2: HTML tokenizer's attribute slices are reused
**What goes wrong:** Storing `v` from `z.TagAttr()` into a slice/struct works at first, then later iterations overwrite it.
**Why it happens:** `Tokenizer` reuses an internal buffer for performance (documented in x/net/html godoc).
**How to avoid:** Always copy: `string(v)` or `append([]byte(nil), v...)` before retaining.
**Warning signs:** Last-attribute-wins behavior; corrupted strings in collected results.

### Pitfall 3: Per-host bookkeeping leaks if hosts are unbounded
**What goes wrong:** `map[string]*tokenBucket` grows for every distinct host hit; long-running daemon eats RAM.
**Why it happens:** Map never shrinks.
**How to avoid:** Acceptable for `burrow` because each invocation is short-lived (CLI process exits). **Document this assumption in `ratelimit.go` comment.** If the CLI ever becomes a daemon, add a TTL eviction.
**Warning signs:** Long-running test loops, integration tests against many synthetic hosts.

### Pitfall 4: Retry-After parsing order matters
**What goes wrong:** Trying `http.ParseTime` first on `"5"` → fails, then trying `strconv.Atoi` → succeeds, but extra wasted parse work and confusing error logs.
**Why it happens:** `http.ParseTime` rejects integer strings cleanly but produces a long-ish error.
**How to avoid:** Try `strconv.Atoi` first (delay-seconds is the common case), then `http.ParseTime`, then fall back to computed backoff.
**Warning signs:** None functional, but unit-test both orders to confirm correctness.

### Pitfall 5: Mutating `http.DefaultTransport`
**What goes wrong:** Tuning `TLSHandshakeTimeout` on `http.DefaultTransport.(*http.Transport)` mutates the global; tests that run in parallel and use stdlib HTTP elsewhere see surprises.
**Why it happens:** Easy to forget to `.Clone()`.
**How to avoid:** Always `http.DefaultTransport.(*http.Transport).Clone()` (already done correctly in `contracts_cmd.go:268`).
**Warning signs:** Test order-dependence, "works locally fails in CI" with HTTP timeout symptoms.

### Pitfall 6: HTML entity-decoding the SSR JSON twice (or not at all)
**What goes wrong:** Unmarshaling `{"foo":"bar &amp; baz"}` either fails (raw `&amp;` not in JSON) or produces a string with `&amp;amp;` (decoded twice).
**Why it happens:** `html.UnescapeString` is **not** idempotent on JSON contexts where `&` is the encoded form — but it *is* idempotent on `&amp;`. Confusion arises.
**How to avoid:** Decode HTML entities **once** at the attribute layer (tokenizer may or may not, depending on version). Defensive: always call `html.UnescapeString` once on the extracted attribute string before `json.Unmarshal`. Test against a fixture with `&quot;` and `&amp;` in the JSON.
**Warning signs:** "invalid character '&'" JSON unmarshal errors; or string fields with literal `&amp;` substrings.

### Pitfall 7: Existing `fetchURL` retry loop in `contracts_cmd.go` becomes redundant
**What goes wrong:** After installing `RetryTransport`, the manual retry loop at `contracts_cmd.go:386-403` retries on top of transport-level retries → up to 5 × 3 = 15 attempts.
**Why it happens:** Forgot to delete the now-redundant logic.
**How to avoid:** Plan a task to delete `fetchURL`/`fetchURLOnce`/`shouldRetryFetch`/`backoff`/`sleepWithContext` from `contracts_cmd.go` once the new transport is wired in. Replace `fetchURL(...)` call sites with a direct `httpClient.Do(req)` + `httputil.BoundedRead`.
**Warning signs:** Sync taking unusually long; over-retrying on transient errors.

### Pitfall 8: Doctor's tool-availability list will lie in CI
**What goes wrong:** Doctor reports `security: yes` on a CI macOS runner, but our SelectStore now skips it due to `CI=true` → confusing UX.
**Why it happens:** Tool availability and tool-use are now decoupled.
**How to avoid:** In doctor output, add a "CI mode active (CI=true)" line and a follow-up "Skipping macOS Keychain — use BUNNY_API_KEY env var" line when `IsCI()` is true.
**Warning signs:** User opens issue: "doctor says I have keychain but burrow doesn't use it."

## Code Examples

Verified patterns from official sources or directly inspected source.

### §1 — Bounded body read (drop-in replacement for `io.ReadAll(resp.Body)`)

```go
// Source: golang.org/x/oauth2 uses an equivalent pattern; io.LimitReader is stdlib
// File: internal/httputil/bounded.go (NEW)
package httputil

import (
    "errors"
    "fmt"
    "io"
    "os"
    "strconv"
)

const DefaultMaxBodySize int64 = 100 * 1024 * 1024 // 100 MB

var ErrTruncated = errors.New("response body exceeded size limit")

// MaxBodySize returns the configured cap (env override or default).
func MaxBodySize(env func(string) string) int64 {
    if env == nil {
        env = os.Getenv
    }
    if v := env("BURROW_MAX_RESPONSE_SIZE"); v != "" {
        if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
            return n
        }
    }
    return DefaultMaxBodySize
}

// BoundedRead reads up to cap bytes from r. If the source has more,
// it returns the truncated bytes and an error wrapping ErrTruncated.
func BoundedRead(r io.Reader, cap int64) ([]byte, error) {
    if cap <= 0 {
        cap = DefaultMaxBodySize
    }
    b, err := io.ReadAll(io.LimitReader(r, cap+1))
    if err != nil {
        return nil, err
    }
    if int64(len(b)) > cap {
        return b[:cap], fmt.Errorf("%w: read at least %d bytes (cap %d)", ErrTruncated, len(b), cap)
    }
    return b, nil
}
```

**Caller pattern:**
```go
// Replace: respBody, err := io.ReadAll(resp.Body)
respBody, err := httputil.BoundedRead(resp.Body, httputil.MaxBodySize(a.Env))
if err != nil {
    if errors.Is(err, httputil.ErrTruncated) {
        return cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("response too large: %w", err)}
    }
    return err
}
```

### §2 — Error-path body read (CONCERNS.md cites these as ignored-error sites)

For error-path reads at `contracts_cmd.go:187`, `scrape_cmd.go:417`, `scrape_cmd.go:450`, the existing `_, _ = io.ReadAll(resp.Body)` pattern is *intentionally* lossy (we just want a snippet for an error message). Bound them but ignore the truncation error:

```go
// Best-effort error body for diagnostic message; truncation is fine.
b, _ := httputil.BoundedRead(resp.Body, 4*1024) // 4 KB is plenty for an error snippet
return cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("fetch %s: %s (%s)", url, resp.Status, strings.TrimSpace(string(b)))}
```

### §3 — Retry-After parsing (delay-seconds OR HTTP-date)

```go
// Source: http.ParseTime semantics from pkg.go.dev/net/http#ParseTime
// File: internal/httputil/retry.go (NEW)
func parseRetryAfter(h string, now time.Time) (time.Duration, bool) {
    h = strings.TrimSpace(h)
    if h == "" {
        return 0, false
    }
    if n, err := strconv.Atoi(h); err == nil && n >= 0 {
        return time.Duration(n) * time.Second, true
    }
    if t, err := http.ParseTime(h); err == nil {
        d := t.Sub(now)
        if d < 0 {
            d = 0
        }
        return d, true
    }
    return 0, false
}
```

### §4 — Retry transport with method-gating + full-jitter

```go
// Source: AWS Architecture Blog "Exponential Backoff and Jitter" — full-jitter formula
// File: internal/httputil/retry.go (NEW)
type RetryOptions struct {
    MaxRetries int           // default 5
    BaseDelay  time.Duration // default 500ms
    MaxDelay   time.Duration // default 60s
    Now        func() time.Time
    Rand       *rand.Rand // injected; nil → use a package-level seeded one
}

type RetryTransport struct {
    Base http.RoundTripper
    Opts RetryOptions
}

var retryableMethods = map[string]bool{
    http.MethodGet: true, http.MethodHead: true, http.MethodOptions: true,
}

var retryableStatuses = map[int]bool{
    429: true, 500: true, 502: true, 503: true, 504: true,
}

func (t *RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    base := t.Base
    if base == nil {
        base = http.DefaultTransport
    }
    if !retryableMethods[req.Method] {
        return base.RoundTrip(req) // POST/PUT/PATCH/DELETE: pass through, never retry
    }

    maxRetries := t.Opts.MaxRetries
    if maxRetries <= 0 {
        maxRetries = 5
    }
    base500 := t.Opts.BaseDelay
    if base500 <= 0 {
        base500 = 500 * time.Millisecond
    }
    cap := t.Opts.MaxDelay
    if cap <= 0 {
        cap = 60 * time.Second
    }
    now := t.Opts.Now
    if now == nil {
        now = time.Now
    }

    var resp *http.Response
    var err error
    for attempt := 0; attempt <= maxRetries; attempt++ {
        resp, err = base.RoundTrip(req)
        if err == nil && !retryableStatuses[resp.StatusCode] {
            return resp, nil
        }
        if attempt == maxRetries {
            return resp, err // last attempt — surface as-is
        }

        // Compute sleep
        sleep := fullJitter(base500, cap, attempt, t.Opts.Rand)
        if resp != nil {
            if d, ok := parseRetryAfter(resp.Header.Get("Retry-After"), now()); ok {
                if d > sleep {
                    sleep = d
                }
                if sleep > cap {
                    sleep = cap
                }
            }
            // Important: drain & close body before retry to free the connection.
            io.Copy(io.Discard, resp.Body)
            resp.Body.Close()
        }

        select {
        case <-req.Context().Done():
            return nil, req.Context().Err()
        case <-time.After(sleep):
        }
    }
    return resp, err
}

func fullJitter(base time.Duration, cap time.Duration, attempt int, rng *rand.Rand) time.Duration {
    // sleep = random(0, min(cap, base * 2^attempt))
    expo := time.Duration(float64(base) * math.Pow(2, float64(attempt)))
    if expo > cap {
        expo = cap
    }
    if rng == nil {
        return time.Duration(rand.Int63n(int64(expo) + 1))
    }
    return time.Duration(rng.Int63n(int64(expo) + 1))
}
```

### §5 — DOM-walker SSR extraction (replaces string-search in ssr.go)

```go
// Source: golang.org/x/net/html v0.53.0 godoc; canonical scraper pattern
// File: internal/readme/ssr.go (REWRITE of extractDataInitialProps)
import "golang.org/x/net/html"

func extractDataInitialPropsHTML(htmlDoc []byte) ([]byte, error) {
    if len(htmlDoc) == 0 {
        return nil, errors.New("HTML is empty")
    }
    z := html.NewTokenizer(bytes.NewReader(htmlDoc))
    for {
        tt := z.Next()
        if tt == html.ErrorToken {
            if errors.Is(z.Err(), io.EOF) {
                return nil, errors.New(`ssr-props script tag not found (id="ssr-props")`)
            }
            return nil, z.Err()
        }
        if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
            continue
        }
        name, hasAttr := z.TagName()
        if string(name) != "script" || !hasAttr {
            continue
        }
        var initial string
        var isSSR bool
        for {
            k, v, more := z.TagAttr()
            switch string(k) {
            case "id":
                if string(v) == "ssr-props" {
                    isSSR = true
                }
            case "data-initial-props":
                initial = string(v) // string() copies; safe across iterations
            }
            if !more {
                break
            }
        }
        if isSSR && initial != "" {
            decoded := html.UnescapeString(initial)
            decoded = strings.TrimSpace(decoded)
            if decoded == "" {
                return nil, errors.New("ssr-props data attribute is empty")
            }
            return []byte(decoded), nil
        }
    }
}

// Public entry: try DOM walker, fall back to existing regex/string extractor on failure.
func extractDataInitialProps(htmlDoc []byte) ([]byte, error) {
    if b, err := extractDataInitialPropsHTML(htmlDoc); err == nil {
        return b, nil
    }
    // Fallback: keep the old string-search implementation, renamed.
    return extractDataInitialPropsRegex(htmlDoc)
}
```

### §6 — SSR shape-hash check

```go
// File: internal/readme/ssr.go (NEW)
const expectedShapeHash = "TODO_BAKE_FROM_FIXTURE_HASH" // populated by test on first run

var topLevelKeys = []string{"apiDefinitions", "sidebar", "document", "oasPublicUrl", "reqUrl"}

func ShapeHash(raw []byte) (string, error) {
    var m map[string]json.RawMessage
    if err := json.Unmarshal(raw, &m); err != nil {
        return "", err
    }
    keys := make([]string, 0, len(m))
    for k := range m {
        keys = append(keys, k)
    }
    sort.Strings(keys)
    h := sha256.New()
    for _, k := range keys {
        h.Write([]byte(k))
        h.Write([]byte{0})
    }
    return hex.EncodeToString(h.Sum(nil)), nil
}

// CheckShape compares the live raw SSR JSON against the baked baseline.
// Returns (changed, gotHash, err). On `changed=true`, caller emits a stderr warning
// and continues (no error returned for shape drift alone).
func CheckShape(raw []byte) (changed bool, got string, err error) {
    got, err = ShapeHash(raw)
    if err != nil {
        return false, "", err
    }
    return got != expectedShapeHash, got, nil
}
```

**Caller** (in `contracts_cmd.go` after `readme.ParseInitialProps`):
```go
if changed, got, err := readme.CheckShape(rawSSR); err == nil && changed {
    fmt.Fprintf(a.Err, "Warning: Bunny docs SSR shape changed (got %s, expected %s) — sync may be incomplete\n", got, readme.ExpectedShapeHash())
}
```

### §7 — CI detection helper

```go
// File: internal/credentials/ci.go (NEW) — also reusable from doctor_cmd
package credentials

func IsCI(env func(string) string) bool {
    if env == nil {
        return false
    }
    return env("CI") == "true" || env("GITHUB_ACTIONS") == "true"
}
```

**SelectStore gate** (modify `select.go:30`):
```go
case "darwin":
    if IsCI(env) {
        // Fall through to file store; see doctor for guidance.
        break
    }
    if hasExe(opts.Runner, "security") {
        return KeychainStore{Runner: opts.Runner, Service: "burrow"}
    }
```

### §8 — App-level transport installation

```go
// File: internal/burrow/app.go (MODIFY NewApp)
func NewApp(build BuildInfo) *App {
    a := &App{
        Build: build,
        Out:   os.Stdout,
        Err:   os.Stderr,
        In:    os.Stdin,
        Now:   time.Now,
        GOOS:  runtime.GOOS,
        Env:   os.Getenv,
        UserConfigDir: os.UserConfigDir,
        Exec:  executil.OSRunner{},
    }
    a.HTTP = &http.Client{
        Timeout:   30 * time.Second,
        Transport: httputil.NewTransport(httputil.Options{
            Rate:  httputil.RateLimitOptions{Rate: httputil.EnvRate(a.Env), Burst: httputil.EnvBurst(a.Env)},
            Retry: httputil.RetryOptions{},
        }),
    }
    return a
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `io.ReadAll(resp.Body)` everywhere | `io.LimitReader` + post-hoc length check (or `httputil.BoundedRead` wrapper) | Always best practice; codebase is the outlier | Prevents memory exhaustion DoS |
| `io.LimitReader` for client bodies | (unchanged) | Stable since Go 1.0 | Trust this; `http.MaxBytesReader` is **server-only** despite the tempting name |
| Custom retry loops in command code | `http.RoundTripper` middleware composition | Standard Go since `net/http` reorganization (Go 1.0) | Centralizes cross-cutting HTTP concerns; testable in isolation |
| `time.Sleep` for retry delays | `time.NewTimer` + `select{<-ctx.Done(), <-t.C}` | Context plumbing standard since Go 1.7 | Cancelable; no goroutine leak on shutdown |
| String-search HTML extraction | `golang.org/x/net/html` tokenizer/parser | Always; `x/net/html` predates Go 1.0 | Robust to attribute-order, quoting, entity-encoding variants |
| Deterministic exponential backoff | Full-jitter exponential backoff | AWS Architecture Blog (2015) — now ~standard advice | Eliminates retry-storm clustering against shared upstream |
| Single-format HTTP date parsing | `http.ParseTime` (handles RFC 1123, 1123Z, ANSIC) | Stable since Go 1.0 | One call, all forms |

**Deprecated/outdated in this codebase:**
- `internal/burrow/contracts_cmd.go:386-403` — manual retry loop (`fetchURL`, `shouldRetryFetch`, `backoff`). After Phase 1, delete this and let `RetryTransport` do the work.
- `internal/readme/ssr.go:73-116` — string-search SSR extraction. Becomes the *fallback* path; primary path is the tokenizer.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | All build/test | ✓ | 1.26.2 (system) — meets ≥1.21 | — |
| `gofmt` | CI format gate | ✓ | bundled with Go | — |
| `make` | Local build/test | ✓ | GNU Make | `go test ./...` directly |
| `golang.org/x/net/html` | STAB-04 | Will be added | v0.53.0 (Apr 2026, verified at pkg.go.dev) | None — no other Go HTML parser of comparable quality exists |
| Network access (`go.dev`, proxy.golang.org) | One-time `go get` | ✓ (assumed; `.gocache/` exists) | — | `GOPROXY=direct` if proxy down |
| `security` (macOS Keychain CLI) | Cred store on macOS | n/a (Linux dev box) | — | secret-tool / pass / file |
| `secret-tool` | Cred store on Linux | unknown — `command -v secret-tool` should be checked at execution | — | pass / file |

**Missing dependencies with no fallback:** None for Phase 1 work. (Bunny rate-limit empirical validation in Open Questions §3 requires a Bunny account/test endpoint, but is documented as a follow-up — not a Phase 1 plan blocker.)

**Missing dependencies with fallback:** macOS-specific cred-store testing requires a macOS runner (handled by CI matrix; local dev tests use `fakeRunner` already).

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` (Go 1.21) |
| Config file | none (standard `*_test.go` discovery) |
| Quick run command | `go test -run TestX -count=1 ./internal/httputil/` (per-package iteration) |
| Full suite command | `go test -race -count=1 ./...` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| STAB-01 / TEST-01 | `BoundedRead` reads under cap, returns `ErrTruncated` at cap, handles zero-length, propagates context cancellation | unit (table-driven) | `go test -run TestBoundedRead -count=1 ./internal/httputil/` | ❌ Wave 0 |
| STAB-02 / TEST-02 | `RetryTransport` retries 429 with `Retry-After: 5` (int), `Retry-After: <HTTP-date>`, 5xx with full-jitter (deterministic via injected `*rand.Rand`); per-host limiter isolation; POST never retries | unit + mock RoundTripper | `go test -run "TestRetryTransport|TestRateLimitedTransport" -count=1 ./internal/httputil/` | ❌ Wave 0 |
| STAB-02 (rate limit) | `tokenBucket.Wait` consumes tokens in order, refills at rate, blocks until token available, respects context cancellation | unit (deterministic time via injected `now func`) | `go test -run TestTokenBucket -count=1 ./internal/httputil/` | ❌ Wave 0 |
| STAB-03 | POST/PUT/PATCH/DELETE bypass retry loop entirely (single attempt observed by mock) | unit | `go test -run TestRetryTransport_MethodGate -count=1 ./internal/httputil/` | ❌ Wave 0 |
| STAB-04 / TEST-06 | Tokenizer extracts `data-initial-props` from well-formed page; falls back to regex on missing/malformed; emits shape-change warning when top-level keys differ | fixture-driven unit | `go test -run "TestSSR" -count=1 ./internal/readme/` | ❌ Wave 0 (need testdata/) |
| STAB-04 (shape) | `ShapeHash` is stable across content changes, sensitive to key add/remove | unit | `go test -run TestShapeHash -count=1 ./internal/readme/` | ❌ Wave 0 |
| STAB-05 | `auth login` emits stderr warning when store is `file`; `doctor` reports `Credential store: file (security WARNING — install secret-tool/pass/keyring for OS-native storage)` | integration (existing pattern w/ `bytes.Buffer` for `app.Err`) | `go test -run "TestAuthLogin_FilePlaintextWarning\|TestDoctor_FilePlaintextWarning" -count=1 ./internal/burrow/` | ❌ Wave 0 |
| STAB-06 | When `CI=true`, `SelectStore` returns `file` even on darwin with `security` available; doctor prints CI-mode notice and `BUNNY_API_KEY` recommendation | unit (extends `select_test.go`) + integration | `go test -run "TestSelectStore_CISkipsKeychain\|TestDoctor_CINotice" -count=1 ./internal/credentials/ ./internal/burrow/` | ❌ Wave 0 |
| TEST-07 | Per-backend failure: keychain unavailable → file fallback; secret-tool exit 1 → propagates error; pass not installed → file fallback; registry write failure → propagates error; file-store fallback warning emitted at login | unit (mock `executil.Runner`) + integration | `go test -count=1 ./internal/credentials/ ./internal/burrow/` | Partial — extend existing `select_test.go` |

### Sampling Rate
- **Per task commit:** `go test -count=1 ./internal/httputil/ ./internal/readme/ ./internal/credentials/ ./internal/burrow/` (≈ 5 s on this codebase)
- **Per wave merge:** `go test -race -count=1 ./...`
- **Phase gate:** `go test -race -count=1 ./...` AND `gofmt -l .` (must be empty) AND `go vet ./...` AND `go build ./...` all green before `/gsd:verify-work`

### Wave 0 Gaps (must be created before requirement-bearing tasks)
- [ ] `internal/httputil/bounded.go` + `bounded_test.go` — TEST-01
- [ ] `internal/httputil/ratelimit.go` + `ratelimit_test.go` — TEST-02 (limiter portion)
- [ ] `internal/httputil/retry.go` + `retry_test.go` — TEST-02 (retry portion)
- [ ] `internal/httputil/transport.go` + `transport_test.go` — TEST-02 (composed)
- [ ] `internal/httputil/ci.go` (or `internal/credentials/ci.go`) — used by STAB-06 tests
- [ ] `internal/readme/ssr_test.go` — TEST-06
- [ ] `internal/readme/testdata/well-formed.html` — captured from a known-good Bunny docs fetch (commit as fixture; the file is the spec)
- [ ] `internal/readme/testdata/ssr-missing.html` — synthetic: HTML without the `<script id="ssr-props">` tag
- [ ] `internal/readme/testdata/malformed.html` — synthetic: broken markup (unterminated tag, etc.) to verify graceful failure
- [ ] `internal/readme/testdata/shape-changed.html` — synthetic: SSR present but top-level key `apiDefinitions` removed → shape hash differs
- [ ] `internal/credentials/select_test.go` extension — `TestSelectStore_CISkipsKeychain`, `TestSelectStore_FailureModes`
- [ ] `internal/burrow/auth_cmd_test.go` (may exist; verify) — assert plaintext warning text on stderr buffer
- [ ] `internal/burrow/doctor_cmd_test.go` (may exist; verify) — assert WARNING text + CI-mode notice
- [ ] No new framework install — `go test` is already the canonical runner; no new test deps

## Risk Surface

### Plan-time-undecidable risks (deferred to execution)

1. **Bunny.net actual rate-limit threshold.** Official docs 404'd; the 5 req/sec default in CONTEXT.md is conservative. Empirical validation requires hitting a real Bunny endpoint with a test API key and measuring when 429s start. **Recommend**: add a follow-up task in Phase 1 to record observed Bunny rate-limit behavior in a `docs/bunny-rate-limits.md` note (or in CHANGELOG once Phase 5's CHANGELOG.md exists). If Bunny turns out to allow 50 req/sec, users can `BURROW_RATE_LIMIT=20 burrow contracts sync` immediately — the env var is already there.

2. **Bunny SSR shape stability cadence.** We bake a baseline hash from a fixture, but Bunny/ReadMe may restructure on any deploy. **Mitigation**: warn-and-continue (per CONTEXT.md decision), not error. Users see the warning and either re-run later, file an issue, or open a PR updating the baseline.

3. **Per-host map growth in long-lived processes.** Burrow is a CLI; this is fine today. If the codebase ever grows a daemon mode or a long-lived analyzer subprocess, the map needs TTL eviction.

### Observability for users

To make rate limiter behavior visible without adding telemetry:

- **Verbose mode (`-v` flag, already present in `api_cmd.go`):** when set, log to stderr `Waiting for rate limit (host=api.bunny.net, available=0.3 tokens)` before each `Wait()` that exceeds 100ms.
- **`burrow doctor` should report:** `Rate limit: 5 req/s burst 10 (env: BURROW_RATE_LIMIT, BURROW_RATE_BURST)` so users know the configured limits and how to override.
- **Retry log line on -v:** `Retrying %s %s after %s (attempt %d/%d, status=%d)` — match style of existing `> %s %s\n` debug line.

### Patterns NOT to break

- **`Doer` interface in `internal/bunny/client.go`** — keep as-is. `bunny.Client` is the narrow per-request adapter; transport middleware lives *underneath* `http.Client.Transport`, not at the `Doer` level. **Don't** push retry/rate-limit into `Doer` — that breaks composability with `http.Client`.
- **Sentinel error pattern** — `var ErrTruncated = errors.New(...)` mirrors existing `var ErrNotFound = errors.New("credential not found")`. Always check with `errors.Is`.
- **Conditional-compilation file naming** — `*_linux.go`, `*_darwin.go`, `*_windows.go`. Don't put platform-specific code in the shared `select.go`.
- **Atomic writes** — `tmp = path + ".tmp"; WriteFile; Rename`. Phase 1 doesn't write any new state files, but if you add one, follow this pattern.
- **gofmt enforcement** — every new `.go` file must `gofmt` clean. CI runs `test -z "$(gofmt -l .)"`.
- **App-injected dependencies** — `App.Out`, `App.Err`, `App.Env`, `App.Now`, `App.HTTP` are all injectable. Don't reach for `os.Stderr`/`os.Getenv`/`time.Now` directly inside command handlers; use the App fields. Same discipline applies to new files in `internal/httputil` — accept `now func() time.Time` and `env func(string) string` as constructor params for testability.
- **Existing `roundTripperFunc` in `internal/burrow/http_mock_test.go`** — reuse don't reinvent. Move it to `internal/httputil/testutil_test.go` only if a second package needs it; otherwise keep narrow.

## Concrete File / Line Targets (cross-referenced from CONCERNS.md)

### Unbounded `io.ReadAll(resp.Body)` to replace with `httputil.BoundedRead`:

| File | Line | Context | Replacement |
|------|------|---------|-------------|
| `internal/burrow/api_cmd.go` | 137 | Generic `api` command response body | `httputil.BoundedRead(resp.Body, httputil.MaxBodySize(a.Env))` |
| `internal/burrow/contracts_cmd.go` | 419 (inside `fetchURLOnce`) | `contracts sync` page fetch | Same (and consider deleting `fetchURL`/`fetchURLOnce` after transport handles retry) |
| `internal/burrow/endpoints_cmd.go` | 294 | `endpoints call` response body | Same |
| `internal/burrow/scrape_cmd.go` | 420 (inside `fetchText`) | sitemap.xml body | Same |
| `internal/burrow/scrape_cmd.go` | 453 (inside `fetchSnapshot`) | docs HTML snapshot | Same |
| `internal/burrow/contracts_cmd.go` | 190 | OpenAPI spec download | Same |

### Error-path `_, _ = io.ReadAll(resp.Body)` (CONCERNS.md "tech debt"):

| File | Line | Context | Replacement |
|------|------|---------|-------------|
| `internal/burrow/contracts_cmd.go` | 187 | Error-path body for HTTP 4xx/5xx message | `b, _ := httputil.BoundedRead(resp.Body, 4*1024)` (4 KB cap; truncation acceptable in error message) |
| `internal/burrow/scrape_cmd.go` | 417 | Same | Same |
| `internal/burrow/scrape_cmd.go` | 450 | Same | Same |

### `http.Client` construction sites (must use `deps.HTTP`, not bare `&http.Client{}`):

| File | Line | Current | Required Change |
|------|------|---------|-----------------|
| `internal/burrow/app.go` | 55 | `&http.Client{Timeout: 30 * time.Second}` | `&http.Client{Timeout: 30s, Transport: httputil.NewTransport(...)}` |
| `internal/burrow/api_cmd.go` | 99 | `httpClient = &http.Client{}` (fallback if `deps.HTTP == nil`) | Either: keep fallback but install transport on the new client, OR (cleaner) require `deps.HTTP` to never be nil |
| `internal/burrow/contracts_cmd.go` | 174 | Same fallback pattern | Same |
| `internal/burrow/contracts_cmd.go` | 258 | Same fallback pattern | Same |
| `internal/burrow/scrape_cmd.go` | 114 | Same fallback pattern | Same |
| `internal/burrow/scrape_cmd.go` | 218 | Same fallback pattern | Same |

### Credential warning emission sites:

| File | Line | Current | Required Change |
|------|------|---------|-----------------|
| `internal/burrow/auth_cmd.go` | 65-67 | Already emits `Warning: using file credential storage fallback (plaintext)...` on `auth login` when store is `file` | **Verify the warning fires; add test asserting it (TEST-07)** |
| `internal/burrow/doctor_cmd.go` | 41-45 | Reports `Credential store: <name>` flatly | Append `WARNING: plaintext storage — install secret-tool, keyring, or pass for OS-native storage` line when store is `file` |
| `internal/burrow/doctor_cmd.go` | new | n/a | If `IsCI(a.Env)` → emit `CI mode detected (CI=true or GITHUB_ACTIONS=true). For headless auth, set BUNNY_API_KEY env var.` |
| `internal/credentials/select.go` | 30-32 | `case "darwin": if hasExe(...) { return Keychain }` | Add `IsCI(env)` short-circuit before the `hasExe` check |

## Open Questions

### Question 1 — Adding `golang.org/x/time/rate` as a runtime dep
**What we know:** Phase requirements authorize *one* x/* dep (`x/net/html` for STAB-04). The CONTEXT.md says "stdlib only at runtime (current invariant)" and the PROJECT.md says "Pure stdlib, zero external Go deps — existing." `golang.org/x/time/rate` is the canonical Go token bucket and would save ~40 lines of in-house code.
**What's unclear:** Whether the user considers `golang.org/x` packages to be "still stdlib-spirit" (commonly considered "extended stdlib" since they're maintained by the Go team) or whether they're third-party. The CONCERNS.md and PROJECT.md don't differentiate.
**Recommendation:** **Default to in-house implementation** (~40 lines in `internal/httputil/ratelimit.go`) to honor the strict reading of the invariant. Surface this to the user during plan check and offer to swap for `x/time/rate` if they prefer; the swap is one-file and trivial to undo.

### Question 2 — Where should `IsCI()` live?
**What we know:** `SelectStore` (in `internal/credentials/select.go`) needs it. `doctorCommand` (in `internal/burrow/doctor_cmd.go`) needs it. Both packages currently import `internal/credentials`.
**What's unclear:** Whether to put it in `internal/credentials/ci.go` (closest to its primary user) or `internal/httputil/ci.go` (with the other env-var helpers added in this phase) or a new `internal/envutil/ci.go`.
**Recommendation:** `internal/credentials/ci.go` — colocate with its consumer; doctor already imports the credentials package, so no cycle. If a third consumer emerges later, promote to `internal/envutil`.

### Question 3 — Bunny rate-limit empirical validation
**What we know:** Bunny official rate-limit docs 404'd during STATE.md research. The 5 req/sec default in CONTEXT.md is "conservative."
**What's unclear:** Whether 5 req/sec is unnecessarily slow (and thus a UX papercut for `contracts sync` against 100+ doc pages → 20s minimum) or appropriately safe.
**Recommendation:** Land Phase 1 with the conservative default. **In a Phase 1 follow-up task** (separate from the STAB-* requirements): write a small benchmark script (`hack/measure-bunny-rate-limit.sh`?) that hits a known endpoint at increasing rates and finds where 429s start. Record the result in CHANGELOG (once Phase 5 introduces it) or in a developer note. Tighten the default if warranted.

### Question 4 — Should `RetryTransport` re-wrap a successfully-returned response with a fresh `Body`?
**What we know:** When we drain+close `resp.Body` before retrying, that response object is discarded. When we eventually return success, we return the *new* response with a fresh body, so this isn't an issue. When we return failure (max retries exhausted), we return the *last* response object — its body is still readable.
**What's unclear:** Is there a case where the caller of `RoundTrip` expects the body of an intermediate failed attempt? (Answer: No — `RoundTrip` returns only one `*Response`, and the caller never sees intermediate ones.)
**Recommendation:** Confirmed safe; document the body-drain behavior in code comment.

### Question 5 — Should we tighten `http.Transport` defaults at the same time?
**What we know:** CONCERNS.md flags "HTTP client timeout applies to entire request/response" as a fragile area. `http.Transport.TLSHandshakeTimeout` and `ResponseHeaderTimeout` can be tuned separately.
**What's unclear:** Whether tightening these is in-scope for Phase 1 (REQ STAB-02 mentions "conservative defaults" for backoff but not for the underlying transport).
**Recommendation:** Out of scope for Phase 1 — stick to REQ STAB-02 letter. The existing `http.Client.Timeout: 30s` covers the headline case. If tighter handshake timeouts are needed, file as a separate item under v2 hardening.

## Sources

### Primary (HIGH confidence)
- **Project codebase** (read in full during research): `internal/burrow/{app,auth_cmd,api_cmd,contracts_cmd,endpoints_cmd,scrape_cmd,doctor_cmd,commands,http_mock_test}.go`, `internal/credentials/{select,credentials,file_store,select_test}.go`, `internal/bunny/{client,client_test}.go`, `internal/readme/ssr.go`, `internal/executil/runner.go`, `go.mod`, `.github/workflows/ci.yml`, `.planning/{REQUIREMENTS,STATE,PROJECT}.md`, `.planning/codebase/{STACK,STRUCTURE,CONVENTIONS,CONCERNS,INTEGRATIONS,TESTING}.md`, `.planning/phases/01-http-stability-credential-hardening/01-CONTEXT.md`, `.planning/config.json`, root `CLAUDE.md`, root `AGENTS.md`.
- **`golang.org/x/net/html` v0.53.0** (verified at https://pkg.go.dev/golang.org/x/net/html, published Apr 2026) — tokenizer + parser API, attribute access semantics.
- **`net/http.MaxBytesReader` and `io.LimitReader` semantics** (verified at https://pkg.go.dev/net/http#MaxBytesReader) — confirms `MaxBytesReader` is server-only; `LimitReader` is silent at cap.
- **`net/http.ParseTime`** (verified at https://pkg.go.dev/net/http#TimeFormat) — accepts RFC 1123, RFC 1123Z, ANSIC for HTTP-date parsing.
- **AWS Architecture Blog "Exponential Backoff and Jitter"** (verified at https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/) — full-jitter formula `sleep = random(0, min(cap, base * 2^attempt))`.
- **`golang.org/x/time/rate.Limiter`** (verified at https://pkg.go.dev/golang.org/x/time/rate) — canonical Go token-bucket implementation; documented as goroutine-safe; per-host pattern is `map[host]*Limiter`.

### Secondary (MEDIUM confidence)
- General Go community convention that `RoundTripper` middleware stacking (rate → retry → base) is the idiomatic way to compose cross-cutting HTTP behavior — observable in `golang.org/x/oauth2`, `opentelemetry-go-contrib/instrumentation/net/http/otelhttp`, `hashicorp/go-cleanhttp`, etc.
- HTTP/1.1 `Retry-After` header semantics (RFC 7231 §7.1.3): integer-seconds OR HTTP-date.

### Tertiary (LOW confidence — flagged for empirical validation)
- **Bunny.net rate-limit threshold:** unverified; official docs 404'd. The 5 req/sec default is a conservative guess. Defer empirical validation to execution (Open Questions §3).
- **Bunny docs SSR script tag exact shape:** sourced from existing `internal/readme/ssr.go` extraction logic which presumably worked at the time the codebase was authored; live probe to docs.bunny.net during research returned no markup (likely SPA-loaded shell or anti-bot redirect). The well-formed test fixture must be captured from a real Bunny docs page during execution; do not assume the existing extractor matches today's HTML byte-for-byte.

## Metadata

**Confidence breakdown:**
- Standard stack (Go stdlib, x/net/html): **HIGH** — every primitive verified at pkg.go.dev with version + date.
- Architecture (RoundTripper stacking, bounded reads, tokenizer): **HIGH** — patterns are canonical and the codebase already has the seams (`Doer`, `roundTripperFunc`, `App.HTTP`).
- Concrete file/line targets: **HIGH** — read every file cited in CONCERNS.md.
- Pitfalls: **HIGH** for items 1–6 (verified mechanics); **MEDIUM** for item 8 (UX-flavored).
- Bunny rate-limit defaults: **LOW** — empirical validation deferred (documented in Risk Surface and Open Questions §3).
- SSR fixture authenticity: **LOW** — must be captured from a live Bunny docs page during execution, not assumed from existing code.

**Research date:** 2026-05-03
**Valid until:** 2026-06-03 (30 days; Go ecosystem here is stable, but Bunny docs/`x/net/html` may shift faster than that)
