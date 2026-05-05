---
phase: 01-http-stability-credential-hardening
plan: 04
subsystem: infra
tags: [http-transport, retry, full-jitter, retry-after, method-gating, backoff, stdlib-only, middleware-composition]

requires:
  - phase: 01-http-stability-credential-hardening
    provides: "RED test contract in internal/httputil/{retry_test.go,transport_test.go} (from 01-00)"
  - phase: 01-http-stability-credential-hardening
    provides: "RateLimitedTransport + RateLimitOptions from 01-02 (composed by NewTransport)"
provides:
  - "internal/httputil.RetryTransport: method-gated http.RoundTripper retry middleware (GET/HEAD/OPTIONS only, 429 + 5xx)"
  - "internal/httputil.RetryOptions: zero-value-friendly config for max retries / base / max delay / clock / RNG injection"
  - "internal/httputil.ParseRetryAfter: RFC 7231 §7.1.3 parser — integer-seconds first, HTTP-date second, past-date clamp"
  - "internal/httputil.FullJitter: AWS-canonical formula sleep=random(0, min(cap, base*2^attempt)), injectable *rand.Rand"
  - "internal/httputil.{DefaultMaxRetries=5, DefaultBaseDelay=500ms, DefaultMaxDelay=60s}: STAB-02 invariant constants"
  - "internal/httputil.Options: composable transport config (Base override + Rate + Retry)"
  - "internal/httputil.NewTransport: composed transport — RateLimited(outer) → Retry(inner) → cloned DefaultTransport"
affects: [01-06-callsite-migration, 01-07-auth-doctor-warnings]

tech-stack:
  added: []
  patterns:
    - "Method-gated retry: only idempotent methods (GET/HEAD/OPTIONS) retry; POST/PUT/PATCH/DELETE always pass through (STAB-03 invariant)"
    - "Defensive body-replay guard: req.Body != nil && req.GetBody == nil disables retries to avoid silently sending an empty body on a re-attempt (forward-looking)"
    - "Full-jitter exponential backoff using math/rand (NOT math/rand/v2 — Go 1.21 baseline) with a sync.Mutex-guarded package-level seeded RNG fallback"
    - "Retry-After honored via larger-of(jitter, parsed-after) clamped to MaxDelay; integer-seconds first, http.ParseTime fallback for HTTP-date"
    - "Context-aware sleep via time.NewTimer + select{<-ctx.Done(), <-t.C}; same idiom as internal/burrow/contracts_cmd.go:476-488"
    - "Zero-value-friendly options structs: Default* constants substitute when fields are <=0 or nil (matches RateLimitOptions pattern from 01-02)"
    - "Stacked RoundTripper middleware composition with optional Base override for testability (NewTransport(Options{Base: mockRT, Rate:..., Retry:...}))"
    - "Drain-and-close response bodies between retry attempts (io.Copy(io.Discard, resp.Body) + resp.Body.Close()) to release the underlying connection"

key-files:
  created:
    - internal/httputil/retry.go
    - internal/httputil/transport.go
    - .planning/phases/01-http-stability-credential-hardening/01-04-SUMMARY.md
  modified: []

key-decisions:
  - "ParseRetryAfter and FullJitter are exported (capital P / capital F) per the RED test contract (retry_test.go:18, 161); plan code-block used lowercase but the test is authoritative"
  - "Options struct exposes a Base http.RoundTripper field (not in the plan's code-block) per transport_test.go:19-22; tests inject a mock RoundTripper here, production callers leave it nil and NewTransport clones http.DefaultTransport"
  - "RateLimitedTransport composed via flat fields (Base/Rate/Burst/Now) — not Opts: RateLimitOptions{...} — to match the existing struct shape from 01-02"
  - "Defensive body-replay guard added even though POST/PUT/PATCH/DELETE never reach it today; protects future callers who pass non-replayable GET bodies (StreamReader, etc.)"
  - "Drain+close response body between retry attempts (after honoring Retry-After) to release the underlying connection — important on HTTP/1.1 keep-alive"
  - "Last-attempt path returns (resp, err) as-is so callers see the final upstream response or transport error verbatim — no synthetic ErrRetryExhausted wrapping"
  - "Defaults grouped in a single const block with explicit time.Duration types so gofmt aligns the block uniformly"

patterns-established:
  - "Stacked RoundTripper middleware: NewTransport(opts) returns rate(retry(base)) — outer=rate, inner=retry. New cross-cutting HTTP behavior should compose at this seam."
  - "Test-vs-plan precedence: when the RED test contract diverges from the plan code-block, the test is authoritative. Three deviations in this plan all flow from this rule."
  - "Stdlib-only retry/jitter primitives: this codebase will not import golang.org/x/time/rate or any retry library. RetryTransport + RateLimitedTransport stay in-house."

requirements-completed: [STAB-02, STAB-03, TEST-02]

duration: 9min
completed: 2026-05-03
---

# Phase 01 Plan 04: Retry Transport + NewTransport Composition Summary

**Method-gated http.RoundTripper retry middleware (GET/HEAD/OPTIONS on 429+5xx, full-jitter backoff, Retry-After honored) composed with the 01-02 rate limiter into a single NewTransport entry point — all stdlib, all behind injected clock/RNG seams.**

## Performance

- **Duration:** ~9 min
- **Started:** 2026-05-03T19:38:00Z
- **Completed:** 2026-05-03T19:47:00Z
- **Tasks:** 2 (both atomically committed)
- **Files created:** 2 (retry.go, transport.go)
- **Files modified:** 0

## Accomplishments

- Implemented `RetryTransport` as a method-gated `http.RoundTripper`: GET/HEAD/OPTIONS retry on 429/500/502/503/504; POST/PUT/PATCH/DELETE pass through unchanged (STAB-03). Network errors (`err != nil`) on retryable methods also retry; the last attempt surfaces `(resp, err)` verbatim.
- Implemented `ParseRetryAfter(h, now)` per RFC 7231 §7.1.3: integer-seconds first via `strconv.Atoi`, then HTTP-date via `http.ParseTime`. Past dates clamp to 0 with `ok=true`; empty / whitespace-only / negative-int / unparseable values return `(0, false)`.
- Implemented `FullJitter(base, cap, attempt, rng)` per AWS Architecture Blog: `sleep = random(0, min(cap, base * 2^attempt))`. Injectable `*rand.Rand` for deterministic tests; nil → package-level seeded `*rand.Rand` guarded by `sync.Mutex` (math/rand.Rand is not goroutine-safe).
- Added defensive body-replay guard: `req.Body != nil && req.GetBody == nil` disables retries (no GetBody = cannot re-send body = silently corrupting second attempt). Today only retryable methods hit the gate, but this protects forward-looking callers.
- Implemented `Options{Base, Rate, Retry}` and `NewTransport(opts)` composing `RateLimitedTransport(outer) → RetryTransport(inner) → opts.Base or cloned http.DefaultTransport`. Wrap order means retries pay the rate-limit cost — consistent with 01-CONTEXT.md §"Transport stacking order".
- All 14 RED retry/transport tests turned GREEN. Full `internal/httputil/...` test suite now compiles and passes (covers 01-00 RED scaffolding for plans 01-01, 01-02, and 01-04). Race-clean (`go test -race`). gofmt clean. `go vet` clean.
- Stdlib-only invariant preserved: `! grep -rn "golang.org/x/time/rate" internal/httputil/` is empty; `! grep -rn "math/rand/v2" internal/httputil/` is empty.

## Task Commits

Each task was committed atomically (per parallel-execution `--no-verify` discipline):

1. **Task 1: RetryTransport + ParseRetryAfter + FullJitter in `internal/httputil/retry.go`** — `1aaefba` (feat)
2. **Task 2: Options + NewTransport composition in `internal/httputil/transport.go`** — `1d76411` (feat)

_Note: Tasks were marked `tdd="true"` in the plan but the RED tests already existed (committed by 01-00); no separate test commit needed for this plan — both tasks are pure GREEN-state commits against the pre-existing RED contract._

## Files Created/Modified

### Created

- `internal/httputil/retry.go` (212 lines) — `RetryTransport` struct, `(t *RetryTransport).RoundTrip(req)`, `RetryOptions` struct, `ParseRetryAfter(h, now)`, `FullJitter(base, cap, attempt, rng)`, `DefaultMaxRetries`/`DefaultBaseDelay`/`DefaultMaxDelay` consts, `retryableMethods`/`retryableStatuses` maps, package-level `defaultRand` + `defaultRandMu`.
- `internal/httputil/transport.go` (43 lines) — `Options{Base, Rate, Retry}` struct, `NewTransport(opts) http.RoundTripper`. Wrap order documented inline.
- `.planning/phases/01-http-stability-credential-hardening/01-04-SUMMARY.md` — this file.

### Modified

None.

## Decisions Made

- **`ParseRetryAfter` and `FullJitter` are exported (capital P / capital F)** — the plan's code-block used lowercase (`parseRetryAfter`, `fullJitter`), but the RED tests at `retry_test.go:18`, `:31`, `:44`, `:62`, `:161` call the exported forms. The test contract is authoritative; the plan acknowledges this in the 01-02 SUMMARY ("the test file is authoritative").
- **`Options` struct exposes a `Base http.RoundTripper` field** — not in the plan's code-block, but the RED test at `transport_test.go:19-22` constructs `NewTransport(Options{Base: base, Rate: RateLimitOptions{...}})`. Production callers leave Base nil and `NewTransport` clones `http.DefaultTransport`; tests inject a mock RoundTripper to observe the post-middleware request stream without hitting the network. Adding the field costs nothing and keeps the test-only path off a separate constructor.
- **`RateLimitedTransport` composed via flat fields (`Base`, `Rate`, `Burst`, `Now`)** — not `Opts: RateLimitOptions{...}`. The plan code-block used the nested form, but 01-02 already shipped flat fields per the test contract there. Kept consistent.
- **Defensive body-replay guard added** even though POST/PUT/PATCH/DELETE never reach it (the method gate filters them first). Cost: 3 lines + 1 godoc comment. Benefit: future-proofs against a caller who passes a non-replayable streaming GET body. Documented inline so reviewers don't strip it as dead code.
- **Drain + close response body between retry attempts** — `io.Copy(io.Discard, resp.Body)` + `resp.Body.Close()`. Required on HTTP/1.1 keep-alive: an unconsumed body holds the underlying connection and prevents reuse. The mock `roundTripperFunc` in tests returns bodies wrapped via `io.NopCloser` so the drain is a no-op on the test path.
- **Last-attempt path returns `(resp, err)` as-is** — no `ErrRetryExhausted` wrapping. The caller sees the final upstream response (which they may want to inspect for the body, status code, or `Retry-After` header for telemetry) and the final transport error (which they may want to `errors.Is(err, syscall.ECONNRESET)`). A synthetic wrapper would lose information.
- **Default consts grouped with explicit `time.Duration` types** — `DefaultBaseDelay  time.Duration = 500 * time.Millisecond` rather than `DefaultBaseDelay = 500 * time.Millisecond`. With explicit types, gofmt aligns the block uniformly; without them, the untyped int const (`DefaultMaxRetries = 5`) breaks alignment.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Plan code-block used unexported `parseRetryAfter` / `fullJitter`; tests require exported forms**
- **Found during:** Task 1 (reading `internal/httputil/retry_test.go` before writing `retry.go`)
- **Issue:** The plan's Action step for Task 1 specified `func parseRetryAfter(h string, now time.Time) (time.Duration, bool)` (lowercase p) and `func fullJitter(base, cap time.Duration, attempt int, rng *rand.Rand) time.Duration` (lowercase f). The RED test calls `ParseRetryAfter` (capital P) at `retry_test.go:18`, `:31`, `:44`, `:62` and `FullJitter` (capital F) at `retry_test.go:161`. Following the plan literally would have left 4+1 RED tests still red (undefined symbols).
- **Fix:** Exported both functions: `ParseRetryAfter` and `FullJitter`. Updated `RetryTransport.RoundTrip` to call them via the exported names. Functionally identical to the plan's design; the only change is the leading capital letter.
- **Files modified:** `internal/httputil/retry.go`
- **Verification:** `go test -count=1 -run 'TestParseRetryAfter|TestFullJitter|TestRetryTransport_FullJitter' ./internal/httputil/` passes.
- **Committed in:** `1aaefba` (Task 1 commit)

**2. [Rule 1 - Bug] Plan's Options struct lacked the Base field; test injects mock RoundTripper through it**
- **Found during:** Task 2 (reading `internal/httputil/transport_test.go` before writing `transport.go`)
- **Issue:** Plan's Action step for Task 2 specified `type Options struct { Rate RateLimitOptions; Retry RetryOptions }` (no Base field) and `NewTransport(opts)` always cloning `http.DefaultTransport`. The RED test at `transport_test.go:19-22` constructs `NewTransport(Options{Base: base, Rate: RateLimitOptions{Rate: 1000, Burst: 1000}})` where `base` is a `roundTripperFunc` mock. Following the plan literally would have left `TestNewTransport_Composed` red — and worse, would have made every transport_test require either a real HTTP server or a fragile patch of `http.DefaultTransport` (which Pitfall 5 forbids).
- **Fix:** Added `Base http.RoundTripper` to the `Options` struct. `NewTransport` checks `opts.Base` first; if nil, falls back to cloning `http.DefaultTransport`. Production callers (01-07's `app.go` wireup) will leave Base nil; tests inject mocks via Base. Documented inline.
- **Files modified:** `internal/httputil/transport.go`
- **Verification:** `go test -count=1 -run TestNewTransport_Composed ./internal/httputil/` passes.
- **Committed in:** `1d76411` (Task 2 commit)

**3. [Rule 1 - Bug] Plan's NewTransport assumed RateLimitedTransport had nested `Opts: RateLimitOptions{...}`; actual struct uses flat fields**
- **Found during:** Task 2 (reading `internal/httputil/ratelimit.go` from 01-02 before writing `transport.go`)
- **Issue:** Plan's Action step for Task 2 specified `rate := &RateLimitedTransport{Base: retry, Opts: opts.Rate}`. The actual `RateLimitedTransport` struct (shipped by 01-02) uses flat fields: `Base http.RoundTripper`, `Rate float64`, `Burst int`, `Now func() time.Time` — there is no `Opts` field. Following the plan literally would have produced a `unknown field Opts in struct literal of type RateLimitedTransport` compile error. (01-02's SUMMARY documents this same plan-vs-test mismatch as its Deviation #1; the divergence propagated forward to this plan's spec.)
- **Fix:** Composed `RateLimitedTransport` via flat fields: `Base: retry, Rate: opts.Rate.Rate, Burst: opts.Rate.Burst, Now: opts.Rate.Now`. `RateLimitOptions` is still a useful type because it groups the rate-limit knobs at the public `Options` boundary; we just unpack it once at the composition seam.
- **Files modified:** `internal/httputil/transport.go`
- **Verification:** `go build ./internal/httputil/` succeeds; `go test ./internal/httputil/...` is green.
- **Committed in:** `1d76411` (Task 2 commit)

---

**Total deviations:** 3 auto-fixed (all Rule 1 — plan code-blocks were guidelines; the RED test contract is authoritative, as 01-02's SUMMARY established).

**Impact on plan:** Zero scope creep. All 3 deviations are mechanical adjustments to honor the pre-existing test contract. Plan intent (method-gated retry, full-jitter backoff, Retry-After parsing, stacked middleware composition) shipped exactly as specified.

## Issues Encountered

- **`go test -count=1 ./internal/httputil/...` was failing on `unknown identifier ParseRetryAfter` until both files landed.** The retry_test.go and transport_test.go RED files were already in tree (from 01-00), so partial commits during Task 1 did not produce a green package state. Verified Task 1 completeness by running only `TestParseRetryAfter*|TestRetryTransport*` after retry.go landed; full suite turned green only after Task 2 added Options + NewTransport. This matches the parallel-wave testing protocol from 01-02.
- **No environmental issues, no rebuilds needed, no auth gates.**

## Existing Code That Becomes Redundant

The `fetchURL` / `shouldRetryFetch` / `backoff` ad-hoc retry loop in `internal/burrow/contracts_cmd.go:385-470` is now functionally subsumed by `RetryTransport`. **It will be removed by 01-06 (call-site migration)** when contracts_cmd switches to using the composed `httputil.NewTransport` via `App.HTTP`. Until then, contracts_cmd continues to use its in-place retry logic; do not delete it from this plan.

Specifically:
- `fetchURL` (lines 385-403) — wraps `fetchURLOnce` in a hand-rolled retry loop with 3 attempts and a hard-coded backoff.
- `shouldRetryFetch` (lines 451-463) — categorizes errors as retryable.
- `backoff` (lines 465-...) — computes the per-attempt sleep.

After 01-06 lands, these three functions can be deleted and `contracts_cmd` will call `App.HTTP.Do(req)` directly — `RetryTransport` handles retry transparently for any GET (which is what `fetchURL` always does).

## Test State After This Plan

| Package                     | go test result | Notes                                                                                                                                |
| --------------------------- | -------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `./internal/httputil/...`   | **PASS**       | All 14 retry/transport RED tests turned GREEN; full package compiles and tests pass with `-race`. gofmt clean. vet clean.            |
| `./internal/credentials/...`| PASS (3 skipped) | Unchanged by this plan. 01-06 turns the credentials skips green.                                                                    |
| `./internal/burrow/...`     | PASS (3 skipped) | Unchanged by this plan. 01-07 turns the burrow skips green.                                                                         |
| `./internal/readme/...`     | FAIL (build)   | Unchanged by this plan. 01-05 implements the SSR walker + ShapeHash to turn it green.                                                |
| `./...` (full repo)         | (not yet)      | 01-05 must land before the full-repo `go test ./...` is green. This plan unblocks 01-06 and 01-07 (which depend on `NewTransport`).  |

## Test Names Turned GREEN by This Plan

- `TestParseRetryAfter_IntegerSeconds`
- `TestParseRetryAfter_HTTPDate`
- `TestParseRetryAfter_PastDate`
- `TestParseRetryAfter_GarbageOrEmpty` (4 sub-tests)
- `TestRetryTransport_RetryAfterInt`
- `TestRetryTransport_RetryAfterHTTPDate`
- `TestRetryTransport_FullJitter`
- `TestRetryTransport_MethodGating` (3 sub-tests: GET, HEAD, OPTIONS)
- `TestRetryTransport_POSTNoRetry`
- `TestRetryTransport_PUTPATCHDELETENoRetry` (3 sub-tests: PUT, PATCH, DELETE)
- `TestRetryTransport_MaxAttempts`
- `TestRetryTransport_NetworkErrorIdempotent`
- `TestRetryTransport_ContextCancel`
- `TestNewTransport_Composed`

**Total:** 14 top-level tests, 23 subtests including parametrized variants.

## Next Plan Readiness

- **01-05 (HTML walker + ShapeHash)** is unblocked but independent of this plan; it lands the readme/SSR work using `golang.org/x/net/html`.
- **01-06 (call-site migration)** can now replace every `io.ReadAll(resp.Body)` call site with `httputil.BoundedRead`, AND can delete the redundant `fetchURL`/`shouldRetryFetch`/`backoff` trio in `contracts_cmd.go` once `App.HTTP` is wired through `NewTransport`.
- **01-07 (auth/doctor warnings + transport wireup)** can install `App.HTTP = &http.Client{Transport: httputil.NewTransport(httputil.Options{Rate: httputil.RateLimitOptions{Rate: httputil.EnvRate(nil), Burst: httputil.EnvBurst(nil)}})}` in `internal/burrow/app.go:55`. The `Options{}` zero value is also valid (uses all defaults).
- The stdlib-only invariant is preserved: `go.mod` is unchanged by this plan; `! grep -rn "golang.org/x/time/rate" internal/httputil/` returns empty.

## Self-Check: PASSED

- `internal/httputil/retry.go` exists ✓
- `internal/httputil/transport.go` exists ✓
- `grep -q "type RetryTransport struct" internal/httputil/retry.go` ✓
- `grep -q "func ParseRetryAfter" internal/httputil/retry.go` ✓
- `grep -q "func FullJitter" internal/httputil/retry.go` ✓
- `grep -q "DefaultMaxRetries" internal/httputil/retry.go` ✓
- `grep -q "DefaultBaseDelay" internal/httputil/retry.go` ✓
- `grep -q "DefaultMaxDelay" internal/httputil/retry.go` ✓
- `grep -q "retryableMethods" internal/httputil/retry.go` ✓
- `grep -q "retryableStatuses" internal/httputil/retry.go` ✓
- `grep -q "req.Body != nil && req.GetBody == nil" internal/httputil/retry.go` ✓ (defensive body-replay guard present)
- `! grep -q "math/rand/v2" internal/httputil/retry.go` ✓ (Go 1.21 baseline preserved)
- `grep -q "func NewTransport(opts Options) http.RoundTripper" internal/httputil/transport.go` ✓
- `grep -q "type Options struct" internal/httputil/transport.go` ✓
- `grep -q "dt.Clone()" internal/httputil/transport.go` ✓ (no global mutation)
- `grep -q "RetryTransport{Base: base" internal/httputil/transport.go` ✓
- `grep -q "RateLimitedTransport{" internal/httputil/transport.go` ✓
- `gofmt -l internal/httputil/` returns empty ✓
- `go vet ./internal/httputil/...` clean ✓
- `go test -count=1 -race ./internal/httputil/...` PASS ✓
- `! grep -rn "golang.org/x/time/rate" internal/httputil/` ✓ (zero matches)
- `! grep -rn "math/rand/v2" internal/httputil/` ✓ (zero matches)
- Commit `1aaefba` (Task 1) found in `git log` ✓
- Commit `1d76411` (Task 2) found in `git log` ✓
- Both files in plan's `files_modified` accounted for ✓

---

*Phase: 01-http-stability-credential-hardening*
*Completed: 2026-05-03*
