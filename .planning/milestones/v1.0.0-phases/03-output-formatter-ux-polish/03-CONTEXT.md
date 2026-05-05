# Phase 3: Output Formatter + UX Polish - Context

**Gathered:** 2026-05-04
**Status:** Ready for planning

<domain>
## Phase Boundary

Every read command produces structured output that scripts and pipelines can depend on. Adds a `Formatter` interface in `internal/format` exposing JSON, YAML, table, and TSV; wires `--output` flag across read commands (`endpoints list`, `endpoints resolve`, `contracts validate`, `api`, `doctor`, `version`). Adds `burrow version --json`, `--debug` with header redaction, `NO_COLOR`/`--no-color`, and `--help` examples per command.

**In scope:** UX-01..07, TEST-03, TEST-04.
**Out of scope:** Shell completions (Phase 4), release/distribution (Phase 5). No new resource subcommands.

</domain>

<decisions>
## Implementation Decisions

### Formatter Interface (UX-01)
- **Package:** `internal/format` (verbatim from REQ UX-01).
- **Interface:** `type Formatter interface { Format(w io.Writer, data any) error }` — single method, drop-in replacement for `json.Marshal` patterns; callers hand off `any` and never call `json.Marshal` directly.
- **Selection mechanism:** `format.For(name string) (Formatter, error)` factory; called once per command from `--output` flag value. Errors on unknown name.
- **Default format per command:** `table` for human-readable read commands (`endpoints list`, `contracts validate`, `doctor`, `version`); **passthrough** (current behavior) for `api` (raw response body, since users pipe it). `--output json|yaml|tsv|table` overrides explicitly.

### YAML Strategy (UX-02)
- **Approach:** **Custom emitter in `internal/format/yaml.go`** (~80–120 LoC). Stdlib has no YAML; project invariant is stdlib-only-at-runtime with one exception (`golang.org/x/net/html` from Phase 1). Adding `gopkg.in/yaml.v3` would require a 2nd exception — declined.
- **Feature surface:** Block-style only. Maps as `key: value\n`, sequences as `- item\n`, scalars as JSON-string-escaped strings, integers/floats/booleans/nulls as bare. No anchors, no tagged types, no comments preservation, no flow style.
- **Round-trip:** **Emit-only.** burrow only writes YAML, never reads it.
- **Validation in tests:** Tests use **`gopkg.in/yaml.v3` as a test-time dep** (in `go.mod` test-only via build tag or as indirect-via-test-file) to assert our emissions parse round-trip equal to the JSON source. The test dep is NOT a runtime dep.

### Table Rendering + Color (UX-02, UX-06)
- **Column width strategy:** Auto-size from longest cell per column with no wrapping; truncate values exceeding 80% of effective terminal width with `...` ellipsis.
- **Terminal width detection:** Read `$COLUMNS` env var if set and parsable as integer ≥ 20; otherwise default to **120 columns**. No `golang.org/x/term` dep — stdlib-only.
- **NO_COLOR detection:** `os.Getenv("NO_COLOR") != ""` (presence-not-value, per `no-color.org` spec) **OR** `--no-color` flag. Either suppresses ANSI escapes.
- **When to emit color:** Only in `table` output AND stdout is a TTY (detected via `os.Stdout.Stat()` mode bit) AND no NO_COLOR/--no-color set. **Never** in `json|yaml|tsv` (always plain — these are machine-consumed).
- **What gets colored:** Header rows bold; that's it. No semantic coloring (red errors, green success) in v1 — adds complexity without clear value.

### --debug Mode (UX-05)
- **Output location:** stderr only. Stdout is never touched by --debug logging.
- **What's logged:** request method + URL + request headers (with redaction) + response status + response headers + body byte length. **Body content is NOT logged** — privacy/safety.
- **Header redaction list (case-insensitive regex):** `AccessKey` (Bunny's primary header) plus `authorization|cookie|api[-_]?key|secret|token|password`. Replace value with `[REDACTED]`. Defense-in-depth.
- **--debug + --output json:** Stdout is unaffected; --debug only writes to stderr. Verified by TEST-04 (json.Valid on stdout).

### --help Examples (UX-07)
- **Mechanism:** Each `cli.Command` gains a `Long` field (or `Examples` field — planner picks based on existing `cli` struct) populated at command construction time. Help renderer appends an `EXAMPLES:` section after the existing usage/flags block.
- **Per-command map:** Each command implementation provides 1+ concrete example invocation strings. Top-level `burrow --help` lists subcommands grouped by area (auth, api, endpoints, contracts, scrape, config, doctor, version, completion).

### `burrow version --json` (UX-04)
- **Shape:** Exactly `{"version": "...", "commit": "...", "date": "...", "go_version": "..."}` per REQ UX-04. No extra fields.
- **Source:** Existing ldflags-injected `main.version`, `main.commit`, `main.date` plus `runtime.Version()` for go_version.
- **Default behavior (no flag):** Existing human-readable single line preserved (UX-04 explicit).

### Stdout Purity (UX-03 / TEST-04)
- When `--output json` is set, stdout MUST contain exactly one valid JSON document.
- All `Note: ...` / `Warning: ...` emissions MUST go to stderr (`a.Err`), never stdout (`a.Out`).
- The bundled-fallback notice from Phase 2 already goes to stderr — verify still true.
- A CI integration test pipes every read command through `json.Valid` (TEST-04).

### Claude's Discretion
- Internal layout of the formatter implementations (one file per format vs single file with switch).
- Whether `format.For` returns a struct or a closure.
- Specific table column choice for each command (e.g., for `endpoints list`: method, path, scope, base_url? planner picks based on what's most scannable).
- Whether `--debug` lives as a global flag (parsed before any subcommand) or per-command.
- ANSI color codes (planner picks reasonable subset; bold for headers is the only required style).
- Whether `--no-color` is a global flag or per-command — recommend global for symmetry with `--debug`.

</decisions>

<code_context>
## Existing Code Insights

### Reusable Assets
- **`internal/cli/cli.go`** — existing `Command` struct + `Runner`; minor extension for `Long`/`Examples` field.
- **`internal/burrow/app.go`** — `App` already has `Out`, `Err`, `In` writers (testable I/O redirection); formatter writes to `a.Out`.
- **`internal/burrow/commands.go`** — existing subcommand factories; extend each read command with `--output` flag declaration in its closure.
- **`internal/contracts/Contract` and `Endpoint` structs** — JSON-tagged with snake_case; YAML emitter can reuse the JSON tags (no new tags needed).
- **`internal/burrow/doctor_cmd.go`** — Phase 2 just added scope counts + connectivity probes; structured output adapter is the only new work.
- **`encoding/json`** — already used everywhere; passthrough for `--output json`.

### Established Patterns
- **Mock RoundTripper for HTTP tests** — reuse for `api --debug` redaction tests.
- **Table-driven tests** (`t.Run("name", func(t *testing.T){ ... })`).
- **Sentinel errors via `errors.New(...)`** — follow `internal/credentials.ErrNotFound` pattern.
- **Atomic writes** for state files — preserved (irrelevant in Phase 3 — no state writes).
- **Stdlib-only at runtime.** Phase 3 must NOT add new runtime deps. The only authorized exception remains `golang.org/x/net` from Phase 1.

### Integration Points
- **`internal/format/`** (NEW package): `format.go` (interface + factory), `json.go`, `yaml.go`, `table.go`, `tsv.go`, `*_test.go`.
- **`internal/burrow/<cmd>_cmd.go`** — every read command grows a `var <cmd>Output string` flag; default empty (uses command default), set to "json"/"yaml"/"table"/"tsv" by user.
- **`internal/burrow/debug.go`** (NEW): `redactHeaders(http.Header)`, `LogRequestResponse(w io.Writer, req *http.Request, resp *http.Response, bodyLen int)`. Uses an `http.RoundTripper` middleware that wraps `httputil.NewTransport` from Phase 1.
- **`internal/burrow/help.go`** (NEW or extension to cli): `EXAMPLES:` section renderer.
- **`internal/burrow/version_cmd.go`** — extend with `--json` flag; add struct + json.Marshal output.
- **`cmd/burrow/main.go`** — global `--debug`, `--no-color`, `--output` flag declarations (or planner picks per-command).
- **`go.mod`** — `gopkg.in/yaml.v3` MAY appear in `require` block as test-only dep; runtime imports must NOT pull it.

</code_context>

<specifics>
## Specific Ideas

- **Table column choices (planner refines):**
  - `endpoints list`: METHOD | PATH | SCOPE | BASE_URL
  - `contracts validate`: ENDPOINT | STATUS | ERROR
  - `doctor`: CHECK | STATUS | DETAIL
- **Test fixtures:** `internal/format/testdata/expected_endpoints.{json,yaml,table,tsv}` for golden-file comparison.
- **Stdout purity test (TEST-04):** spawn each read command via `exec.Command` with `--output json`, capture stdout, run through `json.Valid()`. Live-binary integration test in CI; mock-based test in unit tests.
- **YAML emitter test strategy:** marshal a Go value to YAML, parse back via `gopkg.in/yaml.v3`, compare against the original via reflect.DeepEqual.
- **Top-level `--help` grouping:** auth | api | endpoints | contracts | scrape | config | doctor | version (completion will be added in Phase 4).
- **Examples per command:** start with 1-2 concrete invocations covering the most common path. README quality benefit is significant.

</specifics>

<deferred>
## Deferred Ideas

- **Semantic coloring (red errors, green ✓)** — adds complexity; adds value mostly for doctor; defer to v2 polish.
- **`--output template=<go-template>`** — explicitly v2 (FMT-01 in REQUIREMENTS.md).
- **`--output csv`** — explicitly v2 (FMT-02).
- **Pager integration** — adding `less` integration is out of scope; users pipe to less themselves.
- **Localized output** — English only in v1; i18n would be a separate effort.
- **Manpage generation at runtime** — Phase 5 territory (REL-07 ships manpages via release pipeline).
- **`golang.org/x/term` runtime dep for proper TTY width** — declined; `$COLUMNS` env + 120-default is sufficient.
- **`gopkg.in/yaml.v3` runtime dep** — declined; custom emitter preserves stdlib invariant.

</deferred>
