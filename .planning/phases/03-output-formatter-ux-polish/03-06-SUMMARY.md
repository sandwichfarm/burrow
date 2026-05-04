---
phase: 03-output-formatter-ux-polish
plan: 06
subsystem: cli
tags: [cli, version, json, runtime, ux-04, subcommand]

# Dependency graph
requires:
  - phase: 03-output-formatter-ux-polish
    provides: phase3_placeholders.go versionCommand stub from 03-00
  - phase: 00-foundation
    provides: BuildInfo (Version/Commit/Date) on App, ldflags injection in cmd/burrow/main.go
  - phase: cli-framework
    provides: cli.Command struct (Name/Summary/Usage/Flags/Run), cli.ExitCodeError
provides:
  - "versionCommand(a *App) *cli.Command — registered subcommand `burrow version`"
  - "Default behavior: single human-readable line `burrow <version> (commit <commit>, built <date>)\\n`"
  - "--json flag: emits exact 4-key payload `{version, commit, date, go_version}` followed by `\\n`"
  - "go_version sourced from runtime.Version() (e.g., \"go1.21.5\"); tests pin prefix only"
  - "Legacy global --version flag (cli.Runner.printVersion) untouched — backwards compat preserved"
affects:
  - 03-07 (help examples / EXAMPLES section): will append an Examples slice to this command's cli.Command literal once the cli.Command struct gains an Examples field. The current literal uses only existing fields, so nothing here blocks 03-07.
  - 03-08 (doctor structured output): shares phase3_placeholders.go but operates on disjoint symbols (DoctorReport family). The versionCommand stub line is now removed; the DoctorReport family is preserved untouched for 03-08 to land.
  - REL-08 (release tag-match assertion, future): `burrow version --json | jq -r .version` is now the canonical CI-pipeline read path for the binary's version field.

# Tech tracking
tech-stack:
  added: []  # stdlib only — context, encoding/json, flag, fmt, runtime, internal/cli
  patterns:
    - "Subcommand factory closure (versionCommand(a *App) *cli.Command) — matches existing authCommand/configCommand/etc. shape"
    - "Boolean flag captured by closure (var jsonOut bool) — matches established cli.Command Flags() idiom"
    - "Anonymous struct literal with snake_case json tags for ad-hoc API payloads (no top-level type pollution)"
    - "Exact 4-key shape pinned by len(map) == 4 cardinality test (Pitfall: don't trust struct tags alone)"

key-files:
  created:
    - "internal/burrow/version_cmd.go"
  modified:
    - "internal/burrow/version_cmd_test.go"
    - "internal/burrow/phase3_placeholders.go"
    - "internal/burrow/app.go"

key-decisions:
  - "json.Marshal (not json.MarshalIndent): UX-04 only specifies the shape, not formatting. Compact one-line JSON is the standard CI-friendly form (`jq -r .version` works either way), is smaller for piping, and matches the `\\n`-terminated single-document output pattern documented in CONTEXT (stdout purity)."
  - "Trailing newline appended via append(b, '\\n') BEFORE Write (not via two Writes): single Write call means stdout sees exactly one byte slice, eliminating any chance of partial-flush interleaving with another writer (defensive, even though the App owns Out exclusively)."
  - "Anonymous struct (not a top-level type): the payload is private to this command; exporting a VersionPayload type would invite unrelated callers to import it and create a downstream-breakage hazard if the shape ever evolves. Local anonymous struct keeps the contract narrow and the package surface clean."
  - "Reject extra positional args with ExitUsage (return cli.ExitCodeError if len(args) != 0): a typo like `burrow version v1.0.0` should fail loudly, not silently print the build version. Exit code 2 matches established usage-error convention."
  - "Examples field intentionally OMITTED from the cli.Command literal: cli.Command does not have an Examples field today (verified in internal/cli/cli.go). Plan 03-07 introduces the Examples field and will append it back. Adding it now would not compile."
  - "Placeholder removed via line deletion (not converted to a no-op): the versionCommand stub in phase3_placeholders.go was a `func versionCommand(a *App) *cli.Command { _ = a; return nil }` one-liner; deleting the line entirely (and its godoc) is cleaner than leaving a dead stub. The file's existing DoctorReport family stays put for 03-07/08, and the unused `cli` import is also removed since DoctorReport doesn't reference it."

patterns-established:
  - "version --json wire shape (UX-04 contract, locked): `{\"version\":\"...\",\"commit\":\"...\",\"date\":\"...\",\"go_version\":\"...\"}\\n` — exactly four keys, no extras, ever. Future REL-08 assertions and any documentation referring to `burrow version --json` MUST honor this shape."
  - "Subcommand argument-rejection pattern: `if len(args) != 0 { return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf(...)} }` for commands that take no positional args. Reusable for future no-arg subcommands (e.g., a hypothetical `burrow whoami`)."
  - "Test-time exact-cardinality check for JSON shape: `if len(got) != 4` after json.Unmarshal into map[string]any catches accidental extra keys that struct-based decoding would silently tolerate. Reusable for any wire-shape contract test."

requirements-completed: [UX-04]

# Metrics
duration: 2min
completed: 2026-05-04
---

# Phase 3 Plan 6: `burrow version` Subcommand + `--json` Summary

**CI-pipeline-friendly version subcommand with exact-shape JSON output: `burrow version` prints a human one-liner; `burrow version --json` emits `{version, commit, date, go_version}` with stdout purity guaranteed.**

## Performance

- **Duration:** ~2 min
- **Started:** 2026-05-04T19:59:36Z
- **Completed:** 2026-05-04T20:01:39Z
- **Tasks:** 1 (TDD: test RED -> feat GREEN; no refactor needed)
- **Files modified:** 4 (1 created, 3 modified)

## Accomplishments

- Implemented `versionCommand(a *App) *cli.Command` in a new file `internal/burrow/version_cmd.go`. The command exposes a single `--json` boolean flag; default behavior emits the existing one-liner `burrow <version> (commit <commit>, built <date>)\n`. With `--json`, it marshals an anonymous struct with snake_case tags through `encoding/json` and writes `{"version":"...","commit":"...","date":"...","go_version":"..."}\n` to `a.Out`. The `go_version` field is sourced from `runtime.Version()` per CONTEXT lock.
- Registered `versionCommand(a)` at the END of the `r.Commands` slice in `internal/burrow/app.go` so `burrow version` resolves through the runner's findCommand path. Verified via smoke test that `burrow --help` now lists `version` in the alphabetical command table.
- Removed the `versionCommand` placeholder stub from `internal/burrow/phase3_placeholders.go` (the line `func versionCommand(a *App) *cli.Command { _ = a; return nil }` plus its godoc and the now-unused `cli` import). The DoctorReport struct family stays untouched in that file for plans 03-07 and 03-08 to consume.
- Turned the 5 RED `TestVersion_*` tests into real assertions (replacing `t.Skip()` stubs):
  - `TestVersion_Human` — pins exact human output `"burrow 1.2.3 (commit abc1234, built 2026-05-04)\n"`.
  - `TestVersion_JSON_AllFieldsPresent` — `json.Unmarshal` stdout into `map[string]any`; assert all 4 keys present and value-correct.
  - `TestVersion_JSON_GoVersionStartsWithGo` — `strings.HasPrefix(gv, "go")` only (Pitfall 9: never pin the exact Go version string).
  - `TestVersion_JSON_StdoutPure` — `json.Valid(out.Bytes())` and trailing-`\n` assertion (UX-03/TEST-04 stdout-purity for version).
  - `TestVersion_JSON_NoExtraFields` — `len(got) == 4` cardinality check; reports any extras by name.
- Verified the legacy global `--version` flag (handled by `cli.Runner.parseGlobal` -> `printVersion`) continues to print `burrow <version>` unchanged. Two independent code paths now produce version info — both are intentional and locked by tests.

## Verification Results

- **`go build ./...`:** clean (no warnings, no errors)
- **`go test ./internal/burrow/... -run '^TestVersion_' -count=1 -v`:** 5/5 PASS
  - TestVersion_Human PASS
  - TestVersion_JSON_AllFieldsPresent PASS
  - TestVersion_JSON_GoVersionStartsWithGo PASS
  - TestVersion_JSON_StdoutPure PASS
  - TestVersion_JSON_NoExtraFields PASS
- **`go test ./... -count=1`:** ALL packages PASS (bunny, burrow, cli, config, contracts, credentials, format, httputil, openapi, readme, scrape) — no regressions
- **`gofmt -l internal/burrow/version_cmd.go internal/burrow/version_cmd_test.go internal/burrow/phase3_placeholders.go internal/burrow/app.go`:** empty (all four files clean after gofmt -w on phase3_placeholders.go for trailing-newline normalization)
- **Smoke test of compiled binary:**
  - `burrow version` -> `burrow dev (commit none, built unknown)`
  - `burrow version --json` -> `{"version":"dev","commit":"none","date":"unknown","go_version":"go1.26.2-X:nodwarf5"}` (single line + `\n`)
  - `burrow --version` -> `burrow dev` (legacy global flag, backwards compat)
  - `burrow --help` -> command table includes `version      Print burrow version information`

## Deviations from Plan

None — plan executed exactly as written. The plan specifically warned against adding an `Examples:` field (since `cli.Command` doesn't have one yet; 03-07 introduces it), and that warning was honored. No Rule 1/2/3 auto-fixes were necessary; no Rule 4 architectural decisions surfaced.

## Authentication Gates

None.

## Known Stubs

None. The DoctorReport family of stubs in `phase3_placeholders.go` is intentional and out-of-scope (03-07/08 will replace them); they were explicitly preserved per the plan's `<sequential_execution>` directive.

## Self-Check: PASSED

- FOUND: internal/burrow/version_cmd.go
- FOUND: internal/burrow/version_cmd_test.go (modified)
- FOUND: internal/burrow/phase3_placeholders.go (modified — versionCommand stub removed; DoctorReport family preserved)
- FOUND: internal/burrow/app.go (modified — versionCommand(a) registered)
- FOUND commit e35900e: test(03-06): turn 5 RED TestVersion_* stubs into failing assertions
- FOUND commit 058c7b8: feat(03-06): implement burrow version subcommand with --json flag (UX-04)
