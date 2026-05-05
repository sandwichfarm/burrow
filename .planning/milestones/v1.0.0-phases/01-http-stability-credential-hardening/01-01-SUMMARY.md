---
phase: 01-http-stability-credential-hardening
plan: 01
subsystem: api
tags: [httputil, bounded-read, dos-protection, sentinel-error, env-override, stdlib-only]

requires:
  - phase: 01-http-stability-credential-hardening
    provides: "RED test scaffolding for BoundedRead/MaxBodySize (TestBoundedRead_*, TestMaxBodySize_DefaultAndEnvOverride) from 01-00"
provides:
  - "internal/httputil.BoundedRead(io.Reader, int64) ([]byte, error) — drop-in replacement for io.ReadAll(resp.Body) with memory cap"
  - "internal/httputil.ErrTruncated sentinel — checkable via errors.Is for typed truncation handling"
  - "internal/httputil.DefaultMaxBodySize = 100 MB constant"
  - "internal/httputil.MaxBodySize(env func(string)string) int64 — honors BURROW_MAX_RESPONSE_SIZE env override"
  - "internal/httputil.EnvMaxBodySize const naming the env var (BURROW_MAX_RESPONSE_SIZE)"
affects:
  - 01-02-callsite-migration
  - 01-03-rate-limiter
  - 01-04-retry-transport
  - 01-06-credential-warnings
  - 01-07-auth-doctor-warnings

tech-stack:
  added: []
  patterns:
    - "io.LimitReader(r, cap+1) overflow-detection idiom (LimitReader is silent at the cap; the +1 byte distinguishes overflow from exact-fit reads — see 01-RESEARCH Pattern 2 / Pitfall 1)"
    - "Sentinel error idiom mirrored from internal/credentials: var ErrXxx = errors.New(...) + fmt.Errorf(\"%w: ...\", ErrXxx, ...) wrapping for context"
    - "Env-override helper pattern: MaxBodySize(env func(string) string) int64 with positive-int64 parsing and silent fallback to default on invalid/zero/negative"
    - "Drop-in caller pattern: respBody, err := httputil.BoundedRead(resp.Body, httputil.MaxBodySize(a.Env)); if errors.Is(err, httputil.ErrTruncated) { ... }"

key-files:
  created:
    - internal/httputil/bounded.go
  modified: []

key-decisions:
  - "Kept package-level godoc comment in doc.go (added by 01-00); did NOT duplicate it in bounded.go to satisfy plan's 'one file with the package comment' rule"
  - "Added EnvMaxBodySize = \"BURROW_MAX_RESPONSE_SIZE\" const so callers and tests can reference the env var name without string duplication (small extension beyond plan; same pattern as credentials.EnvAPIKey)"
  - "Used io.LimitReader(r, cap+1) + post-hoc length check (RESEARCH Pattern 2) rather than counting bytes manually; matches the golang.org/x/oauth2 idiom and is the documented stdlib approach"
  - "Returned exactly cap bytes (b[:cap]) on truncation, not cap+1 — matches plan must_have 'returned slice contains exactly cap bytes'"
  - "Reader errors (including context.Canceled) propagate as-is; do NOT wrap as ErrTruncated — preserves errors.Is(err, context.Canceled) at call sites"

patterns-established:
  - "First file in greenfield internal/httputil package — establishes import discipline (stdlib only: errors, fmt, io, os, strconv) for the rest of Wave 1 (rate limiter, retry transport)"
  - "Env-var override + silent-fallback contract: positive int64 only, anything else (empty / unparseable / zero / negative) → DefaultMaxBodySize. Same shape applies to BURROW_RATE_LIMIT and BURROW_RATE_BURST in 01-03"
  - "Truncation contract for callers: returned slice has len == cap when err wraps ErrTruncated, allowing callers to inspect the partial body for diagnostics (e.g., HTTP error pages) without re-reading"

requirements-completed: [STAB-01, TEST-01]

duration: 2min
completed: 2026-05-03
---

# Phase 01 Plan 01: BoundedRead Helper Summary

**Drop-in `io.ReadAll` replacement caps HTTP response bodies at 100 MB (env-overridable), surfaces a typed `ErrTruncated` sentinel, and gives Wave-1 callsites the first line of defense against memory-exhaustion DoS.**

## Performance

- **Duration:** ~2 min
- **Started:** 2026-05-03T19:38:06Z
- **Completed:** 2026-05-03T19:40:??Z
- **Tasks:** 1 (single-task implementation plan)
- **Files created:** 1
- **Files modified:** 0

## Accomplishments

- **`BoundedRead(r io.Reader, cap int64) ([]byte, error)`** — wraps `io.LimitReader(r, cap+1)` + `io.ReadAll`; returns `b[:cap]` plus `fmt.Errorf("%w: read at least N bytes (cap M)", ErrTruncated, ...)` when overflowing; propagates reader errors (incl. `context.Canceled`) as-is.
- **`ErrTruncated`** sentinel error checkable via `errors.Is`.
- **`DefaultMaxBodySize int64 = 100 * 1024 * 1024`** (100 MB) — generous enough for OpenAPI specs (10–30 MB typical) while bounded against pathological responses.
- **`MaxBodySize(env func(string) string) int64`** — honors `BURROW_MAX_RESPONSE_SIZE`; nil env defaults to `os.Getenv`; invalid/zero/negative values fall back to `DefaultMaxBodySize`.
- **`EnvMaxBodySize = "BURROW_MAX_RESPONSE_SIZE"`** const so callers reference the env var symbolically.
- **5 RED tests turn GREEN** (verified in isolation): `TestBoundedRead_UnderCap`, `TestBoundedRead_AtCap`, `TestBoundedRead_ZeroLength`, `TestBoundedRead_ContextCancelled`, `TestMaxBodySize_DefaultAndEnvOverride` (with 6 sub-rows).

## Task Commits

Each task was committed atomically:

1. **Task 1: Implement BoundedRead + ErrTruncated + MaxBodySize** — `5b8c0bd` (feat)

## Files Created/Modified

### Created
- `internal/httputil/bounded.go` (56 lines) — `BoundedRead`, `ErrTruncated`, `DefaultMaxBodySize`, `MaxBodySize`, `EnvMaxBodySize`. Stdlib-only imports (`errors`, `fmt`, `io`, `os`, `strconv`).

## Decisions Made

- **Package comment placement** — doc.go from 01-00 already declares the package godoc; I left it there and did NOT add a second package-level comment to bounded.go (plan explicitly forbade duplicate package comments).
- **Added `EnvMaxBodySize` const** beyond the plan's must_haves — matches `credentials.EnvAPIKey` pattern; small extension that prevents string-duplication in 01-02 callsite-migration. Backward compatible (additive only).
- **`io.LimitReader(r, cap+1)` over manual byte counting** — RESEARCH Pattern 2 + Pitfall 1 explicitly recommend this idiom; `LimitReader` is silent at cap, so the +1 byte is the only way to distinguish "source ended at cap exactly" from "source had more bytes".
- **Returned slice on truncation is exactly `cap` bytes (`b[:cap]`)**, not `cap+1` — plan must_have requires exactly cap. Callers can inspect the partial body for diagnostics (HTTP error pages, JSON prefix peeking) without losing the truncation flag because the error still wraps `ErrTruncated`.
- **Reader errors propagate as-is, never wrapped as `ErrTruncated`** — preserves `errors.Is(err, context.Canceled)` and `errors.Is(err, io.ErrUnexpectedEOF)` at call sites; truncation is a distinct condition (the read succeeded but returned too many bytes).

## Caller Pattern (for 01-02 callsite-migration)

The drop-in pattern that 01-02 will apply to all 6 unbounded `io.ReadAll(resp.Body)` sites:

```go
respBody, err := httputil.BoundedRead(resp.Body, httputil.MaxBodySize(a.Env))
if err != nil {
    if errors.Is(err, httputil.ErrTruncated) {
        return cli.ExitCodeError{
            Code: cli.ExitError,
            Err:  fmt.Errorf("response too large (>%d bytes): %w", httputil.MaxBodySize(a.Env), err),
        }
    }
    return err
}
```

The truncated slice is still in `respBody` (exactly cap bytes) when `errors.Is(err, ErrTruncated)` — useful for surfacing the first N bytes of an oversize response for diagnostics. Most callers will want to discard it.

## Deviations from Plan

None — plan executed exactly as written. The optional `EnvMaxBodySize` const is additive and does not change behavior.

## Issues Encountered

- **`go test ./internal/httputil/` cannot run as-is in the actual repo because sibling Wave 1 plans (01-03 rate limiter, 01-04 retry transport) have not yet declared `IsCI`, `NewTokenBucket`, `EnvRate`, `EnvBurst`, `RateLimitedTransport`, `ParseRetryAfter`, `RetryTransport`, `FullJitter`, `NewTransport`** — the package has compile-RED test files from 01-00 that depend on those symbols.
  - **This is the documented intentional state from 01-00 SUMMARY** ("intentional compile-RED — Wave 1 (01-01..04) implements...").
  - **Verified BoundedRead correctness in isolation:** copied `bounded.go` + `bounded_test.go` to `/tmp/bounded-verify/httputil/`, ran `go test -count=1 -v -run 'TestBoundedRead|TestMaxBodySize'` — all 5 tests + 6 sub-tests PASS.
  - **In-repo `go test` will go GREEN** for `TestBoundedRead_*`/`TestMaxBodySize_*` once 01-03 and 01-04 land their implementation files in parallel; one parallel commit (`279b82c feat(01-03): add IsCI helper and Diagnostics type to credentials`) was already observed during this plan's execution.
  - `go build ./internal/httputil/` (non-test) succeeds — confirms the package compiles cleanly with my file present.
  - `go vet` clean (verified in isolated module).
  - `gofmt -l internal/httputil/bounded.go` returns empty.

## Verification Evidence

- `go build ./internal/httputil/` → exit 0 (non-test build succeeds; bounded.go is well-formed).
- Isolated `go test -count=1 -v -run 'TestBoundedRead|TestMaxBodySize'` in `/tmp/bounded-verify/httputil/` → **all 5 tests + 6 sub-tests PASS**.
- `gofmt -l internal/httputil/bounded.go` → empty (gofmt clean).
- `go vet` (isolated) → exit 0.
- `grep -c 'golang.org/x/' internal/httputil/bounded.go` → 0 (stdlib only).
- All 7 acceptance-criteria greps pass: `var ErrTruncated`, `const DefaultMaxBodySize int64 = 100 * 1024 * 1024`, `func BoundedRead(r io.Reader, cap int64) ([]byte, error)`, `func MaxBodySize(env func(string) string) int64`, file exists, no third-party imports.

## Next Plan Readiness

- **01-02 callsite-migration** is unblocked — has the drop-in `BoundedRead` + `ErrTruncated` + `MaxBodySize` API it needs to retire `io.ReadAll(resp.Body)` at all 6 inventoried call sites.
- **01-03/01-04** can land in parallel without coordination — they share the same package but write to disjoint files (`ratelimit.go`, `retry.go`, `transport.go`, `ci.go`) and import nothing from `bounded.go`.
- The `MaxBodySize` env-override + silent-fallback pattern is the template for 01-03's `EnvRate`/`EnvBurst` helpers — same shape, same fallback semantics.

## Self-Check: PASSED

- `internal/httputil/bounded.go` exists ✓
- Commit `5b8c0bd` (Task 1) found in `git log` ✓
- `grep -q 'var ErrTruncated' internal/httputil/bounded.go` ✓
- `grep -q 'const DefaultMaxBodySize int64 = 100 \* 1024 \* 1024' internal/httputil/bounded.go` ✓
- `grep -q 'func BoundedRead(r io.Reader, cap int64) (\[\]byte, error)' internal/httputil/bounded.go` ✓
- `grep -q 'func MaxBodySize(env func(string) string) int64' internal/httputil/bounded.go` ✓
- `gofmt -l internal/httputil/bounded.go` returns empty ✓
- No `golang.org/x/` imports in bounded.go ✓
- Isolated test verification → 5/5 tests + 6/6 sub-tests PASS ✓

---
*Phase: 01-http-stability-credential-hardening*
*Completed: 2026-05-03*
