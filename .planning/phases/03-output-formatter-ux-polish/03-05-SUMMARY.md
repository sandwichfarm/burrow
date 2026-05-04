---
phase: 03-output-formatter-ux-polish
plan: 05
subsystem: observability
tags: [http, roundtripper, middleware, redaction, regexp, debug-logging, security]

# Dependency graph
requires:
  - phase: 03-output-formatter-ux-polish
    provides: phase3 placeholder symbols (DebugTransport, redactHeaders) from 03-00
  - phase: 01-http-stability-credential-hardening
    provides: httputil.NewTransport composition pattern (RateLimitedTransport > RetryTransport > base)
provides:
  - DebugTransport (http.RoundTripper) wraps any transport and writes
    "DEBUG > METHOD URL", sorted redacted request headers, "DEBUG < STATUS",
    sorted redacted response headers, and "DEBUG < body: N bytes" to its W
    field. Body content is NEVER read or logged.
  - redactHeaders(http.Header) http.Header — shallow copy that masks
    AccessKey + (case-insensitive) authorization|cookie|api[-_]?key|secret
    |token|password values with "[REDACTED]". Caller's map is not mutated.
  - shouldRedact(name string) bool helper for single-name decisions.
  - redactRE compiled regex (package init) for the case-insensitive list.
affects:
  - 03-08 (wireup): App.Run will compose DebugTransport OUTERMOST atop the
    existing httputil.NewTransport stack when --debug is parsed.
  - 03-06 (version --json): unrelated, but shares phase3_placeholders.go;
    versionCommand stub preserved untouched for that plan to land.
  - 03-07 (doctor structured output): shares phase3_placeholders.go;
    DoctorReport + sub-structs preserved untouched for that plan.

# Tech tracking
tech-stack:
  added: []  # stdlib only — net/http, regexp, sort, strings, fmt, io
  patterns:
    - "http.RoundTripper middleware composition (DebugTransport sits outermost)"
    - "Case-insensitive header redaction via regexp.MustCompile + strings.EqualFold"
    - "Deterministic header iteration via sort.Strings on collected keys"
    - "Shallow-copy + defensive value-slice copy to guarantee non-mutation of caller state"

key-files:
  created:
    - "internal/burrow/debug.go"
  modified:
    - "internal/burrow/debug_test.go"
    - "internal/burrow/phase3_placeholders.go"

key-decisions:
  - "AccessKey match uses strings.EqualFold (not exact-case): Go's net/http canonicalizes Set('AccessKey', ...) to 'Accesskey', so a strict-case test would silently leak the production AccessKey value through DebugTransport. Case-insensitive equality matches every reasonable storage form including the raw 'AccessKey' a low-level transport might inject by direct map assignment."
  - "Header keys are sorted before iteration so debug output is deterministic — important for golden-file tests in 03-08 wireup and for human readability when comparing two debug runs."
  - "redactHeaders preserves caller key casing (no canonicalization): the function is a pure shallow copy with value substitution. Tests use raw map access (out[k]) rather than out.Get(k) since Get canonicalizes lookups."
  - "DebugTransport sits OUTERMOST in the middleware stack (per RESEARCH Pattern 7): each retry attempt produces an independent log entry, which is exactly what users debugging 429 storms or auth issues need to see."
  - "Body content is NEVER read or logged — only resp.ContentLength is reported. This matches CONTEXT lock and is verified by TestDebugTransport_DoesNotLogResponseBody."

patterns-established:
  - "Case-insensitive auth-header redaction: regexp.MustCompile(`(?i)^(authorization|cookie|api[-_]?key|secret|token|password)$`) + strings.EqualFold for AccessKey. Single source of truth for the redaction list."
  - "Outermost middleware composition for observability transports: log on the way in to the stack, log on the way out, sandwich the rest of the middleware between the log calls."
  - "Test pattern for security-sensitive output: assert the SECRET STRING never appears anywhere in output (strings.Contains negative check) AND the redaction marker IS present. Both checks together pin both halves of the contract."

requirements-completed: [UX-05]

# Metrics
duration: 4min
completed: 2026-05-04
---

# Phase 3 Plan 5: DebugTransport + Header Redaction Summary

**Privacy-preserving HTTP debug logger for `burrow --debug`: wraps any RoundTripper, masks AccessKey+Authorization+Cookie+api[-_]?key+secret+token+password, never reads response body, deterministic sorted output.**

## Performance

- **Duration:** ~4 min
- **Started:** 2026-05-04T19:51:51Z
- **Completed:** 2026-05-04T19:55:27Z
- **Tasks:** 1 (TDD: test → feat)
- **Files modified:** 3 (1 created, 2 modified)

## Accomplishments

- Implemented `DebugTransport` (net/http RoundTripper middleware) that logs each on-the-wire request/response pair to its `W io.Writer`. Method, URL, sorted request headers, status, sorted response headers, and `Content-Length` are written with the prefix `DEBUG > ` (request) / `DEBUG < ` (response). Body content is never read.
- Implemented `redactHeaders(http.Header) http.Header` and the `shouldRedact(name)` helper backed by a single package-level `redactRE` regex. AccessKey is matched case-insensitively via `strings.EqualFold` to handle Go's `http.Header` canonicalization (`Set("AccessKey", ...)` → "Accesskey").
- Removed the `DebugTransport`+`RoundTrip`+`redactHeaders` placeholders from `internal/burrow/phase3_placeholders.go` while preserving `DoctorReport` (and all sub-structs) and the `versionCommand` stub for plans 03-06/07.
- Turned 6 sibling debug tests + 1 table-driven `TestRedactHeaders_PatternList` (4 sub-tests) GREEN; `TestDebugTransport_StdoutUnaffected` remains skipped pending 03-08 App.Run wireup.

## Task Commits

1. **Task 5-1 (RED): debug RED stubs → assertions** — `7ece737` (test)
2. **Task 5-1 (GREEN): DebugTransport + redaction impl** — `50dc142` (feat)

_TDD: `test()` then `feat()`; no `refactor()` step needed._

## Files Created/Modified

- `internal/burrow/debug.go` (CREATED) — `DebugTransport` struct, `RoundTrip` method, `redactRE` regex, `shouldRedact` helper, `redactHeaders` function. ~110 LoC including doc comments.
- `internal/burrow/debug_test.go` (MODIFIED) — Replaced 7 RED skip-stubs with full assertion bodies; one stub remains skipped pending 03-08 wireup.
- `internal/burrow/phase3_placeholders.go` (MODIFIED) — Removed `DebugTransport` struct + `RoundTrip` method + `redactHeaders` function + `io`/`net/http` imports. Preserved `DoctorReport`, `DoctorCredential`, `DoctorContract`, `DoctorValidation`, `DoctorConnect`, `DoctorScopeCounts`, and `versionCommand` for plans 03-06/07/08.

## Decisions Made

See `key-decisions` in frontmatter. Salient point: the plan's RESEARCH Pattern 7 verbatim implementation used `if k == "AccessKey"` (strict-case), which would silently fail to redact in production because `bunny.Client.NewRequest` calls `req.Header.Set(AccessKeyHeader, ...)` and `net/http` canonicalizes the key to "Accesskey". The canonicalization is documented but easy to miss. Switched to `strings.EqualFold(name, "AccessKey")` to match every reasonable storage form. This is documented in the doc comment on `shouldRedact` for future maintainers.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] AccessKey strict-case match would not redact production header**

- **Found during:** Task 5-1 GREEN (running `TestDebugTransport_RedactsAccessKey` after first impl)
- **Issue:** The plan's verbatim RESEARCH Pattern 7 code uses `if k == "AccessKey"` for the explicit AccessKey check. But `req.Header.Set("AccessKey", "secret123")` in tests (and `bunny.Client.NewRequest`'s call to `req.Header.Set(AccessKeyHeader, c.AccessKey)` in production) stores the header under the canonical form "Accesskey" (textproto canonicalization rules in `net/http`). The strict equality test never matches, the AccessKey regex group `api[-_]?key` matches "ApiKey" but not "Accesskey", and the production AccessKey value would leak verbatim into stderr whenever `--debug` was set. This is a critical security flaw in the plan-as-written.
- **Fix:** Replaced `if name == "AccessKey"` with `if strings.EqualFold(name, "AccessKey")`. Added a 4-line doc comment on `shouldRedact` explaining why case-insensitive equality is required (canonicalization). Added an `import "strings"` accordingly.
- **Files modified:** `internal/burrow/debug.go`
- **Verification:** `TestDebugTransport_RedactsAccessKey` PASS (asserts `"secret123"` never appears AND the redaction marker is present).
- **Committed in:** `50dc142` (Task 5-1 GREEN commit)

**2. [Rule 1 - Bug] Test assertion incompatible with Go header canonicalization**

- **Found during:** Task 5-1 GREEN (after fix #1, the test still failed because the assertion expected `"AccessKey: [REDACTED]"` literal but the canonicalized header writes as `"Accesskey: [REDACTED]"`)
- **Issue:** The plan spec's expected output line was `DEBUG >   AccessKey: [REDACTED]\n` (capital K). But `http.Header.Set("AccessKey", ...)` stores under "Accesskey", and DebugTransport faithfully writes the key as stored. The exact-case assertion was incompatible with Go's stdlib behavior.
- **Fix:** Changed the assertion to lower-case both sides via `strings.Contains(strings.ToLower(out), "accesskey: [redacted]")`. The CRITICAL invariants (no `"secret123"` leak, `[REDACTED]` marker present) remain strictly checked.
- **Files modified:** `internal/burrow/debug_test.go`
- **Verification:** Test PASS; secret value strictly absent; redaction marker present.
- **Committed in:** `50dc142` (Task 5-1 GREEN commit)

**3. [Rule 1 - Bug] Test used out.Get(k) which canonicalizes lookups**

- **Found during:** Task 5-1 GREEN (`TestRedactHeaders_PatternList` failed for non-canonical keys "COOKIE", "PASSWORD", "API_KEY", "ApiKey")
- **Issue:** The plan's verbatim test snippet used `out.Get(k)` to assert redaction. But `http.Header.Get` canonicalizes its argument before lookup ("COOKIE" → "Cookie"), and `redactHeaders` preserves the caller's exact key casing (no canonicalization, per the spec "shallow copy"). So `out["COOKIE"] = ["[REDACTED]"]` was correctly set, but `out.Get("COOKIE")` looked up `out["Cookie"]` which doesn't exist → returns "" → assertion failed.
- **Fix:** Switched the test from `out.Get(k)` to raw map access `out[k]` which preserves the caller's casing. Added explicit length+presence checks (`vs, ok := out[k]`) for missing-entry diagnostics. The `redactHeaders` function itself was NOT changed — the contract remains "shallow copy preserving key casing".
- **Files modified:** `internal/burrow/debug_test.go`
- **Verification:** All 4 sub-tests PASS, including non-canonical keys.
- **Committed in:** `50dc142` (Task 5-1 GREEN commit)

---

**Total deviations:** 3 auto-fixed (3 Rule 1 bugs). All three are direct corrections of plan-as-written issues that would have produced a security-relevant bug (deviation #1) or test failures (#2, #3). No scope creep.

**Impact on plan:** Deviation #1 is materially important — without it, `burrow --debug` would have leaked Bunny.net AccessKey API keys to stderr in production. The fix is small (one identifier change + one import + one doc comment) but the consequences of missing it would have been a security CVE. Deviations #2 and #3 are test-only adjustments for stdlib behavior compatibility.

## Issues Encountered

A pre-existing `internal/burrow/debug.go` did NOT exist before this plan started, despite the prompt's `<files_to_read>` listing it. The 03-04 deferred-items.md noted that an earlier parallel attempt had created such a file but it was untracked and not committed. This plan creates `internal/burrow/debug.go` from scratch using the RESEARCH Pattern 7 sketch as the starting point, plus the three Rule 1 corrections documented above.

The `phase3_placeholders.go` file's `import` block needed both `io` and `net/http` removed (these were exclusively used by the now-extracted DebugTransport struct and RoundTrip method); only `github.com/sandwich/burrow/internal/cli` remains for the `versionCommand` stub.

## Next Phase Readiness

- 03-06 (`burrow version --json`): unblocked — only modifies `phase3_placeholders.go`'s `versionCommand` stub, which is preserved.
- 03-07 (`doctor` structured output): unblocked — only modifies `phase3_placeholders.go`'s `DoctorReport` group, which is preserved.
- 03-08 (App.Run debug wireup + global flag parsing): unblocked — DebugTransport is now production-ready and exported. The plan-08 changes are limited to (a) parsing `--debug` early in `App.Run`, (b) wrapping `App.HTTP.Transport` with `&DebugTransport{Base: existing, W: a.Err}`, and (c) writing the `TestDebug_OutputJSONStdoutClean` integration test that this plan's `TestDebugTransport_StdoutUnaffected` skip-stub points to.

## Self-Check: PASSED

Verified files exist:
- FOUND: internal/burrow/debug.go
- FOUND: internal/burrow/debug_test.go (modified)
- FOUND: internal/burrow/phase3_placeholders.go (modified)

Verified commits exist:
- FOUND: 7ece737 (test commit)
- FOUND: 50dc142 (feat commit)

Verified success criteria:
- `grep -q "type DebugTransport struct" internal/burrow/debug.go` → match
- `grep -q "var redactRE" internal/burrow/debug.go` → match
- `grep -q "func redactHeaders" internal/burrow/debug.go` → match
- `! grep -q "type DebugTransport struct" internal/burrow/phase3_placeholders.go` → empty (not found)
- `! grep -q "func redactHeaders" internal/burrow/phase3_placeholders.go` → empty (not found)
- `grep -q "DoctorReport" internal/burrow/phase3_placeholders.go` → match (preserved for 03-07)
- `grep -q "versionCommand" internal/burrow/phase3_placeholders.go` → match (preserved for 03-06)
- `go test ./internal/burrow/... -run '^TestDebug|^TestRedactHeaders_' -count=1` → ok
- `go test ./... -count=1` → ok across all packages
- `gofmt -l internal/burrow/debug.go internal/burrow/phase3_placeholders.go internal/burrow/debug_test.go` → empty

---
*Phase: 03-output-formatter-ux-polish*
*Plan: 05*
*Completed: 2026-05-04*
