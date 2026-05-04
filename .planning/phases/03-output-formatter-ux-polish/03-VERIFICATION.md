---
phase: 03-output-formatter-ux-polish
verified: 2026-05-04T22:35:00Z
status: passed
score: 6/6 must-haves verified
---

# Phase 3: Output Formatter + UX Polish Verification Report

**Phase Goal:** Every read command produces structured output that scripts and pipelines can depend on, and the CLI has a polished first-run experience.

**Verified:** 2026-05-04T22:35:00Z
**Status:** passed
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths (mapped from ROADMAP success criteria)

| #   | Truth                                                                                                              | Status     | Evidence                                                                                                                                                          |
| --- | ------------------------------------------------------------------------------------------------------------------ | ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | `burrow endpoints list --output json` pipes through `jq` cleanly; stdout has exactly one valid JSON document       | VERIFIED   | Live binary run: `jq empty` succeeded; `jq 'length'` → 202. Bundled fallback notice routed to stderr only.                                                        |
| 2   | `--output yaml` valid YAML; `--output table` aligned columns; `--output tsv` tab-separated rows                    | VERIFIED   | Live runs confirm: YAML emits block-style with sorted keys; table aligned with 2-space gap header `METHOD  PATH  SCOPE  BASE_URL`; TSV uses `\t` separators (`xxd` confirms `^I`). |
| 3   | `burrow version --json` emits object with `version`, `commit`, `date`, `go_version`                                | VERIFIED   | Live run: `jq 'keys'` → `["commit","date","go_version","version"]`; field count = 4; `go_version` starts with `"go"`.                                              |
| 4   | `burrow api GET /pullzone --debug` prints request/response metadata to stderr with `AccessKey: [REDACTED]`; stdout unaffected | VERIFIED   | Live run: stderr contains `DEBUG > GET ...`, `Accesskey: [REDACTED]` (canonicalized form), `DEBUG < 401 Unauthorized`, `DEBUG < body: N bytes`. Test API key never appeared on stdout or stderr. |
| 5   | `NO_COLOR=1` suppresses ANSI; `--output json|yaml|tsv` always color-free                                           | VERIFIED   | Live runs with `NO_COLOR=1`: 0 `\x1b` bytes in table output. JSON/YAML/TSV always 0 ANSI bytes. `--no-color` flag also confirmed (0 ANSI bytes).                       |
| 6   | Every command's `--help` includes ≥1 example invocation                                                            | VERIFIED   | `TestHelp_AllLeafCommandsHaveExamples` GREEN; live runs of `endpoints list --help`, `version --help`, `doctor --help` all show `Examples:` section with indented `burrow ...` lines. 18 `Examples:` declarations across `*_cmd.go` files. |

**Score:** 6/6 truths verified

### Required Artifacts (Three-Level Verification)

| Artifact                                  | Expected                                              | Level 1 (Exists) | Level 2 (Substantive)                                                            | Level 3 (Wired)                                                                       | Final     |
| ----------------------------------------- | ----------------------------------------------------- | ---------------- | -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | --------- |
| `internal/format/format.go`               | `Formatter` interface, `For` factory, `NewTable` ctor | Yes              | `type Formatter interface { Format(io.Writer, any) error }`, `For(name)` switch dispatches 4 named formatters + sentinel `ErrUnknownFormat`, `NewTable(color, width)` exposed | Imported by `internal/burrow/{endpoints,contracts,doctor,api}_cmd.go`; `format.For` and `format.NewTable` invoked from `formatRead` | VERIFIED  |
| `internal/format/json.go`                 | `jsonFormatter` with `encoding/json.MarshalIndent`    | Yes              | `MarshalIndent(data, "", "  ")` + `\n` terminator, error wrapping with `json: marshal:` prefix | Selected via `For("json")` in factory                                                  | VERIFIED  |
| `internal/format/yaml.go`                 | YAML emitter using JSON round-trip + custom emitter   | Yes              | 198 LoC: `emitYAML`/`emitMap`/`emitSeqItem`/`needsQuoting` with sorted keys, scalar quoting, integer-int detection — stdlib only | Selected via `For("yaml")` in factory                                                  | VERIFIED  |
| `internal/format/tsv.go`                  | `tsvFormatter` with RFC-4180 quoting                  | Yes              | `tsvQuote` triggers on `\t \n \r "`, doubles `"` to `""`, joins by `\t`         | Selected via `For("tsv")` in factory                                                  | VERIFIED  |
| `internal/format/table.go`                | `tableFormatter` with aligned columns                 | Yes              | 156 LoC: `effectiveWidth`, truncate-to-80%, per-column width, ANSI bold for header (when Color=true), 2-space gap | Selected via `For("table")` and `NewTable(color, width)`                              | VERIFIED  |
| `internal/format/color.go`                | `IsTTY` and `ColorEnabled` helpers                    | Yes              | `IsTTY` uses `os.File.Stat().Mode() & os.ModeCharDevice`; `ColorEnabled` checks `--no-color`, `NO_COLOR` env, `IsTTY` | `format.IsTTY(a.Out)` called in `formatRead`                                          | VERIFIED  |
| `internal/format/grid.go`                 | `toGrid` adapter for table/tsv inputs                 | Yes              | Handles `nil`, `[]Tabler`, `map[string]any`, `[]map[string]any`, reflection slice path, JSON round-trip fallback | Called from both `tsv.go` and `table.go`                                              | VERIFIED  |
| `internal/format/tabler.go`               | `Tabler` interface (`Headers()`, `Row()`)             | Yes              | 2-method interface                                                               | Implemented by `endpointTableRow` in `endpoints_cmd.go`                               | VERIFIED  |
| `internal/format/width.go`                | `effectiveWidth` from `$COLUMNS`, fallback 120        | Yes              | Reads `$COLUMNS`, validates `>= minUsableWidth(20)`, fallback 120                | Called from `tableFormatter.Format`                                                   | VERIFIED  |
| `internal/burrow/debug.go`                | `DebugTransport` + `redactHeaders`                    | Yes              | `redactRE` matches `authorization|cookie|api[-_]?key|secret|token|password` (case-insensitive); explicit `AccessKey` equality; sorted header keys; logs to `W` only | Wrapped onto `App.HTTP.Transport` in `App.Run` when `--debug` set (outermost layer)   | VERIFIED  |
| `internal/burrow/version_cmd.go`          | `version` subcommand with `--json`                    | Yes              | Anonymous struct with 4 fields (`version`, `commit`, `date`, `go_version`); uses `runtime.Version()`; trailing `\n` | Registered in `app.go` command tree                                                   | VERIFIED  |
| `internal/burrow/app.go`                  | Global `--debug`/`--no-color` extraction + transport re-wrap | Yes        | `extractGlobalFlags` filters tokens at any position with `--` passthrough; transport wrapped before `initDeps` so `deps.HTTP` captures wrapped client | Called from `App.Run` first thing                                                     | VERIFIED  |
| `internal/cli/cli.go`                     | `Examples []string` field; render hook in `printCommandHelp` | Yes        | `Examples []string // UX-07` field on `Command` struct (line 37); `printCommandHelp` emits `Examples:` heading + indented entries (lines 386-392); root help grouped via `rootHelpGroups` | Used by every `*_cmd.go`; `--help` flow renders examples                              | VERIFIED  |
| `internal/burrow/endpoints_cmd.go`        | `--output` on list/resolve; `endpointTableRow` Tabler | Yes              | `--output` flag wired on both subcommands; `formatRead` + `resolveOutputName`; legacy `--json` retained as alias; empty `eps` forced to `[]contracts.Endpoint{}` for `[]` JSON | Used in `App.Run` command tree                                                       | VERIFIED  |
| `internal/burrow/contracts_cmd.go`        | `--output` on show/validate                            | Yes              | `--output` flag and `contractsValidateReport` struct (verified via grep — 2 `output` instances) | Used in `App.Run` command tree                                                       | VERIFIED  |
| `internal/burrow/doctor_cmd.go`           | `--output` flag + `DoctorReport`                       | Yes              | Full `DoctorReport` + 5 sub-structs with snake_case JSON tags; `collectDoctorEnvVars` helper; build-once-render-twice pattern | Used in `App.Run` command tree                                                       | VERIFIED  |
| `internal/burrow/api_cmd.go`              | `--output json|yaml` (passthrough default)            | Yes              | `--output` flag with switch validating `json|yaml` (json.Valid response check), polite error for `table|tsv`, default keeps pre-Phase-3 binary passthrough | Used in `App.Run` command tree                                                       | VERIFIED  |
| `internal/burrow/commands.go`             | (no longer holds Phase 3 specifics)                   | Yes              | Existing pre-Phase-3 file unchanged                                              | (n/a)                                                                                 | VERIFIED  |
| `internal/burrow/help_examples_test.go`   | Per-command Examples + grouped root help tests        | Yes              | 3 tests: `TestHelp_AllLeafCommandsHaveExamples` (≥12 leaves required), `TestHelp_ExamplesRenderedInHelpOutput`, `TestRootHelp_GroupedByArea` | Test runs GREEN                                                                       | VERIFIED  |

### Key Link Verification

| From                          | To                                  | Via                                                                | Status | Details                                                                                                                                                |
| ----------------------------- | ----------------------------------- | ------------------------------------------------------------------ | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `endpoints_cmd.go`            | `format.For` / `format.NewTable`    | `formatRead(a, name, data)`                                        | WIRED  | `formatRead` selects `format.NewTable(color, 0)` for table (with `!a.NoColor && format.IsTTY(a.Out)`) or `format.For(name)` otherwise.                 |
| `app.Run`                     | `DebugTransport`                    | `&DebugTransport{Base: existing, W: a.Err}` outermost wrap         | WIRED  | Wrap happens after `extractGlobalFlags`, before `initDeps`. `deps.HTTP = a.HTTP` so subsequent `deps.HTTP.Do` flows through DebugTransport.            |
| `app.Run`                     | `extractGlobalFlags`                | `filtered, debug, noColor := extractGlobalFlags(args)`             | WIRED  | First call in `App.Run`. `filtered` is what `cli.Runner.Run` actually receives; `--debug`/`--no-color` removed at any position with `--` passthrough. |
| `cli.printCommandHelp`        | `cmd.Examples`                      | `for _, ex := range cmd.Examples`                                  | WIRED  | Lines 386-392 of `cli.go` emit `Examples:` heading and each example.                                                                                   |
| `cli.printRootHelp`           | `rootHelpGroups`                    | iterate areas → place commands → fallback "Other"                  | WIRED  | Groups: Authentication, API Calls, Contracts, Diagnostics, Configuration. Live `--help` confirms order and placement.                                  |
| `version_cmd.Run`             | `runtime.Version()`                 | direct call                                                        | WIRED  | Live `version --json` returns `go_version: "go1.26.2..."`.                                                                                              |
| `DebugTransport.RoundTrip`    | `redactHeaders`/`shouldRedact`      | `if shouldRedact(k) { fmt.Fprintf(d.W, "DEBUG >   %s: [REDACTED]\n", k) }` | WIRED  | Live `--debug api` confirms `Accesskey: [REDACTED]` on stderr; original key never appears anywhere in output.                                          |
| `formatRead`                  | `format.IsTTY(a.Out)` + `a.NoColor` | `color := !a.NoColor && format.IsTTY(a.Out)`                       | WIRED  | When Out is a `bytes.Buffer` (not a TTY), color is false. `--no-color` flag forces false even on TTYs. Verified live: `--no-color` produces 0 ANSI bytes. |
| `endpoints_cmd.list.Run`      | empty-result `[]` invariant         | `if eps == nil { eps = []contracts.Endpoint{} }`                   | WIRED  | Live run with `--method NONEXISTENT --output json` emits `[]` not `(none)`.                                                                            |
| `api_cmd.Run`                 | `--output table|tsv` polite error   | switch case returns `cli.ExitCodeError{Code: ExitUsage, ...}`      | WIRED  | Live: `api ... --output table` exits 2 with message `api: --output table not supported (use json or yaml; structural unknown)`.                       |

### Data-Flow Trace (Level 4)

| Artifact                              | Data Variable          | Source                                                          | Produces Real Data | Status   |
| ------------------------------------- | ---------------------- | --------------------------------------------------------------- | ------------------ | -------- |
| `endpoints list` JSON output          | `eps` (`[]contracts.Endpoint`) | `contracts.Resolve` → `c.Endpoints` (filtered) → forced non-nil | Yes (live: 202 endpoints from bundled contract) | FLOWING  |
| `endpoints list` table output         | `endpointTablerSlice(eps)` | Adapter projects 4 columns (METHOD/PATH/SCOPE/BASE_URL)         | Yes (live: 202 rows + header) | FLOWING  |
| `version --json` output               | `payload` struct       | `a.Build.{Version,Commit,Date}` + `runtime.Version()`           | Yes (live: 4-field JSON object with real go version) | FLOWING  |
| `doctor --output json` output         | `report DoctorReport`  | `collectDoctorEnvVars(a.Env)` + contract resolution + probe results + credential store | Yes (build-once pattern populates from real subsystems) | FLOWING  |
| `--debug` request log                 | `req.Header`           | Captured in `DebugTransport.RoundTrip` from real `*http.Request` | Yes (live debug log shows actual request URL, headers, response status, body byte count) | FLOWING  |
| `api --output yaml` reformat          | `parsed any`           | `json.Unmarshal(respBody, &parsed)` from real HTTP response     | Yes (validated by `json.Valid` gate; passthrough preserved when no flag) | FLOWING  |

### Behavioral Spot-Checks

| Behavior                                                       | Command                                                                                  | Result                                  | Status |
| -------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | --------------------------------------- | ------ |
| Build binary clean                                             | `go build -o /tmp/burrow-verify ./cmd/burrow`                                            | 10.7MB binary produced                  | PASS   |
| `endpoints list --output json` → `jq empty`                    | `... | jq empty`                                                                         | exit 0; `jq 'length'` → 202             | PASS   |
| `--output yaml` produces valid YAML                            | `... --output yaml`                                                                       | block-style output with sorted keys     | PASS   |
| `--output table` produces aligned header `METHOD PATH SCOPE BASE_URL` | `... --output table`                                                                | header line confirmed; 2-space gaps     | PASS   |
| `--output tsv` produces tab-separated rows                     | `... --output tsv | xxd`                                                                 | `^I` (tab) bytes between cells          | PASS   |
| `version --json` has 4 expected fields                         | `version --json | jq 'keys | length'`                                                    | 4                                       | PASS   |
| `version --json` `go_version` starts with `go`                 | `version --json | jq -r .go_version`                                                     | `go1.26.2...`                           | PASS   |
| `--debug api` redacts `AccessKey`                              | `--debug api GET /pullzone`                                                              | stderr: `Accesskey: [REDACTED]`; key absent everywhere | PASS   |
| `--debug` does NOT pollute stdout                              | `--debug api GET /pullzone > /tmp/stdout.log`                                             | stdout: only response body; no DEBUG    | PASS   |
| `NO_COLOR=1` suppresses ANSI in table                          | `NO_COLOR=1 ... --output table | grep -c $'\x1b'`                                        | 0                                       | PASS   |
| `--no-color` flag suppresses ANSI                              | `--no-color ... --output table | grep -c $'\x1b'`                                        | 0                                       | PASS   |
| JSON output never colored                                       | `... --output json | grep -c $'\x1b'`                                                    | 0                                       | PASS   |
| YAML output never colored                                       | `... --output yaml | grep -c $'\x1b'`                                                    | 0                                       | PASS   |
| TSV output never colored                                        | `... --output tsv | grep -c $'\x1b'`                                                     | 0                                       | PASS   |
| `--help` examples render on multiple commands                  | `endpoints list --help`, `version --help`, `doctor --help`                                | All show `Examples:` section + indented `burrow ...` lines | PASS   |
| Root `--help` grouped by area                                   | `--help`                                                                                 | Authentication / API Calls / Contracts / Diagnostics / Configuration headings in correct order | PASS   |
| Empty match emits `[]` not `(none)`                            | `endpoints list --method NONEXISTENT --output json`                                       | `[]`                                    | PASS   |
| `api --output table` politely errors                            | `api GET /pullzone --output table`                                                       | exit 2; `api: --output table not supported (use json or yaml; structural unknown)` | PASS   |
| Legacy `--json` flag still works                                | `endpoints list --json | jq 'length'`                                                    | 202                                     | PASS   |
| `--debug` recognized after subcommand                           | `api --debug GET /pullzone`                                                              | 4 `DEBUG >` lines on stderr             | PASS   |
| Bundled fallback notice goes to stderr                          | `endpoints list --output json > /tmp/stdout.json 2>/tmp/stderr.log`                      | stdout valid JSON; stderr has Note line | PASS   |
| Full test suite passes with race detector                       | `go test -count=1 -race ./...`                                                            | All 12 packages OK                      | PASS   |
| Stdout-purity tests pass                                        | `go test -run '^TestStdoutPurity_' ./internal/burrow/...`                                | ok                                       | PASS   |
| Output integration tests pass                                   | `go test -run '^TestEndpoints.*_Output|^TestContractsShow_Output|...' ./internal/burrow/...` | ok                                   | PASS   |
| stdlib invariant: no `yaml.v3` in non-test source               | `! grep -rn yaml.v3 $(find . -name '*.go' ! -name '*_test.go' ! -path './.gocache/*')`    | exit 0 (no matches)                     | PASS   |
| Phase 3 placeholder file removed                                | `! test -f internal/burrow/phase3_placeholders.go`                                        | gone                                    | PASS   |

### Requirements Coverage

| Requirement | Source Plan(s)        | Description                                                                                       | Status    | Evidence                                                                                                                                                |
| ----------- | --------------------- | ------------------------------------------------------------------------------------------------- | --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| UX-01       | 03-00, 03-01, 03-08   | `Formatter` interface in `internal/format` produces JSON/YAML/table/TSV; handlers don't call `json.Marshal` directly | SATISFIED | `internal/format/format.go` declares `Formatter`; `endpoints_cmd.go` calls `formatRead` which uses `format.For`/`NewTable`. Direct `json.Marshal` calls reviewed: `version_cmd.go` uses it for the small fixed-shape payload (acceptable per design); `api_cmd.go` uses `json.Indent`/`json.Unmarshal`/`json.Valid` (validation, not formatting). |
| UX-02       | 03-00, 03-01..04, 03-08 | `--output json|yaml|table|tsv` on read commands; default human, explicit binding                | SATISFIED | Wired on `endpoints list/resolve`, `contracts show/validate`, `doctor`, `api` (json|yaml only). Defaults preserved.                                     |
| UX-03       | 03-00, 03-08          | `--output json` → exactly one valid JSON document on stdout; logs/notices to stderr               | SATISFIED | `TestStdoutPurity_*` GREEN. Live: `jq empty` succeeds for every read command; bundled-fallback Note appears only on stderr.                              |
| UX-04       | 03-00, 03-06          | `version` human one-liner; `version --json` → `{version, commit, date, go_version}`               | SATISFIED | Live: 4-key JSON, `go_version` prefixed with `go`. Tests `TestVersion_*` GREEN.                                                                          |
| UX-05       | 03-00, 03-05, 03-08   | Global `--debug` prints redacted req/resp metadata to stderr; never alters stdout in `--output json` | SATISFIED | `DebugTransport` wrapped outermost in `App.Run`. Redaction matches `AccessKey|Authorization|Cookie|api[-_]?key|secret|token|password` case-insensitively. Live: stdout unaffected. |
| UX-06       | 03-00, 03-04, 03-08   | `NO_COLOR` env + `--no-color` flag suppress ANSI in human output; structured formats always color-free | SATISFIED | `ColorEnabled(w, env, noColorFlag)` enforces 3-condition AND. `formatRead` passes `!a.NoColor && format.IsTTY(a.Out)` to `NewTable`. Live: 0 ANSI bytes in JSON/YAML/TSV; 0 with NO_COLOR=1; 0 with --no-color. |
| UX-07       | 03-00, 03-07          | Every command's `--help` includes ≥1 example; root `--help` groups by area                        | SATISFIED | `TestHelp_AllLeafCommandsHaveExamples` requires ≥12 leaves all with Examples (passes). 18 `Examples:` declarations across `*_cmd.go`. Live: 5 area headings in correct order. |
| TEST-03     | 03-00, 03-01..03      | `internal/format` has tests for each formatter incl. empty/nested/stdout-purity                   | SATISFIED | 35 test funcs in `internal/format/*_test.go`; `go test ./internal/format/... -count=1` ok.                                                              |
| TEST-04     | 03-00, 03-08          | CI integration test pipes read commands through `json.Valid`; fails on non-JSON byte              | SATISFIED | `internal/burrow/stdout_purity_test.go` 8 tests; `TestStdoutPurity_NoStdoutPollutionInReadCommands` cross-checks forbidden tokens; all GREEN.            |

REQUIREMENTS.md table confirms all 9 requirements marked **Complete** for Phase 3.

No orphaned requirements detected — every Phase 3 requirement ID is claimed by at least one plan and covered by code.

### Anti-Patterns Found

Scanned all files modified across phase 03 plans for stub patterns:

| File                                  | Line | Pattern                                          | Severity | Impact                                                                                       |
| ------------------------------------- | ---- | ------------------------------------------------ | -------- | -------------------------------------------------------------------------------------------- |
| `internal/burrow/api_cmd.go`          | 184  | `out = io.Discard` after writing to `outPath`    | INFO     | Intentional: `--out <file>` writes to file then discards stdout writes. Documented behavior. |
| `internal/format/grid.go`             | 38, 42, 84 | `return nil, nil, nil` for empty/nil input  | INFO     | Documented contract: empty data returns empty grid. Not a stub.                              |
| `internal/format/table.go`            | 60   | `// Empty data — write nothing` + `return nil`   | INFO     | Documented contract: table formatter writes nothing for empty data; matches golden fixture.  |

No blocker anti-patterns. No `TODO`/`FIXME`/`PLACEHOLDER` markers remain in Phase 3 production source. All `return nil` paths are documented contracts (empty input → empty output), not unimplemented stubs.

### Human Verification Required

None. Every observable truth was verified mechanically through grep, code reading, automated tests, and live behavioral spot-checks against a freshly-built binary. The phase goal is fully verifiable without human eyes:

- TTY-related visual quality (color rendering, table alignment in real terminals) is bracketed by golden fixtures and ANSI-byte counts; further visual verification is a polish concern, not a goal-achievement concern.
- `--debug` output formatting was sampled live and matches the documented format exactly.

### Gaps Summary

**No gaps.**

Phase 3 has delivered exactly what the goal demanded: every read command (`endpoints list/resolve`, `contracts show/validate`, `doctor`) plus the generic `api` command produces structured output via `--output json|yaml|table|tsv`. The CLI has a polished first-run experience with grouped root help, per-command examples, NO_COLOR/--no-color support, redacted debug output, and a stdout-purity invariant locked by 8 dedicated tests. The stdlib-only-at-runtime invariant is preserved (`yaml.v3` is a test-only dep).

Three notable strengths:

1. **Build-once-render-twice for doctor** — `DoctorReport` populated unconditionally; structured paths short-circuit, human path uses the same locals. No drift between formats.
2. **Outermost transport wrap for `--debug`** — each retry/rate-limit attempt logs independently because `DebugTransport` sits above the `httputil` transport stack.
3. **endpointTableRow Tabler adapter** — explicit 4-column projection avoids the reflection-based 10-column unreadable-grid pitfall that a naive JSON-roundtrip fallback would produce.

Phase 4 (shell completions) and Phase 5 (release/CI) inherit a stable structured-output surface.

---

_Verified: 2026-05-04T22:35:00Z_
_Verifier: Claude (gsd-verifier)_
