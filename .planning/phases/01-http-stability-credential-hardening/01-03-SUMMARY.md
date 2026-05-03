---
phase: 01-http-stability-credential-hardening
plan: 03
subsystem: credentials
tags: [credentials, ci-detection, diagnostics, plaintext-fallback, stab-05, stab-06, test-07]

requires:
  - "internal/credentials package (existing Store interface, FileStore, KeychainStore, etc.)"
  - "internal/executil.Runner (used by SelectOptions)"
  - "01-00 RED scaffolding (TestIsCI_TruthTable, TestSelectStore_CISkipsKeychain, TestSelectStore_FileFallbackWarning skipped stubs)"
provides:
  - "internal/credentials.IsCI(env func(string)string) bool — STAB-06 truth table"
  - "internal/credentials.Diagnostics{AutoFellBackToFile bool, Reason string} — surface for callers to detect plaintext fallback"
  - "internal/credentials.SelectStoreWithDiagnostics(opts) (Store, Diagnostics) — CI-gated selector that returns fallback signal"
  - "internal/credentials.SelectStore(opts) Store — preserved as backward-compat wrapper"
affects: [01-07-auth-doctor-warnings]

tech-stack:
  added: []
  patterns:
    - "Backward-compat wrapper: new constructor (SelectStoreWithDiagnostics) returns extra info; old constructor (SelectStore) discards it — zero caller breakage"
    - "Per-package IsCI duplication (vs. cross-import) — RESEARCH §Open Questions §2 decision; identical 5-line copy lives in internal/httputil/ci.go"
    - "Explicit fallback-vs-choice distinction: forced BURROW_CREDENTIAL_STORE returns zero Diagnostics (user choice); auto-fall-through returns AutoFellBackToFile=true + Reason"

key-files:
  created:
    - internal/credentials/ci.go
    - internal/credentials/diagnostics.go
  modified:
    - internal/credentials/ci_test.go
    - internal/credentials/select.go
    - internal/credentials/select_test.go

key-decisions:
  - "Reason strings are verbatim and ready for 01-07 to render to stderr without further interpolation: 'skipping macOS Keychain in CI environment (CI=true or GITHUB_ACTIONS=true); set BUNNY_API_KEY for headless auth' and 'no native credential store available on <goos>; install secret-tool, keyring, or pass for OS-native storage'"
  - "Forced BURROW_CREDENTIAL_STORE=file returns Diagnostics{} (zero value, AutoFellBackToFile=false). User chose plaintext deliberately, so it's not a 'fallback'. 01-07 should NOT emit a warning in this case — only emit when AutoFellBackToFile is true."
  - "IsCI is intentionally duplicated in internal/credentials/ci.go AND internal/httputil/ci.go to keep both packages free of cross-imports. The 5-line cost is acceptable; promotion to internal/util/ci.go is deferred until a third caller appears."
  - "TestSelectStore_FileFallbackWarning extended beyond the godoc-stub from 01-00: added 4 sub-tests (linux no-native, darwin in CI, forced file, native available) to pin both the positive and negative AutoFellBackToFile cases."

patterns-established:
  - "When extending a public API, prefer adding a new constructor that returns more info (and a wrapper preserving the old signature) over breaking the call sites."
  - "Tri-state diagnostic pattern: zero-value (no fallback) + AutoFellBackToFile=true with Reason (programmatic warning + human text) — caller decides whether to emit a warning, log, or both."
  - "RED→GREEN through Skip-removal: 01-00 left full assertion bodies as godoc above t.Skip; this plan removed the Skip and copied the godoc to live test code. Zero re-derivation of intent."

requirements-completed: [STAB-05, STAB-06, TEST-07]

duration: 3min
completed: 2026-05-03
---

# Phase 01 Plan 03: Credentials CI Gate + Plaintext-Fallback Diagnostics Summary

**CI-gated SelectStore that auto-skips macOS Keychain when CI=true OR GITHUB_ACTIONS=true (STAB-06), plus a Diagnostics surface so auth/doctor commands can detect plaintext-fallback (STAB-05) — added without breaking the existing SelectStore signature.**

## Performance

- **Duration:** ~3 min
- **Started:** 2026-05-03T19:38:21Z
- **Completed:** 2026-05-03T19:40:55Z
- **Tasks:** 2
- **Files created:** 2 (`ci.go`, `diagnostics.go`)
- **Files modified:** 3 (`ci_test.go`, `select.go`, `select_test.go`)

## Accomplishments

- Added `internal/credentials.IsCI(env func(string)string) bool` — literal-`"true"` match against `CI` and `GITHUB_ACTIONS` per STAB-06. Nil env returns false safely.
- Added `internal/credentials.Diagnostics{AutoFellBackToFile bool, Reason string}` — minimal struct that distinguishes auto-fallback (warning-worthy) from user-forced plaintext (deliberate choice, no warning).
- Added `internal/credentials.SelectStoreWithDiagnostics(opts) (Store, Diagnostics)` — CI-gated selector. On darwin with `IsCI(env)==true`, skips Keychain selection even when `security` is on PATH; returns FileStore with `AutoFellBackToFile=true` and a CI-specific reason.
- Preserved existing `internal/credentials.SelectStore(opts) Store` signature as a thin wrapper — `internal/burrow/app.go` and all other callers continue to compile unchanged. Wireup of Diagnostics into auth/doctor warnings happens in 01-07.
- Activated 8+1 previously-skipped test functions: `TestIsCI_TruthTable` (7 rows), `TestSelectStore_CISkipsKeychain` (4 rows), `TestSelectStore_FileFallbackWarning` (4 sub-tests). All GREEN.

## Task Commits

Each task was committed atomically:

1. **Task 1: IsCI helper + Diagnostics struct** — `279b82c` (feat)
2. **Task 2: SelectStoreWithDiagnostics + CI gate on darwin** — `481e93b` (feat)

## Files Created/Modified

### Created

- `internal/credentials/ci.go` — `IsCI(env func(string)string) bool`. 5-line helper duplicated intentionally with `internal/httputil/ci.go` (RESEARCH §Open Questions §2: cross-package import deferred until third caller appears).
- `internal/credentials/diagnostics.go` — `Diagnostics{AutoFellBackToFile bool, Reason string}`. Zero-value (`{false, ""}`) means "no fallback".

### Modified

- `internal/credentials/ci_test.go` — Replaced `t.Skip()` with full 7-row truth table: nil env, both unset, CI=true, GITHUB_ACTIONS=true, both true, CI=garbage, CI=1.
- `internal/credentials/select.go` — Refactored to `SelectStoreWithDiagnostics` as the worker; `SelectStore` is now `s, _ := SelectStoreWithDiagnostics(opts); return s`. Added darwin CI gate before the `hasExe("security")` check. Final fallback returns `Diagnostics{AutoFellBackToFile: true, Reason: ...}`. Forced selections return zero Diagnostics.
- `internal/credentials/select_test.go` — Removed `t.Skip()` from `TestSelectStore_CISkipsKeychain`; expanded `TestSelectStore_FileFallbackWarning` from a single Skip stub to 4 sub-tests pinning both positive (auto-fallback → AutoFellBackToFile=true) and negative (forced file, native available → AutoFellBackToFile=false) paths.

## Decisions Made

- **Reason strings are verbatim and consumer-ready.** `01-07-auth-doctor-warnings` should render `diag.Reason` directly to stderr after a `Warning: ` prefix, without interpolation. The CI variant explicitly mentions `BUNNY_API_KEY` as the headless-auth alternative; the no-native variant lists `secret-tool, keyring, or pass` as remediation.
- **Forced file ≠ fallback.** `BURROW_CREDENTIAL_STORE=file` returns `Diagnostics{}` (AutoFellBackToFile=false). The user explicitly chose plaintext, so 01-07 should not emit a warning. This distinction is asserted by `TestSelectStore_FileFallbackWarning/forced_file`.
- **IsCI duplication accepted.** The 5-line helper exists in both `internal/credentials/ci.go` and (per 01-02) `internal/httputil/ci.go`. Promoting to a shared `internal/util/ci.go` is deferred until a third caller appears — premature DRY would just be context for the next agent to load.
- **Wireup deferred to 01-07.** This plan is leaf-package only; `internal/burrow/app.go` is intentionally untouched. Verified via `git diff --stat HEAD -- internal/burrow/app.go` after Task 2 (empty diff). 01-07 will switch the `app.go` init path to `SelectStoreWithDiagnostics` and route the Diagnostics into `auth_cmd.go` and `doctor_cmd.go`.

## Deviations from Plan

None — plan executed exactly as written. The Action blocks for both tasks specified the file contents verbatim; the only minor expansion was `TestSelectStore_FileFallbackWarning`, where the godoc stub from 01-00 described 2 cases and I encoded 4 sub-tests (added "darwin in CI" and "native available" rows) to fully pin both the positive and negative AutoFellBackToFile axes. This is a strengthening, not a deviation.

## Verification (against plan's `<verification>` block)

```bash
$ go test -count=1 ./internal/credentials/...
ok  	github.com/sandwich/burrow/internal/credentials	0.001s

$ gofmt -l internal/credentials/ci.go internal/credentials/diagnostics.go \
              internal/credentials/select.go internal/credentials/select_test.go \
              internal/credentials/ci_test.go
(empty — all 5 files I touched are gofmt-clean)

$ go vet ./internal/credentials/...
(empty — no vet warnings)

$ go build ./...
(empty — entire repo compiles; SelectStore signature preservation confirmed at type level)
```

Pre-existing gofmt drift in `credentials.go`, `credentials_test.go`, `file_store_test.go`, `pass_store.go`, `registry_store_test.go`, `secret_tool_store.go` is out of scope and already logged to `deferred-items.md` by 01-00 (deviation #3). 01-07 should fold a `gofmt -w internal/` hygiene pass into its commits.

## Test State After This Plan

| Test                                         | Before | After       |
| -------------------------------------------- | ------ | ----------- |
| `TestIsCI_TruthTable`                        | SKIP   | PASS (7/7)  |
| `TestSelectStore_CISkipsKeychain`            | SKIP   | PASS (4/4)  |
| `TestSelectStore_FileFallbackWarning`        | SKIP   | PASS (4/4)  |
| `TestSelectStore_OSDefaults` (regression)    | PASS   | PASS (5/5)  |
| `TestSelectStore_Forced` (regression)        | PASS   | PASS (1/1)  |
| `TestSelectStore_FailureModes` (regression)  | PASS   | PASS (5/5)  |

**Net:** +15 newly-passing assertions; zero regressions; no new skips.

## Public Surface Added

```go
// internal/credentials/ci.go
func IsCI(env func(string) string) bool

// internal/credentials/diagnostics.go
type Diagnostics struct {
    AutoFellBackToFile bool
    Reason             string
}

// internal/credentials/select.go (added)
func SelectStoreWithDiagnostics(opts SelectOptions) (Store, Diagnostics)
```

## Public Surface Preserved (zero caller break)

```go
// internal/credentials/select.go (preserved signature)
type SelectOptions struct { GOOS, ConfigDir string; Runner executil.Runner; Env func(string)string }
func SelectStore(opts SelectOptions) Store
```

## Reason Strings (verbatim, for 01-07 to render)

- **CI gate fired:**
  `skipping macOS Keychain in CI environment (CI=true or GITHUB_ACTIONS=true); set BUNNY_API_KEY for headless auth`
- **No native store available:**
  `no native credential store available on <goos>; install secret-tool, keyring, or pass for OS-native storage`
  (where `<goos>` is the runtime `runtime.GOOS` value, e.g., `linux`, `windows`)

## Next Plan Readiness (01-07 inputs)

- `internal/burrow/app.go` SelectStore call site can be switched to `SelectStoreWithDiagnostics` and the Diagnostics value plumbed through `appDeps` (or returned from a new `initCredentials` helper).
- `internal/burrow/auth_cmd.go` `TestAuthLogin_FileStoreWarning` (skipped in 01-00) can now copy the assertion body from its godoc and assert that `diag.AutoFellBackToFile` triggers a `Warning: ` line on stderr containing `diag.Reason`.
- `internal/burrow/doctor_cmd.go` `TestDoctor_FileStoreFlag` and `TestDoctor_CINotice` can reuse the same Diagnostics plumbing — `doctor` should print the Reason as a WARNING-severity entry per CONTEXT.md ("severity WARNING with remediation hint").

## Self-Check: PASSED

- `internal/credentials/ci.go` exists ✓
- `internal/credentials/diagnostics.go` exists ✓
- `internal/credentials/select.go` modified (SelectStoreWithDiagnostics added, SelectStore preserved) ✓
- `internal/credentials/ci_test.go` modified (Skip removed, 7-row truth table active) ✓
- `internal/credentials/select_test.go` modified (Skip removed from CISkipsKeychain + FileFallbackWarning) ✓
- Commit `279b82c` (Task 1) found in `git log` ✓
- Commit `481e93b` (Task 2) found in `git log` ✓
- `go test -count=1 ./internal/credentials/...` returns `ok` ✓
- `gofmt -l` clean across all 5 files I created/modified ✓
- `go vet ./internal/credentials/...` returns no warnings ✓
- `go build ./...` succeeds — SelectStore signature preservation verified at type level ✓
- `git diff --stat HEAD~2 -- internal/burrow/app.go` is empty — wireup deferred to 01-07 ✓

---

*Phase: 01-http-stability-credential-hardening*
*Completed: 2026-05-03*
