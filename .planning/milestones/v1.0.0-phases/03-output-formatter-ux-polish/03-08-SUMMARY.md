---
phase: 03-output-formatter-ux-polish
plan: 08
subsystem: cli
tags: [output-formatter, --output, --debug, --no-color, stdout-purity, DoctorReport, ux-finalize]

requires:
  - phase: 03-output-formatter-ux-polish
    provides: "format.For factory + jsonFormatter (03-01) / yamlFormatter (03-02) / tableFormatter (03-03) + ColorEnabled+IsTTY (03-04)"
  - phase: 03-output-formatter-ux-polish
    provides: "DebugTransport + redactHeaders (03-05); versionCommand (03-06); cli.Command Examples + grouped root help (03-07)"
  - phase: 02-contract-bundling-key-scope
    provides: "contracts.Resolve bundled-fallback notice (already on stderr — invariant preserved)"
  - phase: 01-http-stability-credential-hardening
    provides: "httputil transport stack (rate-limit/retry) — DebugTransport composes outermost above this stack"
provides:
  - "Global --debug + --no-color flags recognized at any position in the args list"
  - "App.Run wraps App.HTTP.Transport with DebugTransport (outermost) when --debug set"
  - "endpoints list/resolve, contracts show/validate, doctor: --output json|yaml|table|tsv"
  - "api: --output json|yaml (parse-and-reformat); table/tsv politely error"
  - "Legacy --json flag preserved as alias for --output json (endpoints list/resolve, contracts show)"
  - "DoctorReport struct populated and emitted via formatter when --output != table"
  - "Stdout-purity guarantee: every read command with --output json passes json.Valid(stdout)"
  - "format.NewTable(color, width) constructor exposed for callers needing explicit control"
affects: [phase-04-shell-completions, phase-05-release]

tech-stack:
  added: []
  patterns:
    - "Global flag preprocessor: extractGlobalFlags scans for --debug/--no-color in any position, --     terminator switches to passthrough mode"
    - "Transport re-wrap in App.Run AFTER --debug parse but BEFORE initDeps (chicken-and-egg fix per RESEARCH.md Pattern 7)"
    - "resolveOutputName(--output, legacy --json, default) reduces three flag inputs to a single canonical formatter name"
    - "formatRead(a, name, data) is the canonical write path: NewTable for table+TTY+!NoColor; format.For for json/yaml/tsv"
    - "Tabler adapter pattern: endpointTableRow controls table column choice (METHOD|PATH|SCOPE|BASE_URL); JSON/YAML hand the typed slice directly"
    - "api --output validation: json/yaml require json.Valid response; table/tsv politely error (RESEARCH.md Q9 Option 3)"
    - "doctor data-collection-then-render split: build DoctorReport first, dispatch by --output, human path renders from same locals"

key-files:
  created:
    - "internal/burrow/app_test.go - TestExtractGlobalFlags + TestDebug_OutputJSONStdoutClean + TestColor_NoColorFlag"
  modified:
    - "internal/burrow/app.go - App.Debug + App.NoColor fields; extractGlobalFlags; transport re-wrap"
    - "internal/burrow/endpoints_cmd.go - --output on list/resolve; endpointTableRow Tabler; resolveOutputName + formatRead helpers"
    - "internal/burrow/contracts_cmd.go - --output on show/validate; contractsValidateReport"
    - "internal/burrow/doctor_cmd.go - --output flag; full DoctorReport population (moved from phase3_placeholders.go); collectDoctorEnvVars"
    - "internal/burrow/api_cmd.go - --output json|yaml passthrough-reformat; table/tsv error politely"
    - "internal/burrow/output_integration_test.go - 18 RED→GREEN integration tests for --output across all 5 read commands + api"
    - "internal/burrow/stdout_purity_test.go - 8 stdout-purity tests covering each read command + safety-net cross-command sweep"
    - "internal/format/format.go - NewTable(color, width) constructor"
  deleted:
    - "internal/burrow/phase3_placeholders.go - DoctorReport moved to doctor_cmd.go (its real home)"

key-decisions:
  - "Global flag preprocessor over cli.Runner extension: extractGlobalFlags filters --debug/--no-color from args before subcommand dispatch, accepting any position. Avoids reworking cli.parseGlobal/parseInterspersed which are pinned by 03-07's grouped-root-help tests"
  - "Transport re-wrap in App.Run after global flag parse and BEFORE initDeps (so deps.HTTP captures the wrapped client). Resolves the chicken-and-egg per RESEARCH.md Pattern 7 without threading --debug through httputil.Options"
  - "endpoints list/resolve: split JSON/YAML path (typed slice → snake_case JSON tags drive field names) from table/TSV path (Tabler adapter for column control). Avoids the reflection-pitfall (Pitfall 7) where the JSON-roundtrip fallback emits a 10-column unreadable grid"
  - "api --output table|tsv politely errors with usage hint pointing at json|yaml (RESEARCH.md Q9 Option 3). Passthrough remains the default — no flag = pre-Phase-3 behavior verbatim, preserving binary-payload pipelines"
  - "doctor structured path: build DoctorReport first, dispatch by --output, then either return early (json/yaml/tsv) or render the existing human format using the same collected locals. Eliminates duplication between data-collection and human-render"
  - "DoctorReport.Contract.Source uses canonical enum values ('flag'|'env'|'config'|'embedded'); the human render keeps using 'bundled' for embedded so existing CONT-07 tests are unchanged"
  - "Empty results emit '[]' (json) or empty table — '(none)' / '(no matches)' courtesy on stderr only when --output table. Pins UX-03 stdout-purity"
  - "format.NewTable(color, width) exported alongside For('table'). Callers needing explicit color control (i.e., honoring App.NoColor + IsTTY) use NewTable; For('table') stays a zero-config default"

patterns-established:
  - "extractGlobalFlags preprocessor: any-position global flag parsing without touching cli.Runner.parseGlobal — '--' terminator switches to passthrough"
  - "resolveOutputName(flag, legacyAlias, default): canonical reducer for --output + legacy --json + per-command default"
  - "formatRead(a, name, data): single write path for read commands with NoColor + IsTTY-aware table construction"
  - "Build-once-render-twice for doctor: DoctorReport populated unconditionally; --output decides whether to dispatch to formatter or run the existing human render block"
  - "Tabler adapter for table column control: define endpointTableRow at package scope (Go forbids methods on local types); convert []ConcreteType to []format.Tabler at the call site"

requirements-completed: [UX-02, UX-03, UX-05, UX-06, TEST-04]

duration: 13min
completed: 2026-05-04
---

# Phase 3 Plan 08: Wireup — `--output`, `--debug`, `--no-color`, DoctorReport Summary

**`--output json|yaml|table|tsv` wired across all 5 read commands plus `api` (json|yaml only); global `--debug` outermost-wraps App.HTTP.Transport with DebugTransport; `--no-color` plumbed to NewTable; DoctorReport populated and emitted via formatter; stdout-purity invariant locked by 8 dedicated tests; phase3_placeholders.go deleted (DoctorReport moved to doctor_cmd.go).**

## Performance

- **Duration:** 13 min
- **Started:** 2026-05-04T20:12:18Z
- **Completed:** 2026-05-04T20:25:00Z (approx)
- **Tasks:** 3
- **Files modified:** 8 (1 created, 6 modified, 1 deleted)

## Accomplishments

- Global `--debug` flag wraps `App.HTTP.Transport` with `DebugTransport{Base: existing, W: a.Err}` as the outermost layer (so each retry/rate-limit attempt logs independently per RESEARCH.md Pattern 7).
- Global `--no-color` flag stashed on `App.NoColor`; consumed by `formatRead` when constructing `tableFormatter` so ANSI bold is suppressed regardless of TTY state.
- All 5 read commands (`endpoints list`, `endpoints resolve`, `contracts show`, `contracts validate`, `doctor`) accept `--output json|yaml|table|tsv` with sensible per-command defaults.
- `api` accepts `--output json|yaml` (validates response is JSON, then reformats); `api --output table|tsv` politely errors with a hint to use json or yaml.
- Legacy `--json` flag preserved as alias for `--output json` on the three commands that had it.
- Stdout pollution sites at `endpoints_cmd.go` (the historical `(none)` and `(no matches)` lines) eliminated — empty results now emit `[]` for json/yaml and an empty table for table, with the human courtesy message routed to stderr only.
- TEST-04 stdout-purity harness: 8 dedicated tests asserting `json.Valid(stdout)` for every read command + safety-net `TestStdoutPurity_NoStdoutPollutionInReadCommands` cross-checking forbidden tokens (`"Note:", "Warning:", "DEBUG ", "(none)", "(no matches)"`) never appear on stdout.
- `phase3_placeholders.go` deleted — `DoctorReport` and its sub-structs moved to `doctor_cmd.go` (their real home). All structured doctor output flows through this struct.

## Task Commits

1. **Task 8-1: Add global --debug + --no-color flags; wrap transport on --debug** — `4575ee1` (feat)
2. **Task 8-2: Wire --output across read commands; promote DoctorReport to doctor_cmd; add format.NewTable** — `e60dcca` (feat)
3. **Task 8-3: TEST-04 stdout-purity harness across all read commands** — `86eae4d` (test)
4. **Task 8-3 follow-up: Remove phase3_placeholders.go** — `b696f8f` (chore — gsd-tools commit didn't pick up the deletion in 86eae4d, committed separately with `git rm`)

## Files Created/Modified

- `internal/burrow/app.go` — Added `Debug bool`, `NoColor bool` fields to App; new `extractGlobalFlags` helper; `Run` re-wraps `App.HTTP.Transport` with `DebugTransport` when `--debug` set, then dispatches to runner with the filtered args.
- `internal/burrow/app_test.go` — NEW. Table-driven `TestExtractGlobalFlags` covering 7 positional cases + `--` terminator. Plus `TestDebug_OutputJSONStdoutClean` and `TestColor_NoColorFlag`.
- `internal/burrow/endpoints_cmd.go` — Added `--output` flag to `list` and `resolve` subcommands; package-level `endpointTableRow` Tabler adapter; `resolveOutputName` and `formatRead` helpers (shared with contracts/doctor); `endpointTablerSlice` converter; legacy `--json` flag retained as alias. Removed `encoding/json` import (no longer used).
- `internal/burrow/contracts_cmd.go` — Added `--output` to `show` and `validate`; `contractsValidateReport` struct for structured output. `show` preserves the existing human path verbatim under `--output table`. Removed `encoding/json` import.
- `internal/burrow/doctor_cmd.go` — Added `DoctorReport` + sub-structs (moved from `phase3_placeholders.go`); refactored to build the report unconditionally and dispatch by `--output`. Human render path (default `--output table`) preserved verbatim — uses the same collected locals (`sourceDisplay`, `account/storage/stream/unknown`, `storeName`, `probeResults`). Added `collectDoctorEnvVars` helper.
- `internal/burrow/api_cmd.go` — Added `--output` flag with json/yaml/passthrough/error semantics. Empty `--output` (default) preserves the pre-Phase-3 passthrough behavior verbatim including binary support and `--pretty`. `--output json|yaml` validates the response is JSON, then re-emits via the formatter.
- `internal/burrow/output_integration_test.go` — 18 RED→GREEN tests covering: per-format outputs (json/yaml/table/tsv) across endpoints list, plus single-format coverage for resolve/show/validate/doctor; api passthrough/yaml/table-error; legacy `--json` alias; default human path preservation; empty-results emit `[]`; on-disk contract path. Imports `gopkg.in/yaml.v3` (test-only) for round-trip parsing.
- `internal/burrow/stdout_purity_test.go` — 8 tests: per-command `json.Valid(stdout)` (5 commands), notice-on-stderr regression guard, no-matches `[]` emission, debug-doesn't-pollute, plus a safety-net cross-command sweep that asserts forbidden tokens never land on stdout.
- `internal/format/format.go` — Added `NewTable(color bool, width int) Formatter` constructor for callers needing explicit color/width control. `For("table")` retained as zero-config default.
- `internal/burrow/phase3_placeholders.go` — DELETED. `DoctorReport` and sub-structs moved to `doctor_cmd.go`; placeholder file no longer needed.

## Decisions Made

See frontmatter `key-decisions` section for the full set. Headlines:

- **Global flag preprocessor over `cli.Runner` extension.** Adding `--debug`/`--no-color` to every command's flagset (the alternative recommended in RESEARCH.md Q12 "Concern A") would require touching every `Flags:` closure. The preprocessor approach (`extractGlobalFlags`) is one ~25-line helper applied once in `App.Run`, accepts any position, and respects the `--` terminator. The 03-07 grouped-root-help tests stay untouched.
- **Transport re-wrap in `App.Run` after global parse, before `initDeps`.** This is the chicken-and-egg fix from RESEARCH.md Pattern 7. `NewApp` builds the un-debugged transport; `Run` wraps it after parsing globals so `deps.HTTP` captures the wrapped client (since `initDeps` does `deps.HTTP = a.HTTP`).
- **Split JSON/YAML path from table/TSV path for endpoints.** JSON/YAML hand the typed `[]contracts.Endpoint` directly (snake_case JSON tags drive field names — exactly what consumers expect: `method`, `path`, `key_scope`, `base_url`, etc.). Table/TSV use the `endpointTableRow` Tabler adapter for the 4-column METHOD|PATH|SCOPE|BASE_URL view chosen in CONTEXT.md. The reflection fallback would emit 10+ columns and break readability (RESEARCH.md Pitfall 7).
- **api `--output table|tsv` politely errors.** RESEARCH.md Q9 Option 3 — table/tsv require structural knowledge the api command lacks. The error message points users at json|yaml. Passthrough (no flag) remains the default for binary/non-JSON payloads.
- **doctor build-once-render-twice.** Build the `DoctorReport` unconditionally during data collection, then either dispatch to the formatter (json/yaml/tsv) or fall through to the existing human render block (which reuses the same locals). Eliminates duplication and guarantees the structured form has every field the human form computes.
- **Empty results emit `[]` not `(none)`.** UX-03 stdout-purity invariant. Human courtesy message routed to `a.Err` only when `--output table` (default).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] gsd-tools `commit` did not stage file deletion**

- **Found during:** Task 8-3 commit
- **Issue:** `gsd-tools commit --files internal/burrow/phase3_placeholders.go` (the file already deleted on disk via Task 8-2's `rm`) returned `committed:true` but the resulting commit (`86eae4d`) did NOT include the deletion. `git status` still showed ` D internal/burrow/phase3_placeholders.go` afterward. The Task 8-2 commit had also missed it.
- **Fix:** Used `git rm internal/burrow/phase3_placeholders.go` followed by an explicit `git commit -m '…'` to land the deletion. Created an extra commit (`b696f8f`) on top of the Task 8-3 commit. The final repo state is correct (file gone, success criteria `! test -f internal/burrow/phase3_placeholders.go` met).
- **Files modified:** internal/burrow/phase3_placeholders.go (deleted)
- **Verification:** `git status -- internal/burrow/` clean; `! test -f internal/burrow/phase3_placeholders.go` passes; full test suite still green.
- **Committed in:** `b696f8f` (chore commit — separate from per-task commits)

**2. [Rule 1 - Bug] Pre-existing `gofmt -l` failures in unrelated test files**

- **Found during:** Final verification
- **Issue:** `gofmt -l internal/burrow/` flags `contracts_import_openapi_test.go` and `http_mock_test.go` for trailing blank lines. These were already in the tree before this plan started.
- **Fix:** Out of scope per the SCOPE BOUNDARY rule. NOT fixed in this plan. All files I created/modified pass `gofmt -l` cleanly.
- **Files affected:** `internal/burrow/contracts_import_openapi_test.go`, `internal/burrow/http_mock_test.go` (logged for future cleanup)

---

**Total deviations:** 2 (1 auto-fixed for blocking; 1 logged out-of-scope)
**Impact on plan:** Zero scope creep. The deletion was always intended; only the tooling needed an extra commit. The gofmt issues predate this plan.

## Issues Encountered

- The `TestNoOutputFlag_DefaultsToTable` test asserts the first stdout line contains `METHOD`, which only became true after Task 8-2 wired the table formatter as the default. Initial run failed (RED) because the legacy `endpoints list` no-flag path emitted `METHOD\tPATH\tDOCS_URL` rows directly to stdout via `fmt.Fprintf` — the new format renders headers as `METHOD  PATH  SCOPE  BASE_URL`. The test was written deliberately to capture this column-set transition; behavior matches the plan and CONTEXT.md decision.

## Verification

```bash
# Success criteria checks
grep -c '"output"' internal/burrow/endpoints_cmd.go internal/burrow/contracts_cmd.go internal/burrow/doctor_cmd.go
# → endpoints: 2, contracts: 2, doctor: 1 (sum=5; ≥3 ✓)

grep -q "Debug.*bool" internal/burrow/app.go         # ✓
grep -q "NoColor.*bool" internal/burrow/app.go       # ✓
grep -q "extractGlobalFlags" internal/burrow/app.go  # ✓
grep -q "DebugTransport{Base:" internal/burrow/app.go # ✓
grep -q "func NewTable" internal/format/format.go    # ✓

! test -f internal/burrow/phase3_placeholders.go     # ✓
! grep -E 'fmt\.Fprintln\(a\.Out, "\(none\)"\)' internal/burrow/endpoints_cmd.go      # ✓
! grep -E 'fmt\.Fprintln\(a\.Out, "\(no matches\)"\)' internal/burrow/endpoints_cmd.go # ✓

! grep -rn 'yaml.v3' $(find . -name '*.go' ! -name '*_test.go' ! -path './.gocache/*') # ✓ (no runtime use)

go build ./...                                       # ✓
go test -race ./... -count=1                         # ✓ all packages green
go test ./internal/burrow/... -run '^TestStdoutPurity_' -count=1     # ✓
go test ./internal/burrow/... -run '^TestEndpoints.*_Output|^TestContractsShow_Output|^TestContractsValidate_Output|^TestDoctor_Output|^TestAPI_Output|^TestLegacyJSONFlag|^TestNoOutputFlag' -count=1 # ✓
```

All RED tests from Wave 0 (output_integration_test.go skip-stubs and stdout_purity_test.go skip-stubs) are now GREEN. Phase 3 is mechanically complete.

## Phase 3 Mechanical Completion Note

Per the plan's `<output>` section: "Phase 3 is mechanically complete: every UX-01..07 + TEST-03 + TEST-04 RED test from Wave 0 is GREEN."

Wave 0 RED tests landed in plan 03-00 across:
- `internal/format/*_test.go` — UX-01 (Formatter, For, edge cases), UX-02 (per-format outputs), UX-06 (color)
- `internal/burrow/output_integration_test.go` — UX-02 (per-command --output)
- `internal/burrow/stdout_purity_test.go` — UX-03 + TEST-04
- `internal/burrow/debug_test.go` — UX-05 (DebugTransport, redaction)
- `internal/burrow/version_cmd_test.go` — UX-04
- `internal/burrow/help_examples_test.go` — UX-07

Plans 03-01 through 03-07 turned each per-package RED set GREEN (formatters, color, debug, version, help). 03-08 turned the cross-command integration GREEN (output_integration_test.go + stdout_purity_test.go) — the final wave.

## Next Phase Readiness

- Phase 3 complete; all UX-* + TEST-03 + TEST-04 requirements met.
- Phase 4 (shell completions) can use `cli.Command.Examples` infrastructure from 03-07 to generate per-flag completion hints.
- Phase 5 (release/CI) inherits the now-stable structured output surface; manpage generation can read `--help` text directly.
- No blockers.

## Self-Check: PASSED

- [x] internal/burrow/app.go — modified (4575ee1)
- [x] internal/burrow/app_test.go — created (4575ee1)
- [x] internal/burrow/endpoints_cmd.go — modified (e60dcca)
- [x] internal/burrow/contracts_cmd.go — modified (e60dcca)
- [x] internal/burrow/doctor_cmd.go — modified (e60dcca)
- [x] internal/burrow/api_cmd.go — modified (e60dcca)
- [x] internal/burrow/output_integration_test.go — modified (e60dcca)
- [x] internal/burrow/stdout_purity_test.go — modified (86eae4d)
- [x] internal/format/format.go — modified (e60dcca)
- [x] internal/burrow/phase3_placeholders.go — deleted (b696f8f)
- [x] commits 4575ee1, e60dcca, 86eae4d, b696f8f exist in git log
- [x] Full test suite green: `go test -race ./... -count=1`
- [x] No runtime yaml.v3 imports
- [x] All success-criteria grep checks pass

---
*Phase: 03-output-formatter-ux-polish*
*Completed: 2026-05-04*
