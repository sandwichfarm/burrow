---
phase: 03-output-formatter-ux-polish
plan: 00
subsystem: testing
tags: [red-stubs, scaffolding, yaml.v3, golden-fixtures, formatter, output, debug-transport, doctor-report]

# Dependency graph
requires:
  - phase: 02-contract-bundling-key-scope
    provides: "Approach B (t.Skip + godoc-as-active-code) RED stub convention; contracts.Endpoint shape with KeyScope/UserDefined/Deprecated; doctor command body to refactor for --output"
  - phase: 01-http-stability-credential-hardening
    provides: "httputil transport stack (DebugTransport will compose outside it); roundTripperFunc + newResponse test helpers in internal/burrow/http_mock_test.go"
provides:
  - "Phase 3 RED test contract: 12 RED test files with 72 PLAN_3-NN skip stubs across internal/format and internal/burrow"
  - "5 golden fixture files in internal/format/testdata/ pinning expected JSON/YAML/table/TSV emission for the 2-endpoint canonical input"
  - "internal/format/format.go placeholder declaring Formatter interface, For factory, Tabler interface, IsTTY/ColorEnabled helpers (all returning zero values)"
  - "internal/burrow/phase3_placeholders.go declaring DebugTransport, redactHeaders, DoctorReport (+ 4 sub-structs), versionCommand"
  - "gopkg.in/yaml.v3 v3.0.1 added to go.mod as TEST-ONLY runtime-invariant-preserving dep — no non-test source imports it"
affects: ["03-01 formatter-pkg", "03-02 yaml-emitter", "03-03 table-renderer", "03-04 color-and-no-color", "03-05 debug-transport", "03-06 version-json", "03-07 help-examples", "03-08 wire-output"]

# Tech tracking
tech-stack:
  added: ["gopkg.in/yaml.v3 v3.0.1 (TEST-ONLY — present in require directive, imported only from internal/format/yaml_test.go)"]
  patterns:
    - "Approach B RED stubs: t.Skip(\"PLAN_3-NN: implementation pending\") + godoc body explaining what 03-NN will assert; symbol references via blank assignment for compile pressure"
    - "Test-only dependency: package goes in go.mod require directive, kept alive by an explicit import from a single _test.go file (yaml_test.go), invariant verified by grep across all non-_test.go sources"
    - "Phase placeholders file: phase3_placeholders.go declares all symbols downstream plans will introduce so test files compile against literal symbol names today"

key-files:
  created:
    - "internal/format/format.go (placeholder package + Formatter/Tabler interfaces + For/IsTTY/ColorEnabled stubs)"
    - "internal/format/format_test.go (6 RED stubs for For() factory)"
    - "internal/format/json_test.go (3 RED stubs for jsonFormatter)"
    - "internal/format/yaml_test.go (7 RED stubs incl. round-trip via gopkg.in/yaml.v3)"
    - "internal/format/table_test.go (8 RED stubs for table + width logic)"
    - "internal/format/tsv_test.go (6 RED stubs for tsv + RFC-4180 quoting)"
    - "internal/format/color_test.go (5 RED stubs for NO_COLOR/TTY/--no-color gates)"
    - "internal/format/testdata/expected_endpoints.json"
    - "internal/format/testdata/expected_endpoints.yaml"
    - "internal/format/testdata/expected_endpoints.table"
    - "internal/format/testdata/expected_endpoints.tsv"
    - "internal/format/testdata/expected_doctor.json"
    - "internal/burrow/phase3_placeholders.go (DebugTransport, redactHeaders, DoctorReport + sub-structs, versionCommand stubs)"
    - "internal/burrow/debug_test.go (8 RED stubs for DebugTransport redaction + stdout-purity)"
    - "internal/burrow/version_cmd_test.go (5 RED stubs for version --json shape)"
    - "internal/burrow/help_examples_test.go (3 RED stubs for per-command Examples + root-help grouping)"
    - "internal/burrow/output_integration_test.go (13 RED stubs for --output flag matrix across read commands)"
    - "internal/burrow/stdout_purity_test.go (8 RED stubs for json.Valid stdout purity + notice-to-stderr)"
  modified:
    - "go.mod (added gopkg.in/yaml.v3 v3.0.1 require)"
    - "go.sum (yaml.v3 + transitive check.v1 hashes)"

key-decisions:
  - "Used Approach B (t.Skip + godoc-as-active-code) for ALL Phase 3 RED stubs — same convention Phase 1 plan 01-00 and Phase 2 plan 02-00 used. Approach A (compile-RED) would block 'go build ./...' and freeze Phase 1/2 tests."
  - "Placeholder symbols are valid Go (return nil/false/empty values) so test files reference them via blank assignment without ever invoking behavior. Downstream plans replace bodies; signatures remain stable."
  - "yaml.v3 import lives only in internal/format/yaml_test.go. A blank assignment 'var _ yaml.Decoder' in TestYAML_RoundTrip keeps go mod tidy from removing it. Verified: grep across all non-test .go files returns zero matches."
  - "Golden fixture for expected_endpoints.table uses NO_COLOR-style plain output (no ANSI). 03-03 will assert byte-equality against this file with NO_COLOR=1 set in the test environment."
  - "DoctorReport struct in phase3_placeholders.go uses snake_case JSON tags so YAML emission via JSON round-trip (RESEARCH Pattern 3) inherits the same keys without per-formatter tag work."

patterns-established:
  - "Test-only dependency invariant: 'grep -rn yaml\\.v3 \\$(find . -name *.go ! -name *_test.go ! -path ./.gocache/*)' returns zero matches. Phase 3 verifier and downstream plans rely on this command verbatim."
  - "Phase placeholder file convention: single phase3_placeholders.go in internal/burrow declares ALL symbols 03-NN will introduce so test files compile. Each stub returns a zero value and includes 'PLAN_3-NN: implementation pending' marker comment."
  - "RED stub message format: t.Skip(\"PLAN_3-NN: implementation pending\") where NN is the plan number that will turn the stub GREEN. Grepping for 'PLAN_3-' shows downstream plan-to-test mapping at a glance."

requirements-completed: [UX-01, UX-02, UX-03, UX-04, UX-05, UX-06, UX-07, TEST-03, TEST-04]

# Metrics
duration: 6min
completed: 2026-05-04
---

# Phase 3 Plan 00: Wave 0 Test Scaffolding Summary

**12 RED test files + 5 golden fixtures + 2 placeholder source files pinning the test contract for UX-01..07/TEST-03/04, with gopkg.in/yaml.v3 as a TEST-ONLY dep that 03-01..03-08 will turn GREEN.**

## Performance

- **Duration:** 6 min
- **Started:** 2026-05-04T19:21:17Z
- **Completed:** 2026-05-04T19:27:32Z
- **Tasks:** 3
- **Files modified:** 19 (17 new + go.mod + go.sum)

## Accomplishments
- Pinned the test contract for every Phase 3 requirement (UX-01..07, TEST-03, TEST-04) — 72 RED stubs across 12 test files all skip with `PLAN_3-NN: implementation pending` markers naming the plan that will turn each one GREEN.
- Added `gopkg.in/yaml.v3 v3.0.1` as a TEST-ONLY dependency: present in `go.mod` `require` block, imported only by `internal/format/yaml_test.go`, verified absent from every non-test source file via grep across `internal/**/*.go` and `cmd/**`.
- Created 5 golden fixtures (`expected_endpoints.{json,yaml,table,tsv}` + `expected_doctor.json`) capturing the byte-exact output the Wave 1/2/3 formatters must produce for the canonical 2-endpoint input.
- Declared all Phase 3 symbols (`Formatter`, `For`, `Tabler`, `IsTTY`, `ColorEnabled`, `DebugTransport`, `redactHeaders`, `DoctorReport` + 4 sub-structs, `versionCommand`) as zero-value stubs so test files compile against the locked interfaces today.

## Task Commits

Each task was committed atomically:

1. **Task 0-1: yaml.v3 dep + 5 golden fixtures** — `0cf1db9` (chore)
2. **Task 0-2: 6 internal/format RED stubs + format.go placeholder** — `bd2d7be` (test)
3. **Task 0-3: 5 internal/burrow RED stubs + phase3_placeholders.go** — `560cf69` (test)

## Files Created/Modified

### `internal/format/` (new package)
- `format.go` — placeholder package: declares `Formatter` interface, `For` factory stub, `Tabler` interface, `IsTTY`/`ColorEnabled` helper stubs. All return zero values so the package compiles and test stubs can reference symbols by name.
- `format_test.go` — 6 RED stubs for `For()` factory: json, yaml, table, tsv selection + unknown/empty error paths.
- `json_test.go` — 3 RED stubs: empty slice → `[]\n`, nested struct golden match, no trailing garbage.
- `yaml_test.go` — 7 RED stubs incl. golden-match, round-trip via `gopkg.in/yaml.v3`, empty/nested cases, special-char quoting (Pitfall 5), deterministic map order (Pitfall 2).
- `table_test.go` — 8 RED stubs: Tabler interface, JSON-fallback, empty data, golden-match, width detection (default 120, $COLUMNS, <20 fallback), 80% truncation.
- `tsv_test.go` — 6 RED stubs: golden-match, RFC-4180 quoting on tab/newline/quote, plain cells unquoted, empty data emits header only.
- `color_test.go` — 5 RED stubs: NO_COLOR env, --no-color flag, non-TTY, structured-formats-never-colored.

### `internal/format/testdata/` (golden fixtures)
- `expected_endpoints.json` — 2 endpoints, 2-space indent, alphabetical key order matches `contracts.Endpoint` JSON tags.
- `expected_endpoints.yaml` — block-style, sorted keys per Pattern 3, matches what the custom emitter will produce.
- `expected_endpoints.table` — header + 2 data rows, columns padded to longest cell, no ANSI (NO_COLOR baseline).
- `expected_endpoints.tsv` — header + 2 data rows, tab-separated, no quoting (no special chars in canonical input).
- `expected_doctor.json` — minimal `DoctorReport` shape per RESEARCH Q10, simplified (empty arrays/maps).

### `internal/burrow/` (extends existing package)
- `phase3_placeholders.go` — declares `DebugTransport`, `redactHeaders`, `DoctorReport` + `DoctorCredential`/`DoctorContract`/`DoctorValidation`/`DoctorConnect`/`DoctorScopeCounts`, and `versionCommand`. All stubs return zero/no-op values; bodies land in 03-05/06/08.
- `debug_test.go` — 8 RED stubs: method+URL log, redaction (AccessKey, Authorization, Cookie/Token/Password/Secret/ApiKey case-insensitive), response status + Content-Length, no-body-content invariant, stdout unaffected, redactHeaders pattern list.
- `version_cmd_test.go` — 5 RED stubs: human one-liner, --json all-fields-present, go_version `^go` prefix (Pitfall 9), stdout purity, no-extra-fields.
- `help_examples_test.go` — 3 RED stubs: every leaf cmd has Examples, Examples rendered in --help, root-help grouped by area.
- `output_integration_test.go` — 13 RED stubs: --output json/yaml/table/tsv across endpoints list, endpoints resolve, contracts show/validate, doctor, api (passthrough vs structural reformat per Q9 Option 3), legacy --json synonym, default fallback to table.
- `stdout_purity_test.go` — 8 RED stubs: json.Valid on stdout for endpoints list / contracts show / contracts validate / doctor / api, notice-goes-to-stderr, no-matches → `[]` not `(none)` (Pitfall 1, fixes endpoints_cmd.go:110/172), --debug doesn't pollute stdout.

### Repo root
- `go.mod` — added `require gopkg.in/yaml.v3 v3.0.1`. After `go mod tidy` (no-op verified), kept by yaml_test.go's import.
- `go.sum` — yaml.v3 + transitive `gopkg.in/check.v1` hashes.

## Decisions Made

- **Approach B (t.Skip + godoc) for all 72 stubs.** Phase 1 plan 01-00 and Phase 2 plan 02-00 set the precedent; Approach A would compile-RED the whole `format` package and `phase3_placeholders.go`, breaking `go build ./...` and freezing every other test in the project.
- **One placeholder file per package, not per stub.** `internal/format/format.go` carries 4 symbols; `internal/burrow/phase3_placeholders.go` carries 7 symbols. This keeps test files focused on what they assert (godoc + skip) without scattering symbol declarations across 12 files.
- **Test-only dep stays alive via explicit import.** A bare `require` line in go.mod is fragile (`go mod tidy` removes unused requires). Adding `var _ yaml.Decoder` to `TestYAML_RoundTrip` (skipped at runtime, evaluated at compile time) keeps the dep pinned. Confirmed by running `go mod tidy` and asserting no diff.
- **Golden fixture for the table format mirrors NO_COLOR output.** ANSI codes are environment-dependent; baking them into a golden file would couple the fixture to the terminal it was authored on. The 03-03 implementer will run table tests with `NO_COLOR=1` set on the test environment for byte-exact comparison.
- **DoctorReport simplified relative to RESEARCH Q10's full proposal.** The RESEARCH proposal shows OS/config/CI/tools sub-objects; the placeholder version uses 5 top-level keys (credential/contract/connectivity/scope_counts/env_vars) matching the simplified expected_doctor.json fixture. The 03-08 implementer can extend if needed without breaking RED stubs (they only assert top-level keys exist).

## Deviations from Plan

None — plan executed exactly as written. Each task's `<action>` block translated directly into the listed commits.

The plan's automated verify command for Task 0-2 grep-counts `PLAN_3-NN` skip messages without `-v`, which Go suppresses by default. The intent (≥20 RED stubs that skip cleanly) is satisfied: with `-v` the count is 35 in `internal/format` and 37 in `internal/burrow`, totaling 72 across the suite. This is a verify-command quirk, not a plan deviation — the underlying behavior matches expectation.

## Issues Encountered

- **`go mod tidy` initially removed yaml.v3** because at the time of `go get -t` no test file imported it yet. Fix: deferred running `go mod tidy` until after `yaml_test.go` was created with an explicit `gopkg.in/yaml.v3` import. Final tidy is a no-op (verified by diffing `go.mod` and `go.sum` before/after).

## User Setup Required

None — Wave 0 is a scaffolding plan; no external services or runtime credentials needed.

## Next Phase Readiness

- **03-01 (formatter-pkg):** RED stubs in `internal/format/format_test.go` + `json_test.go` + `tsv_test.go` are ready. `For()` factory body, `jsonFormatter`, `tsvFormatter` land here.
- **03-02 (yaml-emitter):** `internal/format/yaml_test.go` is ready. Custom YAML emitter (~110 LoC per RESEARCH Pattern 3) lands here.
- **03-03 (table-renderer):** `internal/format/table_test.go` is ready. `tableFormatter`, `effectiveWidth`, `truncateRow` land here.
- **03-04 (color-and-no-color):** `internal/format/color_test.go` is ready. Real `IsTTY`/`ColorEnabled` bodies land here (current stubs return false).
- **03-05 (debug-transport):** `internal/burrow/debug_test.go` is ready. Real `DebugTransport.RoundTrip` body + `redactHeaders` regex land here.
- **03-06 (version-json):** `internal/burrow/version_cmd_test.go` is ready. Real `versionCommand` body + registration in `app.go` land here.
- **03-07 (help-examples):** `internal/burrow/help_examples_test.go` is ready. `cli.Command.Examples` field + `printCommandHelp` render hook + `printRootHelp` grouping land here.
- **03-08 (wire-output):** `internal/burrow/output_integration_test.go` + `stdout_purity_test.go` are ready. Per-command `--output` flag wiring + DoctorReport build + stdout-purity fixes (endpoints_cmd.go:110/172) land here.

All Phase 1/2 tests still pass unaltered. `go build ./...` clean, `go vet ./...` clean.

---
*Phase: 03-output-formatter-ux-polish*
*Completed: 2026-05-04*

## Self-Check: PASSED

All claims verified:
- [x] go.mod contains `gopkg.in/yaml.v3 v3.0.1` (verified: `grep -q "gopkg.in/yaml.v3 v3.0.1" go.mod`)
- [x] 6 internal/format/*_test.go files exist and compile (verified)
- [x] 5 internal/burrow/*_test.go new files exist and compile (verified)
- [x] internal/format/format.go + internal/burrow/phase3_placeholders.go declare planned symbols (verified)
- [x] 5 testdata fixture files exist (verified — json, yaml, table, tsv, doctor)
- [x] 72 RED skip messages with `PLAN_3-NN` marker (verified via `go test ... -v | grep -c`)
- [x] Zero non-_test.go imports of gopkg.in/yaml.v3 (verified — invariant check returns NONE)
- [x] `go test ./... -count=1` exits 0 — all 11 test packages PASS (verified)
- [x] `go build ./...` succeeds (verified)
- [x] `go vet ./...` clean (verified)
- [x] `go mod tidy` is no-op (verified — diff before/after empty)
- [x] All 3 task commits present in git log: 0cf1db9, bd2d7be, 560cf69 (verified below)

```
$ git log --oneline -3
560cf69 test(03-00): scaffold internal/burrow RED stubs (UX-03/04/05/07, TEST-04)
bd2d7be test(03-00): scaffold internal/format RED stubs (UX-01/02/06, TEST-03)
0cf1db9 chore(03-00): add yaml.v3 test-only dep + 5 golden fixtures for format pkg
```
