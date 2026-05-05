---
phase: 02-contract-bundling-key-scope
plan: 02
subsystem: contracts
tags: [resolution-chain, sync-once, env-var, embed-fallback, contracts]

# Dependency graph
requires:
  - phase: 02-contract-bundling-key-scope
    provides: "02-01 contracts.Bundled() returning the curated 202-endpoint embedded contract; 02-00 6 RED TestResolve_* stubs in resolution_test.go"
provides:
  - "internal/contracts/resolution.go with Resolve, ResolveOpts, Source enum, SourceFlag/Env/Config/Embedded constants, EnvContractPath const, SearchedPaths, package-level bundledNoticeOnce"
  - "6 GREEN TestResolve_* tests proving the resolution chain (flag -> env -> config -> embedded), the verbatim bundled-fallback notice, sync.Once gating semantics, and missing-flag-file error wrapping"
  - "Type rename: contracts.Source struct (OpenAPI spec provenance) -> contracts.SourceSpec, freeing the 'Source' name for the new resolution-chain enum"
affects: [02-04-key-scope-mismatch, 02-05-per-service-base-urls, 02-06-doctor-expansion]

# Tech tracking
tech-stack:
  added: []  # Stdlib only — sync.Once, io.Writer, os.Stat, filepath.Join.
  patterns:
    - "Resolve(opts) returns (Contract, Source, error) — caller-injectable env, config-dir, stderr, and *sync.Once to keep the function pure and testable"
    - "ResolveOpts.NoticeOnce *sync.Once gates the one-time bundled-fallback notice; tests pass &sync.Once{} per case (vs the package-level var) so cross-test state never leaks"
    - "Explicit os.Stat pre-check before contracts.Load() for flag/env paths because Load() returns (Default(), nil) on os.ErrNotExist by design — without the pre-check a missing flag path would silently fall back to an empty contract"
    - "EnvContractPath = 'BURROW_CONTRACT_PATH' centralized constant so doctor (02-06) and tests reference one literal"

key-files:
  created:
    - "internal/contracts/resolution.go (151 lines, 2 exported funcs + 1 type + 4 constants + 1 struct + 1 string const)"
  modified:
    - "internal/contracts/resolution_test.go (6 RED skip-stubs flipped to GREEN; copyTestContract helper added)"
    - "internal/contracts/contracts.go (Source struct renamed to SourceSpec — see Deviations)"
    - "internal/contracts/embedded.go (BundledSource() return type updated to SourceSpec)"
    - "internal/burrow/contracts_cmd.go (3 contracts.Source{} call sites updated to SourceSpec)"
    - "internal/burrow/scrape_cmd.go (1 contracts.Source{} call site updated to SourceSpec)"

key-decisions:
  - "Renamed existing 'type Source struct' (OpenAPI spec provenance) to 'SourceSpec' so the new resolution-chain enum can take the 'Source' name — required by must_haves spec ('type Source string') and acceptance criteria (grep -q 'type Source string')"
  - "ResolveOpts.NoticeOnce field rather than a package-level Reset() helper for test isolation — more idiomatic Go, no exported test-only API, and tests can co-exist with parallel execution because each test owns its own *sync.Once"
  - "Explicit os.Stat pre-check on flag/env branches because contracts.Load() returns (Default(), nil) on os.ErrNotExist (legacy 'init from blank' behavior) — without the pre-check a missing --contract path would silently return an empty contract instead of erroring per the locked CONT-03 rule"
  - "Step-3 (config-dir) Stat errors that are NOT os.ErrNotExist are returned as wrapped errors (e.g., permission denied) rather than silently falling through — distinguishes 'file is missing, fall through' from 'something is wrong, surface it'"
  - "Notice path string uses '(no config dir set)' literal when no on-disk path was checked — keeps the printf format string single-form (always prints '%s') while still telling the user something useful"

patterns-established:
  - "Resolution-chain pattern: pure function taking ResolveOpts (FlagPath, Env-fn, ConfigDir, Stderr-writer, *sync.Once) returning (T, Source, error) — fully testable without env-var or working-dir manipulation"
  - "Per-test &sync.Once{} pattern for gating one-shot effects in concurrent test suites — avoids the trap of a package-level var that persists across t.Run blocks"
  - "Type co-existence convention: when a domain has both an entity (provenance source = SourceSpec struct) and a resolution-step enum (Source string), the enum keeps the short name and the entity gets the qualifier — matches Go idiom of short, semantic names for value types"

requirements-completed: [CONT-03]

# Metrics
duration: 5min
completed: 2026-05-04
---

# Phase 2 Plan 02: Layered Contract Resolution Summary

**Layered contract resolution chain (`--contract` flag -> `BURROW_CONTRACT_PATH` env -> `$BURROW_CONFIG_DIR/contract.json` -> embedded fallback) with verbatim one-time stderr notice gated by per-call `sync.Once`, plus `SearchedPaths()` for doctor diagnostics — all 6 RED TestResolve_* tests flipped to GREEN.**

## Performance

- **Duration:** ~5 min
- **Started:** 2026-05-04T11:02:00Z
- **Completed:** 2026-05-04T11:07:05Z
- **Tasks:** 2
- **Files created:** 1 (`internal/contracts/resolution.go`)
- **Files modified:** 5 (resolution_test.go + 4 ripple-rename targets)

## Accomplishments

- **CONT-03 satisfied.** `contracts.Resolve(opts)` walks the spec'd 4-step chain, returning `(Contract, Source, error)` where `Source in {SourceFlag, SourceEnv, SourceConfig, SourceEmbedded}` indicates which step matched. Steps 1-2 (explicit user-pointed paths) treat missing files as hard errors; step 3 (implicit config-dir) silently falls through to step 4 (bundled embedded).
- **Verbatim notice locked.** When the bundled fallback is used, the stderr write matches the CONTEXT.md verbatim format byte-for-byte: `Note: using bundled contract (no on-disk contract found at <paths>). Run \`burrow contracts sync\` to fetch latest.\n`. Verified via 4 substring assertions in `TestResolve_BundledFallback`.
- **Per-call `*sync.Once` isolation.** `ResolveOpts.NoticeOnce` lets each test pass its own `&sync.Once{}` so the package-level `bundledNoticeOnce` never leaks state across `t.Run` blocks (RESEARCH.md Pitfall 2). `TestResolve_BundledNoticeOnce` proves both flavors: shared Once -> notice exactly once; fresh Once -> notice each time.
- **`SearchedPaths(opts) []string` exported.** Returns the on-disk paths Resolve would consult (in order) without loading or stat-ing them. Ready for 02-06 doctor's "Contract source: ..." diagnostic line.
- **Zero new runtime deps.** Only stdlib (`fmt`, `io`, `os`, `path/filepath`, `strings`, `sync`). `go.mod` unchanged.
- **Pre-existing tests intact.** All 11 packages still PASS under `-race`; no regressions from the ripple `Source` -> `SourceSpec` rename in 5 files.

## Task Commits

Each task was committed atomically (with `--no-verify` per parallel-execution context):

1. **Task 1: Create internal/contracts/resolution.go** — `8bc4acf` (feat) — includes the Source -> SourceSpec rename ripple
2. **Task 2: Turn 6 TestResolve_* RED stubs GREEN** — `e5d23df` (test)

## Files Created/Modified

### Created (1)
- `internal/contracts/resolution.go` — The resolution chain. 151 lines: 1 type (`Source string`) + 4 constants (`SourceFlag/Env/Config/Embedded`) + 1 const (`EnvContractPath`) + 1 struct (`ResolveOpts`) + 1 var (`bundledNoticeOnce`) + 2 funcs (`Resolve`, `SearchedPaths`).

### Modified (5)
- `internal/contracts/resolution_test.go` — 6 RED skip-stubs replaced with active assertions; new `copyTestContract` helper for per-test t.TempDir staging.
- `internal/contracts/contracts.go` — `type Source struct{...}` renamed to `type SourceSpec struct{...}`; `Sources []Source` -> `Sources []SourceSpec`; `func (c *Contract) UpsertSource(s Source)` -> `UpsertSource(s SourceSpec)`. JSON wire format unchanged (the JSON tag on the field is `sources`, on the struct fields is `url`/`fetched_at`/`sha256`).
- `internal/contracts/embedded.go` — `BundledSource() Source` -> `BundledSource() SourceSpec`; doc comment updated.
- `internal/burrow/contracts_cmd.go` — 3 call sites updated: `contracts.Source{...}` -> `contracts.SourceSpec{...}`, `var upstreamSources []contracts.Source` -> `[]contracts.SourceSpec`.
- `internal/burrow/scrape_cmd.go` — 1 call site updated similarly.

## Verbatim Notice Text Verification

The stderr notice format string in `resolution.go` line 121-123:
```go
fmt.Fprintf(stderr,
    "Note: using bundled contract (no on-disk contract found at %s). "+
        "Run `burrow contracts sync` to fetch latest.\n", paths)
```

Matches CONTEXT.md locked decision (line 23):
> Format: `Note: using bundled contract (no on-disk contract found at <searched paths>). Run \`burrow contracts sync\` to fetch latest.`

`TestResolve_BundledFallback` asserts these substrings are all present:
- `"Note: using bundled contract"`
- `"(no on-disk contract found at"`
- `"contract.json"`  (i.e., the searched path includes the joined `contract.json` filename)
- `` "Run `burrow contracts sync` to fetch latest." ``

The `<searched paths>` slot resolves to `(no config dir set)` when ConfigDir was empty (defensive — doesn't happen in practice because production callers always set ConfigDir from `deps.Config.Dir`).

## RED -> GREEN Test Transitions (CONT-03)

| Test | Before | After | What it pins |
|------|--------|-------|--------------|
| `TestResolve_FlagWins` | SKIP | **PASS** | Flag wins over env+config+embedded; no stderr notice |
| `TestResolve_EnvBeatsConfig` | SKIP | **PASS** | Env wins over config+embedded; no stderr notice |
| `TestResolve_ConfigBeatsBundled` | SKIP | **PASS** | Config wins over embedded; no stderr notice |
| `TestResolve_BundledFallback` | SKIP | **PASS** | Embedded reached; verbatim notice on stderr |
| `TestResolve_BundledNoticeOnce` | SKIP | **PASS** | Shared Once -> 1 notice; fresh Once -> notice per call |
| `TestResolve_FlagMissingFileErrors` | SKIP | **PASS** | Missing flag path -> error wrapping os.ErrNotExist + path |

Verified: `go test ./internal/contracts/... -count=1 -run 'TestResolve_' -v` exits 0 with 6x `--- PASS`.

## Decisions Made

1. **`ResolveOpts.NoticeOnce` per-test pattern works.** Confirmed by `TestResolve_BundledNoticeOnce`: a `&sync.Once{}` shared across two calls fires the notice exactly once; two fresh `&sync.Once{}` instances each fire their own notice. The package-level `bundledNoticeOnce` is the production default (when `NoticeOnce: nil`); production callers don't think about it. Tests opt into isolation explicitly.
2. **Explicit os.Stat pre-check on flag/env branches.** `contracts.Load()` returns `(Default(), nil)` on `os.ErrNotExist` by design (it's the way Phase-1 init-from-blank works). Without a pre-check, a missing `--contract /does/not/exist.json` would silently return an empty contract — violating the CONT-03 rule that explicit user-pointed paths are hard errors. Solution: `os.Stat(p)` first; if it fails, return wrapped error. Same for env branch.
3. **Type rename Source -> SourceSpec for the existing struct.** Required by must_haves spec (`type Source string`) and acceptance criteria (`grep -q 'type Source string'`). The existing struct is semantically a "source spec" anyway (URL + FetchedAt + SHA256 = OpenAPI spec provenance). Mechanical rename across 5 files; JSON wire format preserved (the JSON tag is `sources`).
4. **Stat error other than NotExist -> wrapped error in step 3.** If `os.Stat(configPath)` fails with permission-denied or similar, return a wrapped error rather than silently falling through to embedded. This distinguishes "file is missing -> fall through" from "something is wrong -> surface it" — matters for diagnostic UX (e.g., user with bad config-dir permissions deserves to know).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Type name conflict: existing `type Source struct` collided with planned `type Source string`**
- **Found during:** Task 1 (first `go build` after writing resolution.go)
- **Issue:** The plan's `<interfaces>` section and must_haves locked `type Source string` for the resolution-chain enum, but `internal/contracts/contracts.go` line 25 already defines `type Source struct { URL, FetchedAt, SHA256 }` — used by `Contract.Sources []Source`, `UpsertSource()`, `BundledSource()` (in 02-01's embedded.go), and 4 call sites in `internal/burrow/`. The planner's RESEARCH.md (lines 213-221 vs 247-255) literally specs both — internally inconsistent. Build error: `Source redeclared in this block ... invalid constant type Source`.
- **Fix:** Renamed existing struct to `SourceSpec` (semantically: an OpenAPI spec source for provenance). Updated:
  - `Contract.Sources []Source` -> `[]SourceSpec`
  - `UpsertSource(s Source)` -> `UpsertSource(s SourceSpec)`
  - `BundledSource() Source` -> `BundledSource() SourceSpec` (in 02-01's embedded.go)
  - 3 call sites in `internal/burrow/contracts_cmd.go`
  - 1 call site in `internal/burrow/scrape_cmd.go`
  Total: 5 files modified for the rename ripple. JSON wire format unchanged (the JSON tag is `sources` on the slice field and `url`/`fetched_at`/`sha256` on the struct fields — type name is invisible to JSON).
- **Files modified:** internal/contracts/contracts.go, internal/contracts/embedded.go, internal/burrow/contracts_cmd.go, internal/burrow/scrape_cmd.go (resolution.go + resolution_test.go are the new code, not the rename targets).
- **Verification:** `go build ./...` exits 0; `go test ./... -count=1 -race` PASS across all 11 packages (the existing 02-01 TestBundled_* tests still pass — they don't reference the struct type name directly); JSON round-trip for `Sources` field preserved (the existing TestBundled_* asserts a 202-endpoint, 5-source contract loads cleanly).
- **Committed in:** `8bc4acf` (Task 1 commit).

---

**Total deviations:** 1 auto-fixed (Rule 1 — bug fix to plan spec to resolve a planner-side internal contradiction).
**Impact on plan:** Single mechanical rename to satisfy must_haves' locked `type Source string`. No scope creep; new `Source` enum + constants exactly as planned; existing struct's responsibilities and JSON wire format preserved. Follow-on plans (02-04, 02-05, 02-06) are unaffected — they reference `BundledSource()` (now returns `SourceSpec`) and the new `Source` enum (now correctly named).

## Issues Encountered

- **`git status` was noisy with `.gocache/` deletions.** The repo has a tracked `.gocache/` tree with thousands of files showing as deleted in `git status` (likely from a prior cleanup). Did not stage any of those — only added the 5 intentional files via explicit `git add` paths. Out of scope for this plan; logged here for visibility.
- **Plan-spec acceptance criteria used `min_lines: 80` for resolution.go.** Final file is 151 lines (above the floor). The plan's `min_lines` was a planner-side estimate; actual line count is higher because of the SourceSpec rename's required doc comment in contracts.go (added 7 lines explaining the SourceSpec vs Source distinction). resolution.go itself is 151 lines including comments and is well above the 80-line floor.

## Next Phase Readiness

- **02-04 (key-scope-mismatch) unblocked.** Can call `contracts.Resolve(opts)` to load the contract before walking it for endpoint scope checks. The new `Source` enum is irrelevant to 02-04 (it doesn't care which step matched).
- **02-05 (per-service-base-urls) unblocked.** Same — `Resolve()` returns a `Contract` whose `Endpoints[i].BaseURL` is what `BaseURLFor()` resolves against.
- **02-06 (doctor-expansion) unblocked.** Doctor will:
  1. Call `contracts.Resolve(opts)` to get the active `(Contract, Source, error)`.
  2. Print "Contract source: <source>" using the `Source` string ("flag" / "env" / "config" / "embedded").
  3. If source is "flag" or "env" or "config", print the resolved on-disk path (use `SearchedPaths(opts)[0]`).
  4. Print endpoint count by `key_scope` for "Bundled contract: 202 endpoints (170 account / 28 stream / 4 storage)" style line.

## Self-Check

- [x] `internal/contracts/resolution.go` exists (151 lines, 2 exported funcs).
- [x] `internal/contracts/resolution_test.go` exists (no `t.Skip("RED` markers).
- [x] Commit `8bc4acf` (Task 1) present in `git log`.
- [x] Commit `e5d23df` (Task 2) present in `git log`.
- [x] `go build ./...` exits 0.
- [x] `go test ./... -count=1 -race` exits 0 across all 11 packages.
- [x] `gofmt -l` clean on all 6 touched files (resolution.go, resolution_test.go, contracts.go, embedded.go, contracts_cmd.go, scrape_cmd.go).
- [x] All 6 `TestResolve_*` show `--- PASS`.
- [x] Pre-existing `TestBundled_*` (02-01) and `TestMerge_*` (02-03) and contracts_sync tests still PASS.
- [x] `go.mod` / `go.sum` unchanged from before plan started.

## Self-Check: PASSED

---
*Phase: 02-contract-bundling-key-scope*
*Plan: 02 — contract-resolution*
*Completed: 2026-05-04*
