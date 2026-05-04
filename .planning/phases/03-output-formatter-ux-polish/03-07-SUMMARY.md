---
phase: 03-output-formatter-ux-polish
plan: 07
subsystem: cli
tags: [cli, help, examples, ux-07, root-help, grouping]

# Dependency graph
requires:
  - phase: cli-framework
    provides: cli.Command struct (Name/Aliases/Summary/Usage/Flags/Run/Subcommands), cli.Runner.printRootHelp/printCommandHelp
  - phase: 03-output-formatter-ux-polish
    provides: 03-00 RED tests (TestHelp_AllLeafCommandsHaveExamples, TestHelp_ExamplesRenderedInHelpOutput, TestRootHelp_GroupedByArea); 03-06 versionCommand factory (so version is in tree to receive Examples)
provides:
  - "cli.Command.Examples []string field — UX-07 self-documenting per-command help"
  - "cli.Runner.printCommandHelp emits 'Examples:' section after Flags when len(cmd.Examples) > 0"
  - "cli.Runner.printRootHelp groups subcommands by static rootHelpGroups slice (Authentication, API Calls, Contracts, Diagnostics, Configuration); fallback 'Other' section for unassigned commands"
  - "Examples populated on every leaf command in burrow command tree (21 leaves total: 3 auth, 1 api, 3 endpoints, 5 contracts, 1 doctor, 3 config, 4 scrape, 1 version)"
affects:
  - 03-08 (global --debug/--no-color/--output flags + structured doctor output): will continue to use Examples on any new leaf commands it adds. The root-help grouping has reserved spots for `completion` (Phase 4) via the Other-section fallback so future additions never silently drop off the help screen.
  - Phase 4 (shell completions): a future `completion` command not in any group will appear under 'Other:' automatically; no further changes to printRootHelp needed when it lands.
  - All future docs/README references to `burrow <cmd> --help` output now MUST honor the 'Examples:' section presence — removing any leaf's Examples is a regression caught by TestHelp_AllLeafCommandsHaveExamples.

# Tech tracking
tech-stack:
  added: []  # stdlib only — no new runtime deps. fmt/sort already used by cli package.
  patterns:
    - "Static lookup-table grouping: rootHelpGroups []rootHelpGroup with name/string-slice pairs; placed-set + leftover bucket pattern guarantees nothing falls off the help screen even if a future command is added without group registration"
    - "Single-method extension on existing struct (Examples []string) with zero-value-safe rendering (`if len(cmd.Examples) > 0`) — backwards compatible: existing Command literals without Examples still compile and render unchanged"
    - "Indented-bullet help section: 'Examples:' header followed by `  %s\\n` per entry — visually parallels the existing 'Subcommands:' and 'Flags:' sections in printCommandHelp"
    - "Per-leaf Examples literal directly in command-factory function (vs. centralized lookup map): keeps each command's documentation co-located with its definition; trivially navigable via grep '^[[:space:]]*Examples:'"

key-files:
  modified:
    - "internal/cli/cli.go"
    - "internal/burrow/commands.go"
    - "internal/burrow/api_cmd.go"
    - "internal/burrow/endpoints_cmd.go"
    - "internal/burrow/contracts_cmd.go"
    - "internal/burrow/doctor_cmd.go"
    - "internal/burrow/config_cmd.go"
    - "internal/burrow/scrape_cmd.go"
    - "internal/burrow/version_cmd.go"
    - "internal/burrow/help_examples_test.go"

key-decisions:
  - "Examples []string (not Examples Example struct or map[string]string): the simplest possible shape — each entry is a complete invocation string the user can copy-paste. Avoids inventing a description-per-example field that nobody will fill in consistently. Aligns with how curl/git/docker --help present examples."
  - "Static rootHelpGroups slice (not a function or runtime registration): keeps the area mapping declarative and grep-friendly. Adding a new command to a group is a one-line slice edit; adding a new group is a one-element slice append. Runtime registration would require every command-factory to know about groups — coupling we explicitly want to avoid."
  - "Placed-set + leftover 'Other:' fallback (not panic-on-unassigned): if a future command is added to App.Run without a corresponding rootHelpGroups entry, it still renders under 'Other:' rather than silently disappearing. Defense-in-depth: the test suite would also catch it via TestRootHelp_GroupedByArea, but the runtime fallback is a strict superset of safety."
  - "rootHelpGroups defined at package level (not inside printRootHelp): allows future tests to assert the grouping table directly (e.g., 'auth must be in Authentication') without re-parsing rendered text. Currently no test imports it, but the cost of exposing as a package-level var is zero."
  - "Per-command Examples placed AFTER Usage and BEFORE Flags in struct literals: matches the visual order users will read in --help output (header -> usage line -> flags -> examples). Placing it directly after Usage also keeps the literal scannable when grepping for 'Examples:'."
  - "Examples populated even on no-flag commands (logout, status, path): consistency wins. A user running `burrow auth status --help` should still see at least one example, even if the example is just the bare command. TestHelp_AllLeafCommandsHaveExamples enforces this — no leaf is exempt."
  - "Multi-line `Examples: []string{...}` blocks formatted with one example per line (vs. all on one line): preserves git-blame granularity (each example is its own line, easily diffed/owned) and keeps line lengths reasonable in source. gofmt does NOT reformat these because the slice contents are already string literals on individual lines."
  - "Did NOT touch phase3_placeholders.go: the DoctorReport family is reserved for 03-08. Even though this plan is in Wave 2 and 03-08 has not started, leaving the placeholders in place is the explicit instruction in 03-06's SUMMARY (`requires: phase: 03-output-formatter-ux-polish provides: phase3_placeholders.go ...`)."

patterns-established:
  - "Examples convention for new burrow commands: every new leaf cli.Command literal MUST include an `Examples: []string{...}` field with at least one concrete invocation. TestHelp_AllLeafCommandsHaveExamples will fail the build if this is forgotten."
  - "rootHelpGroups extension: when adding a brand-new top-level command (e.g., `completion` in Phase 4, or a hypothetical `whoami`), update `rootHelpGroups` in internal/cli/cli.go to assign it to a section. If no section fits, the command falls through to 'Other:' automatically — the test only requires that the existing group headings remain present and ordered."
  - "Examples-as-documentation, not Examples-as-fixtures: the example strings are exemplars for users; tests do NOT execute them. Examples can therefore reference network endpoints, jq, etc. that wouldn't run in a hermetic test."

requirements-completed: [UX-07]

# Metrics
duration: 4min
completed: 2026-05-04
---

# Phase 3 Plan 7: cli.Command Examples + Grouped Root Help Summary

**Adds an `Examples []string` field to `cli.Command` rendered as an `Examples:` section in `--help`, regroups `burrow --help` subcommands under five area headings, and populates concrete examples on all 21 leaf commands.**

## Performance

- **Duration:** ~4 min
- **Started:** 2026-05-04T20:04:43Z
- **Completed:** 2026-05-04T20:09:00Z (approx)
- **Tasks:** 2 (Task 7-1: cli infrastructure + grouping; Task 7-2: per-command Examples population)
- **Files modified:** 10 (1 cli, 8 burrow command-factory files, 1 test file)

## Accomplishments

### Task 7-1: cli infrastructure (commit `992b81c`)

- Extended `cli.Command` with an exported `Examples []string` field (placed after `Usage`, before `Flags`). Existing Command literals without Examples continue to compile and render unchanged.
- Extended `cli.Runner.printCommandHelp` to emit, after the Flags block (and only when `len(cmd.Examples) > 0`):
  ```
  Examples:
    burrow endpoints list
    burrow endpoints list --method GET --prefix /pullzone
    ...
  ```
- Replaced the single flat-alphabetical command loop in `printRootHelp` with a grouped renderer driven by a new package-level `rootHelpGroups` slice:
  ```
  Authentication:
    auth         Authenticate and manage credentials

  API Calls:
    api          Call Bunny.net HTTP APIs (generic)
    endpoints    Discover endpoints from the local contract

  Contracts:
    contracts    Manage local API contracts (for 100% API coverage)
    scrape       Queue and run Bunny.net API doc scraping jobs (LLM-assisted optional)

  Diagnostics:
    doctor       Check burrow setup and environment
    version      Print burrow version information

  Configuration:
    config       Configure defaults (base URL, paths)
  ```
- Added a strict-superset 'Other:' fallback section: any registered command not in `rootHelpGroups` still renders. (Currently unused; reserved for Phase 4 `completion` and future additions.)
- Preserved all existing `printRootHelp` behavior: header, "Run \"burrow <command> --help\" for details.", and `ExtraHelp` callback (build info banner) all unchanged.

### Task 7-2: per-command Examples (commit `7c1ae52`)

Populated `Examples` on every leaf `cli.Command` literal across the burrow package. Total: 21 leaves, 21 Examples blocks.

- **commands.go (3):** `auth login`, `auth logout`, `auth status`
- **api_cmd.go (1):** `api`
- **endpoints_cmd.go (3):** `endpoints list`, `endpoints resolve`, `endpoints call`
- **contracts_cmd.go (5):** `contracts show`, `contracts validate`, `contracts init`, `contracts import-openapi`, `contracts sync`
- **doctor_cmd.go (1):** `doctor`
- **config_cmd.go (3):** `config show`, `config path`, `config set`
- **scrape_cmd.go (4):** `scrape enqueue`, `scrape sitemap`, `scrape list`, `scrape run`
- **version_cmd.go (1):** `version`

All examples are concrete invocations (no `<args>` placeholders): things like `burrow endpoints list --method GET --prefix /pullzone`, `burrow version --json | jq -r .version`, `BURROW_LLM_ANALYZER=/usr/local/bin/burrow-analyzer burrow scrape run`.

### TDD trio (commit `73feb5c`)

Replaced the three `t.Skip()` stub tests with real assertions:

- `TestHelp_AllLeafCommandsHaveExamples` — walks the App's command tree via `commandTreeForApp(a)` (mirrors app.go's command list), recurses into Subcommands, and fails if any `Run != nil` leaf has zero Examples. Reports missing leaf names in the failure message.
- `TestHelp_ExamplesRenderedInHelpOutput` — runs `burrow endpoints list --help`, asserts stdout contains `Examples:` and at least one indented `  burrow ` line follows.
- `TestRootHelp_GroupedByArea` — runs `burrow --help`, asserts the five headings appear in order (Authentication, API Calls, Contracts, Diagnostics, Configuration), and that `auth` appears under Authentication: and `api`/`endpoints` appear under API Calls:.

## Verification Results

- **`go build ./...`:** clean (no warnings, no errors)
- **`go test ./internal/cli/... -count=1`:** PASS (existing 5 cli tests still green; root-help text shape changed but no cli test asserts the old flat format)
- **`go test ./internal/burrow/... -run '^TestHelp_|^TestRootHelp_' -count=1 -v`:** 3/3 PASS
  - TestHelp_AllLeafCommandsHaveExamples PASS
  - TestRootHelp_GroupedByArea PASS
  - TestHelp_ExamplesRenderedInHelpOutput PASS
- **`go test ./... -count=1`:** ALL packages PASS (bunny, burrow, cli, config, contracts, credentials, format, httputil, openapi, readme, scrape) — no regressions
- **`gofmt -l internal/cli/cli.go internal/burrow/commands.go internal/burrow/api_cmd.go internal/burrow/endpoints_cmd.go internal/burrow/contracts_cmd.go internal/burrow/doctor_cmd.go internal/burrow/config_cmd.go internal/burrow/scrape_cmd.go internal/burrow/version_cmd.go internal/burrow/help_examples_test.go`:** empty (all 10 files clean)
- **Examples count assertion:** `grep -rE '^[[:space:]]*Examples: \[\]string\{' internal/burrow/*_cmd.go internal/burrow/commands.go | wc -l` → 21 (≥12 threshold satisfied)
- **Smoke test of compiled binary:**
  - `burrow --help` → renders 5 grouped sections in correct order; build banner intact at the bottom.
  - `burrow endpoints list --help` → renders Flags then `Examples:` block with three indented `burrow endpoints list ...` lines.
  - `burrow version --help` → renders `Examples:` with `burrow version` and `burrow version --json | jq -r .version`.

## Deviations from Plan

None — plan executed exactly as written across both tasks. No Rule 1/2/3 auto-fixes were triggered; no Rule 4 architectural decisions surfaced.

Pre-existing gofmt findings in `internal/burrow/contracts_import_openapi_test.go` and `internal/burrow/http_mock_test.go` were observed but are out of scope (scope-boundary rule: those files were not modified by this plan, and the issues predate it). Logged here for visibility; not deferred to a tracking file because they would normally surface in any future plan touching those files.

## Authentication Gates

None.

## Known Stubs

None introduced by this plan. The DoctorReport family in `internal/burrow/phase3_placeholders.go` remains intentionally untouched for plan 03-08 to consume.

## Self-Check: PASSED

- FOUND: internal/cli/cli.go (modified — Examples field, rootHelpGroups, printCommandHelp Examples block, printRootHelp grouped renderer)
- FOUND: internal/burrow/commands.go (modified — auth login/logout/status Examples)
- FOUND: internal/burrow/api_cmd.go (modified — api Examples)
- FOUND: internal/burrow/endpoints_cmd.go (modified — list/resolve/call Examples)
- FOUND: internal/burrow/contracts_cmd.go (modified — show/validate/init/import-openapi/sync Examples)
- FOUND: internal/burrow/doctor_cmd.go (modified — doctor Examples)
- FOUND: internal/burrow/config_cmd.go (modified — show/path/set Examples)
- FOUND: internal/burrow/scrape_cmd.go (modified — enqueue/sitemap/list/run Examples)
- FOUND: internal/burrow/version_cmd.go (modified — version Examples)
- FOUND: internal/burrow/help_examples_test.go (modified — three tests turned GREEN)
- FOUND commit 73feb5c: test(03-07): add failing tests for cli.Command Examples + grouped root help
- FOUND commit 992b81c: feat(03-07): add Examples field to cli.Command + grouped root help
- FOUND commit 7c1ae52: feat(03-07): populate Examples on every leaf burrow command
