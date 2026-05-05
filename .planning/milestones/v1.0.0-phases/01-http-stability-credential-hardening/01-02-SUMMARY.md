---
phase: 01-http-stability-credential-hardening
plan: 02
subsystem: infra
tags: [rate-limiting, token-bucket, http-transport, ci-detection, env-overrides, stdlib-only]

requires:
  - phase: 01-http-stability-credential-hardening
    provides: "RED test contract in internal/httputil/{ratelimit_test.go,ci_test.go} (from 01-00)"
provides:
  - "internal/httputil.TokenBucket: process-local, goroutine-safe, ctx-aware token bucket primitive"
  - "internal/httputil.RateLimitedTransport: per-host throttled http.RoundTripper middleware"
  - "internal/httputil.RateLimitOptions: composable rate-limit config (used by 01-04 NewTransport)"
  - "internal/httputil.{DefaultRate=5, DefaultBurst=10, EnvRate, EnvBurst}: tunable defaults via BURROW_RATE_LIMIT/BURROW_RATE_BURST"
  - "internal/httputil.IsCI: 5-line CI truth-table (CI=='true' OR GITHUB_ACTIONS=='true')"
affects: [01-04-retry-transport, 01-06-credential-warnings, 01-07-transport-wireup]

tech-stack:
  added: []
  patterns:
    - "In-house token bucket (no golang.org/x/time/rate); refill formula tokens += elapsed_seconds * rate, clamped to burst"
    - "Injectable Now func() time.Time clock seam for deterministic tests (matches fakeClock pattern from RED test scaffolding)"
    - "Lazy per-host map (map[string]*TokenBucket under sync.Mutex); never evicted because CLI is short-lived"
    - "context-aware sleep via time.NewTimer + select on ctx.Done/timer.C (matches sleepWithContext in internal/burrow/contracts_cmd.go:476-488)"
    - "Env-override fallthrough: parse → validate (>0 for float, >=1 for int) → fall back to default on any failure mode (unset, empty, zero, garbage)"
    - "Intentional cross-package duplication of IsCI (httputil + credentials) to avoid cross-package import; 5 LOC each"

key-files:
  created:
    - internal/httputil/ratelimit.go
    - internal/httputil/ci.go
    - .planning/phases/01-http-stability-credential-hardening/01-02-SUMMARY.md
  modified: []

key-decisions:
  - "DefaultBurst is int (not float64): EnvBurst returns int per test contract (`want int`), so RateLimitedTransport.Burst and RateLimitOptions.Burst are int; bucket internally uses float64 (NewTokenBucket takes float64 burst)"
  - "RateLimitedTransport exposes Base/Rate/Burst/Now as direct fields (not nested under RateLimitOptions): matches ratelimit_test.go construction pattern; RateLimitOptions exists separately for use in 01-04's Options{Rate: RateLimitOptions{...}} composition"
  - "TokenBucket exported (capital T) — required by NewTokenBucket signature in ratelimit_test.go line 26: `b := NewTokenBucket(10, 2, clk.Now)` returning *TokenBucket"
  - "Wake-from-wait recovery: after timer fires, advance b.last to now and leave tokens=0 (we just consumed the freshly-earned token); avoids double-counting the token we waited for"
  - "BURROW_RATE_LIMIT=0 treated as invalid per CONTEXT.md decision (would mean infinite throttle); falls back to DefaultRate"
  - "IsCI duplicated in internal/httputil/ci.go and (per 01-06) internal/credentials/ci.go: each package owns its env-truth-table source; ~5 LOC duplicated. If a third consumer emerges, promote to internal/envutil"

patterns-established:
  - "Stdlib-only token bucket as a package primitive (rather than wrapping golang.org/x/time/rate): preserves the runtime-deps invariant from CLAUDE.md and is documented at the const block"
  - "Per-host lazy bucket map without eviction: acceptable for short-lived CLI; documented in RateLimitedTransport godoc"
  - "CI detection via env injection (not direct os.Getenv): keeps callers testable without env var manipulation"

requirements-completed: [STAB-02, STAB-06]

duration: 2min
completed: 2026-05-03
---

# Phase 01 Plan 02: Rate Limiter + CI Detection Summary

**In-house token-bucket rate limiter (no golang.org/x/time/rate) with per-host RateLimitedTransport middleware, plus a 5-line IsCI helper — all stdlib, all behind injected clock/env seams.**

## Performance

- **Duration:** 2 min
- **Started:** 2026-05-03T19:39:03Z
- **Completed:** 2026-05-03T19:41:03Z
- **Tasks:** 2 (both atomically committed)
- **Files created:** 2 (ratelimit.go, ci.go)
- **Files modified:** 0

## Accomplishments

- Implemented `TokenBucket` (process-local, goroutine-safe via sync.Mutex, ctx-aware) with the canonical refill formula `tokens += elapsed*rate clamped to burst`. Injectable `now func() time.Time` matches the `fakeClock` seam used by `TestTokenBucket_*`.
- Implemented `RateLimitedTransport` as `http.RoundTripper` middleware with lazy per-host bucket map (`map[string]*TokenBucket` under `sync.Mutex`). Each host gets its own bucket on first use; the map never shrinks (acceptable for short-lived CLI).
- Wired env overrides `BURROW_RATE_LIMIT` (float, parsed via `strconv.ParseFloat`) and `BURROW_RATE_BURST` (int, parsed via `strconv.Atoi`) with fallthrough to `DefaultRate=5` and `DefaultBurst=10` on any of: unset, empty, parse error, non-positive.
- Implemented `IsCI(env func(string) string) bool` per STAB-06: returns `true` iff `CI=="true"` OR `GITHUB_ACTIONS=="true"`; nil env → false; literal-string match only (rejects "1", "yes", etc.).
- Verified all 4 ratelimit-targeted tests + the IsCI truth table pass when isolated from the rest of the (still-incomplete) httputil package.
- Preserved the stdlib-only invariant: zero new runtime deps; `! grep -rn "golang.org/x/time/rate" internal/httputil/` confirmed.

## Task Commits

Each task was committed atomically (per parallel-execution `--no-verify` discipline):

1. **Task 1: TokenBucket + RateLimitedTransport in `internal/httputil/ratelimit.go`** — `f95fcb4` (feat)
2. **Task 2: IsCI helper in `internal/httputil/ci.go`** — `d2d08fb` (feat)

_Note: Tasks marked `tdd="true"` in the plan but the RED tests already existed (committed by 01-00); no separate test commit needed for this plan — Tasks 1+2 are pure GREEN-state commits against the pre-existing RED contract._

## Files Created/Modified

### Created

- `internal/httputil/ratelimit.go` (187 lines) — `TokenBucket` struct, `NewTokenBucket` constructor, `(b *TokenBucket).Wait(ctx)`, `RateLimitedTransport` struct, `RoundTrip` method, `RateLimitOptions` struct (used by 01-04's `NewTransport`), `EnvRate`/`EnvBurst` env helpers, `DefaultRate`/`DefaultBurst` consts.
- `internal/httputil/ci.go` (21 lines) — `IsCI(env func(string) string) bool` 5-line truth table.
- `.planning/phases/01-http-stability-credential-hardening/01-02-SUMMARY.md` — this file.

### Modified

None.

## Decisions Made

- **Burst types are `int`, not `float64`** — `EnvBurst` returns `int` per the test contract (`want int` in `ratelimit_test.go:130-176`). Therefore `DefaultBurst` is `int`, `RateLimitedTransport.Burst` is `int`, and `RateLimitOptions.Burst` is `int`. The internal `TokenBucket` still uses `float64` for its burst field (so the refill clamp can use `math.Min`); the constructor casts `float64(burst)` once at the boundary in `RateLimitedTransport.limiterFor`.
- **`RateLimitedTransport` exposes flat fields (Base, Rate, Burst, Now), not a nested `Opts RateLimitOptions`** — this matches the test construction in `ratelimit_test.go:202-207`. The plan suggested `Opts RateLimitOptions`, but the test contract is authoritative and uses flat fields. `RateLimitOptions` still exists as a public type for use in `01-04`'s `Options{Rate: RateLimitOptions{...}}` composition (per `transport_test.go:21`).
- **`TokenBucket` is exported** (capital T) — `NewTokenBucket` returns `*TokenBucket` and `(b *TokenBucket).Wait(ctx)` is the documented public API. The plan suggested unexported `tokenBucket`, but the test calls `NewTokenBucket(10, 2, clk.Now)` and stores the result, so the type must be exported.
- **Wake-from-wait token accounting** — after `time.NewTimer(waitFor)` fires, we advance `b.last` to the wake time and leave `b.tokens = 0`. The freshly-earned token is consumed by the same `Wait` call, so we don't increment then decrement. This matches the canonical formula in `01-RESEARCH.md` Pattern 4.
- **`BURROW_RATE_LIMIT="0"` is invalid** — explicit decision per `01-CONTEXT.md`: a zero rate would mean infinite throttle, which is never user-intent. The test `TestRateLimit_EnvOverride/rate/zero falls back to default` pins this contract.
- **`IsCI` is duplicated across packages** (httputil + credentials) — orchestrator open question resolved as: each package owns its truth-table source. Five lines is cheaper than a cross-package import that would create a graph edge `credentials -> httputil` (currently absent and worth preserving). Documented at the top of both `ci.go` files.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Plan's RateLimitedTransport struct shape did not match the test contract**
- **Found during:** Task 1 (reading `ratelimit_test.go` before writing `ratelimit.go`)
- **Issue:** Plan specified `type RateLimitedTransport struct { Base http.RoundTripper; Opts RateLimitOptions; ... }` and constructed it via `Opts: RateLimitOptions{Rate: 1, Burst: 1, Now: clk.Now}`. The actual RED test (`ratelimit_test.go:202-207`) constructs it via flat fields: `&RateLimitedTransport{Base: base, Rate: 1, Burst: 1, Now: clk.Now}`. Following the plan literally would have left `TestRateLimitedTransport_PerHost` red.
- **Fix:** Implemented `RateLimitedTransport` with flat fields (`Base`, `Rate`, `Burst`, `Now`) per the test. Kept `RateLimitOptions` as a separate public type for use in 01-04's `Options{Rate: RateLimitOptions{...}}` composition (test contract: `transport_test.go:21`). Both shapes coexist; no ambiguity.
- **Files modified:** `internal/httputil/ratelimit.go`
- **Verification:** Isolated-module test run (copy package to `/tmp`, `go test`) confirmed all 4 targeted tests pass.
- **Committed in:** `f95fcb4` (Task 1 commit)

**2. [Rule 1 - Bug] Plan's EnvBurst signature returned float64; test contract requires int**
- **Found during:** Task 1 (reading `ratelimit_test.go:126-176`)
- **Issue:** Plan code-block specified `func EnvBurst(env func(string) string) float64` and `const DefaultBurst float64 = 10.0`. Test contract uses `want int` for the returned value and `want: DefaultBurst` (untyped constant context comparing against `int` field). Returning `float64` would compile-fail the test.
- **Fix:** `EnvBurst` returns `int`; `DefaultBurst` is `int = 10`; cast to `float64(burst)` once at the `RateLimitedTransport.limiterFor` boundary where `NewTokenBucket(rate, float64(burst), now)` is called (since the bucket's internal arithmetic needs float64 for the `math.Min` clamp).
- **Files modified:** `internal/httputil/ratelimit.go`
- **Verification:** Same isolated-module test run — `TestRateLimit_EnvOverride/burst/*` all pass.
- **Committed in:** `f95fcb4` (Task 1 commit)

**3. [Rule 1 - Bug] Plan's `tokenBucket` (lowercase) does not satisfy the test's NewTokenBucket constructor**
- **Found during:** Task 1 (reading `ratelimit_test.go:26`: `b := NewTokenBucket(10, 2, clk.Now)`)
- **Issue:** Plan defined `type tokenBucket struct` (unexported) with `func newTokenBucket(...)` (unexported). The test uses `NewTokenBucket` — capital N — and stores the returned `*TokenBucket`. The unexported variant would compile-fail the test.
- **Fix:** Exported the type as `TokenBucket` and the constructor as `NewTokenBucket`. Added a godoc comment explaining the type is process-local and goroutine-safe.
- **Files modified:** `internal/httputil/ratelimit.go`
- **Verification:** Same isolated-module test run — `TestTokenBucket_ConsumeAndRefill` and `TestTokenBucket_ContextCancellation` both pass.
- **Committed in:** `f95fcb4` (Task 1 commit)

---

**Total deviations:** 3 auto-fixed (all Rule 1 — plan code-block was a guideline; the RED test contract is authoritative and the plan acknowledged it: _"the test file is authoritative"_, plan line 63).

**Impact on plan:** Zero scope creep. All 3 deviations are mechanical adjustments to honor the pre-existing test contract. Plan intent (in-house token bucket, per-host throttling, env overrides, CI detection) shipped exactly as specified. The contract-vs-plan mismatch was anticipated by the plan's own _"the test file is authoritative"_ note.

## Issues Encountered

- **`go test ./internal/httputil/...` cannot currently compile.** The package is mid-construction by parallel-wave plans 01-01 (BoundedRead — symbols already present), 01-02 (this plan — landed), 01-03 (already merged into 01-02 per orchestrator), and 01-04 (RetryTransport, ParseRetryAfter, FullJitter, NewTransport, Options — undefined as of this writing). The remaining undefined symbols come from `retry_test.go` and `transport_test.go`, both contributed by 01-04. Once 01-04 lands, the package will fully build and `go test ./internal/httputil/...` will turn fully GREEN. **Verification approach for this plan:** copied `ratelimit.{go,test}.go`, `ci.{go,test}.go`, and `doc.go` into a fresh isolated module under `/tmp` and ran `go test -count=1 -run 'TestTokenBucket|TestRateLimit_EnvOverride|TestRateLimitedTransport_PerHost|TestIsCI' ./httputil/` — all 4 targeted test functions pass (10 sub-tests for `TestRateLimit_EnvOverride`, 7 for `TestIsCI_TruthTable`, 1 each for the others).
- **A concurrent parallel agent (likely 01-06) had unstaged edits to `internal/credentials/select_test.go` and `internal/credentials/select.go`** during my commit window. I scoped my `git add` to only my own files (`internal/httputil/ratelimit.go` and `internal/httputil/ci.go`) so no foreign work landed in my commits. The orchestrator's verifier will compose all wave commits.

## Next Plan Readiness

- **01-04 (retry transport)** can now compose `RateLimitOptions` into its `Options{Rate: RateLimitOptions{...}}` and `NewTransport` will wire `RateLimitedTransport` as the outer middleware. The public surface is locked: `Rate float64`, `Burst int`, `Now func() time.Time`.
- **01-06 (credential warnings)** has its own `IsCI` to define in `internal/credentials/ci.go`; this plan's `internal/httputil.IsCI` is the canonical truth-table reference. The `doctor` command (01-07) may import either — they're functionally identical.
- **01-07 (transport wireup)** will install `NewTransport(Options{...})` into `internal/burrow/app.go` (line ~55) so all commands inherit per-host rate limiting + retry.
- The `golang.org/x/time/rate` ban is preserved: `go.mod` is unchanged; `! grep -rn "golang.org/x/time/rate" .` returns 0 matches.

## Self-Check: PASSED

- `internal/httputil/ratelimit.go` exists ✓
- `internal/httputil/ci.go` exists ✓
- `grep -q "type TokenBucket struct" internal/httputil/ratelimit.go` ✓
- `grep -q "type RateLimitedTransport struct" internal/httputil/ratelimit.go` ✓
- `grep -q "type RateLimitOptions struct" internal/httputil/ratelimit.go` ✓
- `grep -q "const DefaultRate" internal/httputil/ratelimit.go` ✓
- `grep -q "DefaultBurst int" internal/httputil/ratelimit.go` ✓
- `grep -q "func EnvRate" internal/httputil/ratelimit.go` ✓
- `grep -q "func EnvBurst" internal/httputil/ratelimit.go` ✓
- `grep -q "func NewTokenBucket" internal/httputil/ratelimit.go` ✓
- `grep -q "func IsCI(env func(string) string) bool" internal/httputil/ci.go` ✓
- `! grep -q "golang.org/x/time/rate" internal/httputil/` ✓ (zero matches)
- `gofmt -l internal/httputil/ratelimit.go internal/httputil/ci.go` returns empty ✓
- Commit `f95fcb4` (Task 1) found in `git log` ✓
- Commit `d2d08fb` (Task 2) found in `git log` ✓
- Isolated-module test run: `TestTokenBucket_ConsumeAndRefill`, `TestTokenBucket_ContextCancellation`, `TestRateLimit_EnvOverride` (10 sub-tests), `TestRateLimitedTransport_PerHost`, `TestIsCI_TruthTable` (7 sub-tests) all PASS ✓
- `go build ./internal/httputil/` (production-only, no tests) succeeds ✓

---

*Phase: 01-http-stability-credential-hardening*
*Completed: 2026-05-03*
