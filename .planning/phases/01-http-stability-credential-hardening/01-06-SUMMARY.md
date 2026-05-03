---
phase: 01-http-stability-credential-hardening
plan: 06
subsystem: api
tags: [http-callsites, bounded-read, transport-wireup, retry-deletion, shape-check, ssr]

requires:
  - phase: 01-http-stability-credential-hardening
    provides: "httputil.BoundedRead + MaxBodySize + ErrTruncated from 01-01"
  - phase: 01-http-stability-credential-hardening
    provides: "httputil.NewTransport + Options + EnvRate/EnvBurst from 01-02 and 01-04"
  - phase: 01-http-stability-credential-hardening
    provides: "readme.ExtractRawProps + CheckShape + ExpectedShapeHash from 01-05"
provides:
  - "App.HTTP wired through httputil.NewTransport (rate-limited + method-gated retry installed once)"
  - "All 9 io.ReadAll(resp.Body) callsites in internal/burrow/ migrated to httputil.BoundedRead (6 success-path with full cap, 3 error-path with 4 KB cap)"
  - "Bare &http.Client{} fallbacks (api_cmd.go, endpoints_cmd.go, contracts_cmd.go x2) re-installed with NewTransport so STAB-01..04 protection holds even when deps.HTTP is nil"
  - "fetchURL helper rewritten as a thin httpClient.Do + BoundedRead wrapper (no internal retry loop — transport handles it)"
  - "DELETED: fetchURLOnce, shouldRetryFetch, backoff, sleepWithContext (95 LoC) — manual retry plumbing now redundant"
  - "DELETED: net import from contracts_cmd.go (only used by shouldRetryFetch)"
  - "fetchText/fetchSnapshot extended with env func(string)string parameter so MaxBodySize honors BURROW_MAX_RESPONSE_SIZE"
  - "contracts sync emits 'Warning: Bunny docs SSR shape changed (got X, expected Y) — sync may be incomplete' on stderr when readme.CheckShape detects drift"
affects: [01-07-auth-doctor-warnings]

tech-stack:
  added: []
  patterns:
    - "Single-point HTTP transport installation: NewApp constructs the production transport once; all commands inherit safe HTTP behavior (rate-limit, retry, Retry-After) automatically"
    - "Defensive transport on bare-client fallbacks: every `if httpClient == nil { httpClient = &http.Client{...} }` site installs the same transport so a missing deps.HTTP can never bypass STAB-01..04"
    - "Bounded-read everywhere with split caps: success path uses MaxBodySize (env-tunable, default 100 MB); error path uses a fixed 4 KB cap (truncation acceptable in error messages, prevents DoS via huge error bodies)"
    - "Best-effort shape-change warning: ExtractRawProps + CheckShape after ParseInitialProps; on err or changed=false the warning is suppressed; on changed=true the warning is written to App.Err and parsing continues (per STAB-04: 'emit a clear warning before any user-visible failure')"
    - "Helper signature extension for env propagation: fetchURL/fetchText/fetchSnapshot now take env func(string)string instead of capturing os.Getenv — makes BURROW_MAX_RESPONSE_SIZE testable"

key-files:
  created:
    - .planning/phases/01-http-stability-credential-hardening/01-06-SUMMARY.md
  modified:
    - internal/burrow/app.go
    - internal/burrow/api_cmd.go
    - internal/burrow/endpoints_cmd.go
    - internal/burrow/scrape_cmd.go
    - internal/burrow/contracts_cmd.go
    - .planning/phases/01-http-stability-credential-hardening/deferred-items.md

key-decisions:
  - "Kept the bare-client fallbacks (`if httpClient == nil { httpClient = &http.Client{...} }`) and installed NewTransport on each rather than deleting them. Per RESEARCH 'Don't bypass the new transport via &http.Client{} literals': deleting the fallback risks regressions if any test path constructs a command without going through NewApp; keeping the fallback with the transport installed gives belt-and-suspenders safety at the cost of ~10 lines per site."
  - "Replaced the old fetchURL retry loop with a thin httpClient.Do + BoundedRead wrapper rather than calling httpClient.Do directly at the 3 sync call sites. Reason: keeps URL-validation, header-injection (Accept, User-Agent), and 4xx-vs-success branching DRY across the 3 callers (root hub, endpoint page, OpenAPI spec). Transport-layer retry is invisible to the helper."
  - "Used `errExtract` / `errShape` for the CheckShape block's nested error variables instead of `err` shadowing. The surrounding scope's `err` is still live (used by subsequent ParseInitialProps result handling), and shadowing it would silently drop the outer value."
  - "ErrTruncated handling raised to ExitCodeError{Code: ExitError} with `fmt.Errorf(\"... : %w\", err)` so `errors.Is(returned, httputil.ErrTruncated)` still works for callers and the user sees a clear 'response too large' or 'fetch <url>: response body exceeded size limit' message."
  - "Did NOT touch helpers like net.Error type checks elsewhere (e.g. `errors.As(err, &nerr)`) because they only existed in shouldRetryFetch which was deleted entirely. The transport-layer retry now categorizes failures internally."

patterns-established:
  - "Install-once-inherit-everywhere transport: NewApp is the single seam where the rate-limited/retry transport is composed; all commands receive it via App.HTTP → appDeps.HTTP. New commands MUST NOT construct bare &http.Client{} without installing httputil.NewTransport."
  - "Env-aware bounded reads: every response body read in production code uses httputil.BoundedRead(body, httputil.MaxBodySize(env)) on the success path and httputil.BoundedRead(body, 4*1024) on the error path. The 4 KB error cap is a well-established convention; the success cap honors BURROW_MAX_RESPONSE_SIZE."
  - "Shape-check after parse: any callsite that consumes ReadMe SSR JSON should run readme.ExtractRawProps + readme.CheckShape and emit a stderr warning on drift. Pattern is one-shot, no error propagation, parsing continues best-effort."

requirements-completed: [STAB-01, STAB-02, STAB-04]

duration: 5min
completed: 2026-05-03
---

# Phase 01 Plan 06: Callsite Migration Summary

**All 9 io.ReadAll(resp.Body) callsites in internal/burrow/ migrated to httputil.BoundedRead, App.HTTP wired through NewTransport (rate-limited + retry-gated), redundant fetchURL retry loop deleted, and contracts sync emits a stderr Warning on Bunny SSR shape drift.**

## Performance

- **Duration:** ~5 min
- **Started:** 2026-05-03T19:54:02Z
- **Completed:** 2026-05-03T19:59:07Z
- **Tasks:** 3 (each atomically committed)
- **Files modified:** 5 (+1 phase-tracking file)
- **Files created:** 1 (this summary)

## Accomplishments

- **App.HTTP wired through httputil.NewTransport in NewApp**: rate-limit middleware (per-host token bucket honoring `BURROW_RATE_LIMIT`/`BURROW_RATE_BURST`) wraps method-gated retry middleware (GET/HEAD/OPTIONS only, full-jitter backoff, Retry-After honored) wraps a clone of `http.DefaultTransport`. STAB-01..04 are now active for every outbound HTTP call routed through `deps.HTTP`.
- **Migrated 6 success-path + 3 error-path body reads** across api_cmd.go, endpoints_cmd.go, scrape_cmd.go, contracts_cmd.go from unbounded `io.ReadAll(resp.Body)` to `httputil.BoundedRead`. Success path: full `MaxBodySize` cap (env-tunable, default 100 MB). Error path: fixed 4 KB cap (truncation acceptable in error messages, prevents DoS via huge error bodies).
- **Defensively re-installed NewTransport on every bare-client fallback**: api_cmd.go, endpoints_cmd.go, contracts_cmd.go (import-openapi + sync) — so missing `deps.HTTP` cannot silently bypass the new transport's protection.
- **Rewrote fetchURL as a thin httpClient.Do + BoundedRead wrapper** (no internal retry loop — transport handles it). Threaded `env func(string)string` parameter through fetchURL, fetchText, fetchSnapshot so BoundedRead's cap honors the `BURROW_MAX_RESPONSE_SIZE` env var consistently.
- **DELETED 95 LoC of now-redundant manual retry plumbing** from contracts_cmd.go: `fetchURLOnce`, `shouldRetryFetch`, `backoff`, `sleepWithContext`. The `net` import (only used by shouldRetryFetch) was removed.
- **Wired readme.CheckShape into contracts sync**: after `readme.ParseInitialProps(rootHTML)`, calls `readme.ExtractRawProps` and `readme.CheckShape` against the baked baseline; on `changed=true` writes `Warning: Bunny docs SSR shape changed (got X, expected Y) — sync may be incomplete` to `app.Err` (stderr) and continues parsing best-effort. STAB-04 is now user-observable.
- **All tests still green**: `go test -count=1 -race ./...` passes across all 9 packages (bunny, burrow, cli, config, contracts, credentials, httputil, openapi, readme, scrape). `go vet ./...` clean. `gofmt -l` clean for every file 01-06 modified.

## Task Commits

Each task was committed atomically (no `--no-verify`; sequential wave 3):

1. **Task 1: Install NewTransport on App.HTTP and migrate api_cmd.go + endpoints_cmd.go** — `9d4d245` (feat)
2. **Task 2: Migrate scrape_cmd.go fetchText/fetchSnapshot to BoundedRead** — `6abff02` (feat)
3. **Task 3: Migrate contracts_cmd.go to BoundedRead, delete retry loop, wire CheckShape** — `4b4527a` (feat)

_Note: Tasks were marked `tdd="true"` in the plan but the relevant tests already existed in tree (from 01-00 RED scaffolding and prior plan additions). All three tasks are pure GREEN-state commits that preserve existing test pass-state while migrating implementation. Per the precedent set in 01-04 SUMMARY, no separate test-only commit is created when the test contract is pre-existing._

## Files Created/Modified

### Created

- `.planning/phases/01-http-stability-credential-hardening/01-06-SUMMARY.md` — this file.

### Modified

- `internal/burrow/app.go` — Added `"github.com/sandwich/burrow/internal/httputil"` import; pulled `env := os.Getenv` out of `NewApp` so it's used both as `a.Env` and for transport options; constructed `a.HTTP` via `&http.Client{Timeout: 30s, Transport: httputil.NewTransport(httputil.Options{Rate: httputil.RateLimitOptions{Rate: httputil.EnvRate(env), Burst: httputil.EnvBurst(env)}, Retry: httputil.RetryOptions{}})}`.
- `internal/burrow/api_cmd.go` — Added `"errors"` and `httputil` imports; installed transport on the bare-client fallback; replaced `io.ReadAll(resp.Body)` at line ~137 with `httputil.BoundedRead(resp.Body, httputil.MaxBodySize(a.Env))` + `errors.Is(err, httputil.ErrTruncated)` → ExitCodeError handling.
- `internal/burrow/endpoints_cmd.go` — Same pattern as api_cmd.go: errors + httputil imports, transport on fallback, BoundedRead at the call response site.
- `internal/burrow/scrape_cmd.go` — Added httputil import; extended `fetchText` and `fetchSnapshot` signatures with `env func(string)string` parameter; updated 2 call sites (line 117 sitemap, line 248 snapshot) to pass `a.Env`; replaced 4 `io.ReadAll(resp.Body)` calls — 2 success-path (lines 420, 453) with `httputil.BoundedRead(resp.Body, httputil.MaxBodySize(env))` and 2 error-path (lines 417, 450) with `httputil.BoundedRead(resp.Body, 4*1024)`. Opportunistically fixed pre-existing gofmt drift in the `analyzerInput` struct field alignment.
- `internal/burrow/contracts_cmd.go` — Added httputil import; removed `"io"` and `"net"` imports (now unused after migration + deletion); installed transport on both bare-client fallbacks (import-openapi + sync); migrated 4 body reads (line 187 error-path, line 190 success-path in import-openapi; new fetchURL helper wraps both); rewrote `fetchURL(ctx, httpClient, env, url)` as direct `httpClient.Do` + `BoundedRead` (no retry loop); DELETED `fetchURLOnce`, `shouldRetryFetch`, `backoff`, `sleepWithContext`; updated 3 fetchURL call sites in sync (root hub, endpoint page, OpenAPI spec) to pass `a.Env`; wired `readme.ExtractRawProps` + `readme.CheckShape` after `ParseInitialProps(rootHTML)` with stderr warning emission on shape drift.
- `.planning/phases/01-http-stability-credential-hardening/deferred-items.md` — Crossed out `internal/burrow/scrape_cmd.go` from the pre-existing-gofmt-drift list (fixed opportunistically because the file was being edited anyway and the plan's acceptance criterion required `gofmt -l internal/burrow/scrape_cmd.go` to be empty).

## Decisions Made

- **Kept bare-client fallbacks with NewTransport installed (not deleted them).** Per RESEARCH 'Don't bypass the new transport via &http.Client{} literals': removing the `if httpClient == nil { httpClient = &http.Client{} }` paths would risk regressions in any test path that bypasses NewApp. Keeping the fallback and installing the same transport on it costs ~10 lines per site but guarantees STAB-01..04 hold even with a nil deps.HTTP.
- **Rewrote fetchURL as a wrapper rather than inlining httpClient.Do at the 3 call sites.** The 3 sync call sites all need URL-validation, Accept/User-Agent headers, and 4xx-vs-success branching; DRY-ing them through a single helper is cleaner than 3 copies. Transport-layer retry is invisible to the helper — it just makes the request and reads the body.
- **Used `errExtract` / `errShape` for the CheckShape block's nested error variables instead of shadowing `err`.** The surrounding scope's `err` is still live (consumed by subsequent ParseInitialProps result handling); naming the inner errors distinctly avoids accidental scope leakage. Costs 2 extra identifiers; gains 0 bugs.
- **ErrTruncated raised to `cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("... : %w", err)}`.** The `%w` preserves the sentinel so `errors.Is(returned, httputil.ErrTruncated)` works for callers; the user sees a clear "response too large" or "fetch <url>: response body exceeded size limit" message; the exit code is non-zero so CI scripts can detect the failure.
- **Threaded `env func(string)string` through fetchURL/fetchText/fetchSnapshot signatures (not captured at struct level).** Passing env explicitly mirrors how `MaxBodySize(a.Env)` is called everywhere else and makes BURROW_MAX_RESPONSE_SIZE testable per call site without a global. Costs one extra parameter; gains one explicit dependency.
- **Did not retain fetchURL's old 3-retry-with-fixed-backoff (200ms / 750ms / 2s) behavior.** The new transport's RetryTransport does up to 5 retries with full-jitter exponential backoff (500ms base → 60s cap), honors Retry-After, and gates on idempotent methods. This is strictly better than the deleted hand-rolled loop. The deleted helpers are documented in 01-04 SUMMARY's "Existing Code That Becomes Redundant" section, anticipating this plan.
- **Opportunistically fixed pre-existing gofmt drift in scrape_cmd.go's `analyzerInput` struct.** The acceptance criterion `gofmt -l internal/burrow/scrape_cmd.go | wc -l` returns 0 required it, and I was already editing the file. Logged the carve-out in deferred-items.md so the remaining 4 pre-existing gofmt drifts (commands.go, doctor_cmd.go, http_mock_test.go, contracts_import_openapi_test.go) stay tracked for a hygiene sweep.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Pre-existing gofmt drift in scrape_cmd.go's analyzerInput struct prevented Task 2 verification from passing**

- **Found during:** Task 2 (running `gofmt -l internal/burrow/scrape_cmd.go` after BoundedRead migration)
- **Issue:** The `analyzerInput` struct's field alignment was already non-canonical at HEAD (verified via `git stash` then re-running gofmt). Plan acceptance criterion required `gofmt -l internal/burrow/scrape_cmd.go | wc -l` to return 0; the pre-existing drift would have caused a failure. CLAUDE.md SCOPE BOUNDARY normally defers pre-existing issues to deferred-items.md, but the plan's verify gate forced the fix in this file (the file was already being edited and the gate is file-scoped, not change-scoped).
- **Fix:** Reformatted the `analyzerInput` struct's field alignment to canonical gofmt (`URL`/`HTML`/`Contract` columns now align). 3 lines touched.
- **Files modified:** `internal/burrow/scrape_cmd.go` (folded into Task 2 commit)
- **Verification:** `gofmt -l internal/burrow/scrape_cmd.go` returns empty; full burrow test suite still green; no other file formatting changed.
- **Committed in:** `6abff02` (Task 2 commit)
- **Documentation:** `deferred-items.md` updated to reflect the carve-out — remaining 4 pre-existing gofmt drifts (commands.go, doctor_cmd.go, http_mock_test.go, contracts_import_openapi_test.go) stay deferred per scope boundary, since 01-06 does not edit those files.

---

**Total deviations:** 1 auto-fixed (1 blocking — pre-existing repo-hygiene issue forcing inline cleanup to satisfy plan acceptance gate)

**Impact on plan:** Zero scope creep. The single fix is mechanical (gofmt -w) on a file already being edited, and the plan's own acceptance criterion required it. Plan intent (NewTransport wireup + BoundedRead migration + retry-loop deletion + CheckShape wiring) shipped exactly as specified.

## Issues Encountered

- **Pre-existing gofmt drift across 5 files in internal/burrow/** (commands.go, doctor_cmd.go, http_mock_test.go, contracts_import_openapi_test.go, scrape_cmd.go). Verified via `git stash`/`gofmt -l`/`git stash pop` that all 5 were drifted at HEAD before any 01-06 edit. Per CLAUDE.md SCOPE BOUNDARY: 4 stayed deferred (logged in deferred-items.md from 01-00); 1 (scrape_cmd.go) was opportunistically fixed because (a) the plan's acceptance criterion required `gofmt -l internal/burrow/scrape_cmd.go` to be empty and (b) the file was being edited for BoundedRead anyway. Documented as a deviation above.
- **No environmental issues, no auth gates, no rebuild loops.**

## Existing Code That Becomes Redundant

None — this plan IS the cleanup plan that 01-04 anticipated. After 01-06, no other code is identified as redundant. The next plans (01-07 auth-doctor-warnings) will continue to use `App.HTTP` (transport-equipped) and `httputil.BoundedRead`.

## Test State After This Plan

| Package                          | go test result | Notes                                                                                                         |
| -------------------------------- | -------------- | ------------------------------------------------------------------------------------------------------------- |
| `./internal/bunny/...`           | **PASS**       | Unchanged by this plan.                                                                                       |
| `./internal/burrow/...`          | **PASS**       | All existing tests still green; api_cmd, endpoints_cmd, scrape_cmd, contracts_cmd all migrated without break. |
| `./internal/cli/...`             | **PASS**       | Unchanged.                                                                                                    |
| `./internal/config/...`          | **PASS**       | Unchanged.                                                                                                    |
| `./internal/contracts/...`       | **PASS**       | Unchanged.                                                                                                    |
| `./internal/credentials/...`     | **PASS**       | Unchanged. 01-07 turns the credentials skips green.                                                           |
| `./internal/httputil/...`        | **PASS**       | Unchanged. 01-06 consumes the API; doesn't modify it.                                                         |
| `./internal/openapi/...`         | **PASS**       | Unchanged.                                                                                                    |
| `./internal/readme/...`          | **PASS**       | Unchanged. 01-06 consumes ExtractRawProps + CheckShape; doesn't modify them.                                  |
| `./internal/scrape/...`          | **PASS**       | Unchanged.                                                                                                    |
| `./...` (full repo, race-clean)  | **PASS**       | `go test -count=1 -race ./...` exits 0; `go vet ./...` clean; `go build ./...` clean.                         |

## STAB Requirement Status (After This Plan)

- **STAB-01 (bounded reads):** **DONE** — every `io.ReadAll(resp.Body)` in `internal/burrow/` replaced with `httputil.BoundedRead`. Default cap 100 MB; overridable via `BURROW_MAX_RESPONSE_SIZE`.
- **STAB-02 (retry-with-jitter):** **DONE** — `App.HTTP` wired through `httputil.NewTransport`; 5 retries max, full-jitter exponential (500ms → 60s), Retry-After honored. Manual retry loop in contracts_cmd.go deleted.
- **STAB-03 (method-gated retry):** **DONE** (delivered in 01-04, now active via App.HTTP wireup) — only GET/HEAD/OPTIONS retry on 429+5xx; POST/PUT/PATCH/DELETE pass through unchanged.
- **STAB-04 (shape-change detection):** **DONE** — contracts sync emits stderr warning when Bunny SSR top-level keys diverge from baked baseline; parsing continues best-effort.
- **STAB-05/06 (credential warnings + CI detection):** Out of scope for 01-06; delivered by 01-03 + 01-07.

## Wireup Note for 01-07

01-07 (auth/doctor warnings) does NOT need to wire HTTP transport — it's already wired here. 01-07's scope is:
- Auth-login flow: emit "Warning: storing API key in plaintext at <path>" when SelectStore falls back to FileStore
- Doctor command: enumerate the active credential store + emit a WARNING-severity row when it's `file`
- CI detection: short-circuit Keychain selection on `CI=true` or `GITHUB_ACTIONS=true`

All three are credential-store-internal and do not touch HTTP. App.HTTP is finalized.

## Self-Check: PASSED

- `internal/burrow/app.go` modified ✓ (`grep -q "httputil.NewTransport" internal/burrow/app.go` returns true)
- `internal/burrow/api_cmd.go` modified ✓ (`grep -q "httputil.BoundedRead" internal/burrow/api_cmd.go` returns true)
- `internal/burrow/endpoints_cmd.go` modified ✓ (`grep -q "httputil.BoundedRead" internal/burrow/endpoints_cmd.go` returns true)
- `internal/burrow/scrape_cmd.go` modified ✓ (`grep -c "httputil.BoundedRead" internal/burrow/scrape_cmd.go` returns 4 ≥ 4)
- `internal/burrow/contracts_cmd.go` modified ✓ (`grep -c "httputil.BoundedRead" internal/burrow/contracts_cmd.go` returns 4 ≥ 3)
- `! grep -E "io\.ReadAll\(resp\.Body\)" internal/burrow/api_cmd.go internal/burrow/endpoints_cmd.go internal/burrow/contracts_cmd.go internal/burrow/scrape_cmd.go` returns no matches ✓
- `! grep -rn "shouldRetryFetch" internal/burrow/` returns no matches ✓
- `! grep -rn "func fetchURLOnce\|func backoff\|func sleepWithContext" internal/burrow/` returns no matches ✓
- `grep -q "readme.ExtractRawProps" internal/burrow/contracts_cmd.go` returns true ✓
- `grep -q "readme.CheckShape" internal/burrow/contracts_cmd.go` returns true ✓
- `gofmt -l internal/burrow/app.go internal/burrow/api_cmd.go internal/burrow/endpoints_cmd.go internal/burrow/scrape_cmd.go internal/burrow/contracts_cmd.go` returns empty ✓
- `go build ./...` exits 0 ✓
- `go vet ./...` clean ✓
- `go test -count=1 -race ./...` PASS for all packages ✓
- Commit `9d4d245` (Task 1) found in `git log` ✓
- Commit `6abff02` (Task 2) found in `git log` ✓
- Commit `4b4527a` (Task 3) found in `git log` ✓
- All 5 modified files in plan's `files_modified` accounted for ✓

## Next Plan Readiness

- **01-07 (auth-doctor-warnings)** is unblocked — App.HTTP transport wireup is complete; 01-07 only touches credential-store internals (auth_cmd.go, doctor_cmd.go, credentials package). No HTTP work remaining.
- **Phase 01 advances from 6/8 plans → 7/8 after this plan + 01-06 metadata commit.**
- **Phase 01 plan-progress on ROADMAP.md** will reflect 6 plans complete after `roadmap update-plan-progress` runs.
- **STAB-01, STAB-02, STAB-04 marked complete in REQUIREMENTS.md** via `requirements mark-complete`.

---

*Phase: 01-http-stability-credential-hardening*
*Completed: 2026-05-03*
