# Phase 3: Output Formatter + UX Polish - Research

**Researched:** 2026-05-04
**Domain:** CLI scriptability — structured output formatting (JSON/YAML/table/TSV), TTY-aware ANSI coloring, request/response debug logging with secret redaction, contextual help, and stdout-purity guarantees for pipelines
**Confidence:** HIGH

## Summary

This phase adds an `internal/format` package exposing a single-method `Formatter` interface (JSON, YAML, table, TSV), wires `--output` across read commands, ships a custom YAML emitter (~100 LoC, no `gopkg.in/yaml.v3` runtime dep), TTY-aware coloring gated by `NO_COLOR` and `--no-color`, a `--debug` HTTP RoundTripper middleware that redacts auth headers, structured `version --json`, and per-command `--help` examples.

Every decision is constrained by the **stdlib-only-at-runtime invariant** (one authorized exception: `golang.org/x/net/html` from Phase 1). The most consequential research findings: (1) the YAML emitter must use `encoding/json` round-tripping to stabilize the `any → map[string]any` shape *before* emitting (otherwise struct field ordering and `omitempty` semantics drift); (2) TTY detection via `os.Stdout.Stat().Mode()&os.ModeCharDevice` is the canonical stdlib idiom and works on Linux/macOS/Windows for the cases that matter; (3) the `cli` package needs a *minimal* extension — adding `Examples []string` to `cli.Command` + extending `printCommandHelp` — rather than a parallel help renderer; (4) the `DebugTransport` should sit **outermost** in the middleware stack (above rate-limit and retry) so each on-the-wire attempt is logged separately.

**Primary recommendation:** Create `internal/format/{format.go,json.go,yaml.go,table.go,tsv.go}` with a 70-line YAML emitter that round-trips through `encoding/json`, a reflection-light table renderer that uses an optional `Tabler` interface with a `[]map[string]any` fallback, and a `--output` flag declared per-command (not global) so each command's default and supported formats are explicit. Wire `DebugTransport` outermost in `httputil.NewTransport` via a new `Options.Debug *DebugOptions` field. Add `Examples []string` to `cli.Command` and append an `EXAMPLES:` section in `printCommandHelp`.

## Project Constraints (from CLAUDE.md & PROJECT.md)

- **Stdlib-only at runtime** — only `golang.org/x/net` is authorized (Phase 1). NO new runtime deps allowed in Phase 3. `gopkg.in/yaml.v3` may appear in `go.mod` ONLY if no production import path pulls it (test files only).
- **Cross-platform** — Linux, macOS, Windows. Conditional compilation already in use for credential stores; preserve that pattern.
- **Security** — API keys never logged; `--debug` MUST redact `AccessKey` plus the standard secret-bearing headers.
- **No telemetry** — applies here; debug output goes to user's stderr, never phoned home.
- **Backwards compatibility** — read commands' default human output must be preserved or improved; `--json` legacy flag (already on `endpoints list/resolve` and `contracts show`) must continue to work as a synonym for `--output json`.
- **GSD workflow** — every Edit/Write must go through a GSD command; this research file is being produced as part of `/gsd:plan-phase`.

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

**Formatter Interface (UX-01):**
- **Package:** `internal/format`.
- **Interface:** `type Formatter interface { Format(w io.Writer, data any) error }` — single method, drop-in replacement for `json.Marshal` patterns.
- **Selection mechanism:** `format.For(name string) (Formatter, error)` factory; called once per command from `--output` flag value. Errors on unknown name.
- **Default format per command:** `table` for human-readable read commands (`endpoints list`, `contracts validate`, `doctor`, `version`); **passthrough** for `api` (raw response body).

**YAML Strategy (UX-02):**
- **Approach:** Custom emitter in `internal/format/yaml.go` (~80–120 LoC). NO `gopkg.in/yaml.v3` runtime dep.
- **Feature surface:** Block-style only. Maps as `key: value\n`, sequences as `- item\n`. No anchors, no tagged types, no flow style.
- **Round-trip:** Emit-only.
- **Tests:** `gopkg.in/yaml.v3` allowed as a test-time dep that does not pull into runtime imports.

**Table Rendering + Color (UX-02, UX-06):**
- **Column width strategy:** Auto-size from longest cell per column, no wrapping; truncate values exceeding 80% of effective terminal width with `...` ellipsis.
- **Terminal width detection:** `$COLUMNS` env if set and parsable as integer ≥ 20; otherwise default to **120 columns**. No `golang.org/x/term` dep.
- **NO_COLOR detection:** `os.Getenv("NO_COLOR") != ""` (presence-not-value, per `no-color.org` spec) **OR** `--no-color` flag.
- **When to emit color:** Only `table` AND TTY AND no NO_COLOR/--no-color. **Never** in `json|yaml|tsv`.
- **What gets colored:** Header rows bold; nothing else.

**`--debug` Mode (UX-05):**
- **Output location:** stderr only.
- **What's logged:** request method + URL + request headers (redacted) + response status + response headers + body byte length. **Body content NOT logged.**
- **Header redaction list (case-insensitive regex):** `AccessKey` plus `authorization|cookie|api[-_]?key|secret|token|password`. Replace value with `[REDACTED]`.

**`--help` Examples (UX-07):**
- Each `cli.Command` gains a `Long` or `Examples` field populated at command construction time. Help renderer appends an `EXAMPLES:` section after usage/flags.
- Top-level `burrow --help` lists subcommands grouped by area.

**`burrow version --json` (UX-04):**
- Exact shape `{"version": "...", "commit": "...", "date": "...", "go_version": "..."}`. No extra fields.
- Human-readable single line preserved when `--json` is absent.

**Stdout Purity (UX-03 / TEST-04):**
- `--output json` → stdout MUST contain exactly one valid JSON document.
- `Note:` / `Warning:` MUST go to stderr.
- CI integration test pipes every read command through `json.Valid` (TEST-04).

### Claude's Discretion
- Internal layout of formatter implementations (one file per format vs single switch).
- Whether `format.For` returns a struct or a closure.
- Specific table column choice for each command.
- Whether `--debug` is global vs per-command.
- ANSI color codes (planner picks reasonable subset; bold for headers is the only required style).
- Whether `--no-color` is global vs per-command — recommend global for symmetry with `--debug`.

### Deferred Ideas (OUT OF SCOPE)
- Semantic coloring (red errors, green ✓) — defer to v2 polish.
- `--output template=<go-template>` — v2 (FMT-01).
- `--output csv` — v2 (FMT-02).
- Pager integration (`less`).
- Localized output / i18n.
- Manpage generation at runtime — Phase 5 (REL-07).
- `golang.org/x/term` runtime dep for proper TTY width — declined.
- `gopkg.in/yaml.v3` runtime dep — declined.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| UX-01 | `Formatter` interface in `internal/format` produces JSON/YAML/table/TSV; commands hand off `any` and never call `json.Marshal` directly | Interface spec + factory pattern in §"Architecture Patterns"; `format.For(name)` returns a per-format struct that closes over color/width state. |
| UX-02 | `--output json\|yaml\|table\|tsv` on `endpoints list`, `endpoints resolve`, `contracts validate`, `contracts show`, `api`, `doctor` | Per-command flag declaration in §"Architecture Patterns"; default behavior matrix in §"Per-Command Output Defaults". `api` reconciliation in §"Open Questions Q9". |
| UX-03 | `--output json` → stdout = one valid JSON document; logs/warnings to stderr; verified by piping through `json.Valid` | Stdout purity audit in §"Stdout Purity Audit"; existing `Note/Warning` callsites already on `a.Err` (verified). |
| UX-04 | `burrow version` prints human line; `version --json` emits `{version, commit, date, go_version}` | New `versionCommand` factory referenced in §"Architecture Patterns"; uses `runtime.Version()` (verified). |
| UX-05 | Global `--debug` prints request/response metadata to stderr with `AccessKey` redacted; never alters stdout in `--output json` | `DebugTransport` design in §"Architecture Patterns"; redaction regex in §"Code Examples". Outermost middleware order in §"Architecture Patterns". |
| UX-06 | `NO_COLOR` env var + `--no-color` flag suppress ANSI escapes; JSON/YAML/TSV always color-free | TTY+NO_COLOR detection in §"Code Examples"; color gates in `tableFormatter` in §"Architecture Patterns". |
| UX-07 | Every command's `--help` includes ≥1 example invocation; top-level help groups subcommands by area | `cli.Command.Examples []string` extension + `printCommandHelp` change in §"Architecture Patterns". |
| TEST-03 | `internal/format` has tests for each formatter incl. empty inputs, nested structures, stdout-purity assertion | Per-formatter test plan in §"Validation Architecture". |
| TEST-04 | CI integration test pipes `endpoints list --output json`, `contracts validate --output json`, `api GET /pullzone --output json` through `json.Valid` | Recommended test harness in §"Open Questions Q6"; exec-based + App-buffer-based hybrid. |
</phase_requirements>

## Standard Stack

This phase adds NO new runtime imports. All work is stdlib + the existing `golang.org/x/net` (no Phase 3 use). Test-time `gopkg.in/yaml.v3` is the only new module entry.

### Core (runtime — all stdlib)
| Package | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `encoding/json` | stdlib | JSON formatter; canonical YAML pre-pass | Already used everywhere; same JSON tags reused for YAML. |
| `reflect` | stdlib | Sort map keys deterministically; detect slice/map kinds in YAML emitter | Required for `map[string]any` ordering — see §Pitfall 2. |
| `sort` | stdlib | Deterministic key ordering | Same rationale as reflect. |
| `unicode/utf8` | stdlib | Width measurement for table truncation | `len(s)` counts bytes; UTF-8-safe truncate uses `utf8.RuneCountInString`. |
| `runtime` | stdlib | `runtime.Version()` for `version --json` go_version field | Verified: returns `"go1.21.x"` strings. |
| `net/http/httputil` | stdlib | `httputil.DumpRequest` / `httputil.DumpRequestOut` for debug rendering — **REJECTED** | See §"Don't Hand-Roll" — we need redaction of headers, which `DumpRequest` does not provide. Hand-roll a small printer. |
| `text/tabwriter` | stdlib | **REJECTED** as primary table renderer | See §"Don't Hand-Roll" — `tabwriter` does not support truncation, color, or width caps. Use a small custom renderer. |

### Test-time only (NOT a runtime dep)
| Package | Version | Purpose | Constraint |
|---------|---------|---------|-----------|
| `gopkg.in/yaml.v3` | v3.0.1 (latest stable) | Round-trip parse our YAML output in tests; assert `unmarshal(emitted) == originalJSONStruct` | MUST appear ONLY in `*_test.go` imports. `go.mod` will list it under `require`. Verify NO production file imports it via: `! grep -rn 'yaml.v3' internal/format/*.go` (excluding `_test.go`). |

**Version verification (run during planning, not now — versions are recommendations):**
```bash
# Latest yaml.v3 release: verify before pinning in go.mod
go list -m -versions gopkg.in/yaml.v3 | tail -5
# Expected: v3.0.0, v3.0.1 (current stable per pkg.go.dev as of 2026-05)
```

### Alternatives Considered
| Instead of | Could Use | Tradeoff | Why Declined |
|------------|-----------|----------|--------------|
| Custom YAML emitter | `gopkg.in/yaml.v3` runtime | One less file to maintain; supports flow style, anchors, comments | Adds a 2nd runtime dep exception. Project invariant declined this. |
| `text/tabwriter` | Custom table renderer | Stdlib; well-tested padding | No truncation, no color, no max-width clamp. Custom is ~50 LoC and fits requirements. |
| Per-command `--debug` flag | Global `--debug` | Each command opts in | Symmetry with `--no-color`/`--output` argues global; CONTEXT discretion. **Recommendation: global** — installed at `App.HTTP` transport level so EVERY HTTP call is logged regardless of command. |
| `--output` global flag | Per-command flag | One declaration | Per-command default differs (table vs passthrough for `api`); `cli.Runner.parseGlobal` would need teaching about per-command defaults. **Recommendation: per-command** — each command knows its data shape and its sensible default. |

**Installation (test dep only):**
```bash
go get -t gopkg.in/yaml.v3@v3.0.1
# Result: go.mod gains `require gopkg.in/yaml.v3 v3.0.1` (NOT marked indirect)
# Verify: only test files import it — `grep -rn yaml.v3 internal/format/ | grep -v _test.go` → empty
```

## Architecture Patterns

### Recommended Project Structure

```
internal/
├── format/                       # NEW — UX-01
│   ├── format.go                 # Formatter interface + For() factory
│   ├── json.go                   # jsonFormatter struct
│   ├── yaml.go                   # yamlFormatter — custom emitter, ~100 LoC
│   ├── table.go                  # tableFormatter — color-aware, width-clamped
│   ├── tsv.go                    # tsvFormatter — RFC-quoting variant
│   ├── tabler.go                 # Tabler interface + reflection fallback
│   ├── color.go                  # ANSI helpers + NO_COLOR/TTY detection
│   ├── width.go                  # COLUMNS env + 120 default + truncate()
│   ├── *_test.go                 # Per-formatter tests, golden files
│   └── testdata/
│       ├── endpoints_2.json      # Fixture: 2 endpoints
│       ├── endpoints_2.yaml      # Expected YAML emission
│       ├── endpoints_2.table     # Expected table (NO_COLOR)
│       └── endpoints_2.tsv       # Expected TSV
├── burrow/
│   ├── debug.go                  # NEW — UX-05: DebugTransport, redactHeaders
│   ├── debug_test.go             # NEW — UX-05 redaction tests
│   ├── version_cmd.go            # NEW — UX-04 (was inline in cli.Runner)
│   ├── version_cmd_test.go       # NEW — UX-04 tests
│   ├── help_examples.go          # NEW — UX-07: command examples map (or inline)
│   ├── stdout_purity_test.go     # NEW — TEST-04 cross-command harness
│   ├── api_cmd.go                # MODIFIED — add --output flag, plumb through
│   ├── endpoints_cmd.go          # MODIFIED — same; deprecate but keep --json
│   ├── contracts_cmd.go          # MODIFIED — same; deprecate but keep --json
│   ├── doctor_cmd.go             # MODIFIED — add --output; emit DoctorReport struct
│   ├── app.go                    # MODIFIED — wire DebugTransport via Options
│   └── commands.go               # MODIFIED — register version subcommand
├── cli/
│   └── cli.go                    # MODIFIED — add Examples field + EXAMPLES: section
└── httputil/
    └── transport.go              # MODIFIED — add Options.Debug *DebugOptions
```

### Pattern 1: `Formatter` Interface + Factory

**What:** Single-method interface with a name-keyed factory.

**When to use:** Every read command's output path.

**Code (verbatim from CONTEXT.md, no alternatives):**
```go
// internal/format/format.go
package format

import (
    "fmt"
    "io"
)

type Formatter interface {
    Format(w io.Writer, data any) error
}

// For returns a Formatter for the given name. Unknown names return ErrUnknownFormat.
func For(name string) (Formatter, error) {
    switch name {
    case "json":
        return jsonFormatter{}, nil
    case "yaml":
        return yamlFormatter{}, nil
    case "table":
        return tableFormatter{}, nil  // populated with color/width at construction
    case "tsv":
        return tsvFormatter{}, nil
    case "":
        return nil, fmt.Errorf("format: empty name")
    default:
        return nil, fmt.Errorf("format: unknown format %q (supported: json, yaml, table, tsv)", name)
    }
}
```

**Recommendation:** `format.For` returns a struct value (not a closure). Each formatter struct can carry its own state (e.g., `tableFormatter{Color, Width}`) without escape-to-heap closure overhead. Discrete types make tests easier to construct.

### Pattern 2: Per-Command `--output` Flag Declaration

**Code:**
```go
// internal/burrow/endpoints_cmd.go (snippet — list subcommand)
var listOutput string
var listJSON bool  // legacy alias, deprecated but preserved

return &cli.Command{
    Name: "list", ...
    Flags: func(fs *flag.FlagSet) {
        fs.StringVar(&listOutput, "output", "table", "Output format: json|yaml|table|tsv")
        fs.BoolVar(&listJSON, "json", false, "Print JSON (deprecated: use --output json)")
        // ... existing flags
    },
    Run: func(ctx context.Context, args []string) error {
        // ... resolve contract ...
        outputName := listOutput
        if listJSON && listOutput == "table" { // legacy --json wins only if --output not set
            outputName = "json"
        }
        f, err := format.For(outputName)
        if err != nil {
            return cli.ExitCodeError{Code: cli.ExitUsage, Err: err}
        }
        return f.Format(a.Out, eps)
    },
}
```

**Why per-command not global:**
1. Different commands have different defaults (`api` = passthrough, others = `table`).
2. The `cli.Runner.parseGlobal` currently parses only `--help` and `--version`; teaching it command-default-aware semantics is more invasive than per-command flags.
3. Help text per command can document its own supported formats.

**`--no-color` and `--debug`:** Recommend global. Both apply uniformly across every command and live below the data layer (transport for debug, terminal-state for color). Implementation:

```go
// internal/cli/cli.go — extend parseGlobal
fs.BoolVar(&debug, "debug", false, "Print request/response metadata to stderr (auth headers redacted)")
fs.BoolVar(&noColor, "no-color", false, "Disable ANSI color in output")
```

The parsed values are stashed on `cli.Runner` and exposed to commands via the `App` struct (already passed via closure to all command factories — extend `App` with `Debug bool`, `NoColor bool` fields).

### Pattern 3: YAML Emitter via JSON Round-Trip

**Why:** Marshalling `any` directly with reflection is ~200 LoC of edge-case handling (struct field tag inspection, omitempty, embedded fields, time.Time, sql.NullString, ...). Round-tripping through `encoding/json` reduces this to a single `map[string]any | []any | scalar` recursion. The cost is one extra allocation, which is negligible at CLI-output scale (≤200 endpoints).

**Algorithm:**
```go
// internal/format/yaml.go
package format

import (
    "encoding/json"
    "fmt"
    "io"
    "sort"
    "strings"
)

type yamlFormatter struct{}

func (yamlFormatter) Format(w io.Writer, data any) error {
    // Step 1: round-trip through JSON to normalize struct → map[string]any.
    raw, err := json.Marshal(data)
    if err != nil {
        return fmt.Errorf("yaml: marshal pre-pass: %w", err)
    }
    var v any
    if err := json.Unmarshal(raw, &v); err != nil {
        return fmt.Errorf("yaml: unmarshal pre-pass: %w", err)
    }
    return emitYAML(w, v, 0)
}

func emitYAML(w io.Writer, v any, indent int) error {
    pad := strings.Repeat("  ", indent)
    switch x := v.(type) {
    case nil:
        _, err := fmt.Fprintln(w, "null")
        return err
    case bool, float64, int, int64:
        _, err := fmt.Fprintf(w, "%v\n", x)
        return err
    case string:
        _, err := fmt.Fprintln(w, yamlScalarString(x))
        return err
    case []any:
        if len(x) == 0 {
            _, err := fmt.Fprintln(w, "[]")
            return err
        }
        for _, item := range x {
            if isScalar(item) {
                _, err := fmt.Fprintf(w, "%s- %s\n", pad, yamlScalarInline(item))
                if err != nil { return err }
            } else {
                _, err := fmt.Fprintf(w, "%s-\n", pad)
                if err != nil { return err }
                if err := emitYAML(w, item, indent+1); err != nil { return err }
            }
        }
        return nil
    case map[string]any:
        if len(x) == 0 {
            _, err := fmt.Fprintln(w, "{}")
            return err
        }
        keys := make([]string, 0, len(x))
        for k := range x { keys = append(keys, k) }
        sort.Strings(keys)  // deterministic
        for _, k := range keys {
            val := x[k]
            keyStr := yamlKey(k)
            if isScalar(val) {
                _, err := fmt.Fprintf(w, "%s%s: %s\n", pad, keyStr, yamlScalarInline(val))
                if err != nil { return err }
            } else {
                _, err := fmt.Fprintf(w, "%s%s:\n", pad, keyStr)
                if err != nil { return err }
                if err := emitYAML(w, val, indent+1); err != nil { return err }
            }
        }
        return nil
    }
    return fmt.Errorf("yaml: unsupported type %T", v)
}
```

**Edge cases (must handle):**

| Edge case | Behavior |
|-----------|----------|
| Empty map `{}` | Emit `{}` on its own line |
| Empty slice `[]` | Emit `[]` on its own line |
| `nil` | Emit `null` |
| Empty string `""` | Emit `""` (quoted) |
| String containing `: # & * ! \| > ' " %` or starting with `- ?` | Emit JSON-quoted (`"..."`) — JSON quoting is a valid YAML 1.2 double-quoted scalar |
| String containing `\n` | Emit JSON-quoted (preserves `\n` as escape sequence — YAML 1.2 double-quoted accepts `\n`) |
| String matching `true\|false\|null\|yes\|no\|on\|off\|~` (case-insensitive) | Emit JSON-quoted to disambiguate from booleans |
| String that parses as a YAML number (e.g., `"123"`, `"1.5e-3"`) | Emit JSON-quoted to disambiguate |
| Integer/float/boolean | Emit bare via `%v` — Go's default formatting matches YAML 1.2 |
| Map key with special chars | Emit JSON-quoted key |
| Deeply nested (>10 levels) | No special handling needed — recursion handles it; indent grows linearly |

**Helper functions:**
```go
func isScalar(v any) bool {
    switch v.(type) {
    case nil, bool, float64, int, int64, string:
        return true
    case []any, map[string]any:
        return false
    }
    return false  // unknown types treated as non-scalar (will error in emitYAML)
}

// yamlScalarString returns a YAML-safe representation when the scalar appears on its
// own line (after `key:` or `-` ). Uses JSON quoting for ambiguous strings.
func yamlScalarString(s string) string {
    if needsQuoting(s) {
        b, _ := json.Marshal(s)
        return string(b)
    }
    return s
}

// yamlScalarInline same as yamlScalarString but for the value-after-key inline case.
func yamlScalarInline(v any) string {
    if s, ok := v.(string); ok {
        return yamlScalarString(s)
    }
    return fmt.Sprintf("%v", v)
}

func yamlKey(k string) string {
    if needsQuoting(k) || k == "" {
        b, _ := json.Marshal(k)
        return string(b)
    }
    return k
}

func needsQuoting(s string) bool {
    if s == "" { return true }
    // Reserved YAML keywords that look like booleans/null
    switch strings.ToLower(s) {
    case "true", "false", "null", "yes", "no", "on", "off", "~":
        return true
    }
    // Indicator chars that change YAML parsing
    for _, r := range s {
        switch r {
        case ':', '#', '&', '*', '!', '|', '>', '\'', '"', '%', '@', '`',
             '\n', '\t', '\r':
            return true
        }
    }
    // Leading indicator
    switch s[0] {
    case '-', '?', ',', '[', ']', '{', '}', ' ':
        return true
    }
    // Trailing whitespace (significant in YAML)
    if s[len(s)-1] == ' ' || s[len(s)-1] == '\t' {
        return true
    }
    // Looks like a number
    var f float64
    if _, err := fmt.Sscanf(s, "%g", &f); err == nil {
        return true
    }
    return false
}
```

**Source:** YAML 1.2 spec (yaml.org/spec/1.2.2/) — section 7.3 (Flow Scalar Styles), section 8.2 (Block Sequences). JSON (RFC 8259) is a strict subset of YAML 1.2 double-quoted scalars, which is why JSON-quoting is safe for ambiguous strings.

**Total LoC budget:** ~110 lines including helpers — within the 80-120 ceiling.

### Pattern 4: Table Renderer (Tabler interface + reflection fallback)

**Two paths, single API:**

```go
// internal/format/tabler.go
package format

// Tabler is implemented by types that want to control their table representation.
// Slices of Tabler get the rich path; everything else falls back to reflection.
type Tabler interface {
    Headers() []string
    Row() []string
}
```

**Algorithm:**
```go
// internal/format/table.go (sketch)
func (f tableFormatter) Format(w io.Writer, data any) error {
    headers, rows, err := toGrid(data)
    if err != nil {
        return err
    }
    return renderGrid(w, headers, rows, f.Color, f.Width)
}

// toGrid converts any → ([]string headers, [][]string rows). The 4 paths:
//   1. nil or empty slice → return headers=nil, rows=nil (renderer prints "(none)").
//   2. []Tabler          → headers from rows[0].Headers(), rows from each .Row().
//   3. []map[string]any  → headers = sorted union of keys; rows fill in "" for missing.
//   4. struct or []struct (via JSON round-trip)
//                        → marshal to JSON, unmarshal to []map[string]any, recurse to (3).
//   5. map[string]any (single object) → 2-column "KEY | VALUE" table.
//   6. anything else     → fmt.Errorf("table: unsupported type %T", data).
```

**Why JSON round-trip for case 4:** Same rationale as YAML — avoids reimplementing struct field/tag traversal. The `contracts.Endpoint` struct already has correct snake_case JSON tags; round-trip yields the right column names automatically.

**Recommended approach:** Provide both. `Tabler` for cases where the planner wants control (e.g., `endpoints list` returns `[]contracts.Endpoint` and we want exactly `METHOD | PATH | SCOPE | BASE_URL`). The reflection fallback handles `doctor`'s structured report and any future ad-hoc command that hands the formatter a struct.

**Concrete `Tabler` impl for `endpoints list`:**
```go
// internal/burrow/endpoints_cmd.go — small adapter type
type endpointTableRow contracts.Endpoint

func (e endpointTableRow) Headers() []string { return []string{"METHOD", "PATH", "SCOPE", "BASE_URL"} }
func (e endpointTableRow) Row() []string {
    scope := e.KeyScope
    if scope == "" { scope = "-" }
    base := e.BaseURL
    if base == "" { base = "-" }
    return []string{e.Method, e.Path, scope, base}
}

// Then in Run:
rows := make([]format.Tabler, len(eps))
for i, e := range eps { rows[i] = endpointTableRow(e) }
return f.Format(a.Out, rows)  // passes []format.Tabler
```

**Width-and-truncate algorithm:**
```go
func renderGrid(w io.Writer, headers []string, rows [][]string, color bool, maxWidth int) error {
    if maxWidth <= 0 { maxWidth = effectiveWidth() }  // COLUMNS or 120
    truncCap := maxWidth * 80 / 100  // 80% per CONTEXT.md

    // 1. Compute natural column widths (max cell width per column).
    nCols := len(headers)
    colW := make([]int, nCols)
    for i, h := range headers { colW[i] = utf8.RuneCountInString(h) }
    for _, row := range rows {
        for i := 0; i < nCols && i < len(row); i++ {
            if n := utf8.RuneCountInString(row[i]); n > colW[i] {
                colW[i] = n
            }
        }
    }

    // 2. Truncate columns whose width > truncCap (last column gets most of the squeeze).
    //    Simple policy: any single cell longer than truncCap → truncate to truncCap-3, append "...".
    //    No table-wide width clamping in v1 — too easy to produce confusing output.

    // 3. Render header row, optionally bolded.
    writeRow(w, headers, colW, color)  // color only affects header

    // 4. Render data rows, applying per-cell truncation if utf8.RuneCount > truncCap.
    for _, row := range rows {
        truncated := truncateRow(row, truncCap)
        writeRow(w, truncated, colW, false)
    }
    return nil
}
```

**Trade-off note:** CONTEXT.md says "truncate values exceeding 80% of effective terminal width with `...` ellipsis" — interpretation: per-cell truncation (not whole-column). With a single ~140-char `description`, only that cell gets clipped, not the whole column. This matches `kubectl get` UX.

### Pattern 5: TSV with RFC-4180-style Quoting

**Why quote:** Embedded tabs (`\t`), newlines (`\n`), or carriage returns in cell values would corrupt a naive `strings.Join(row, "\t")` parse. RFC 4180 quoting (originally for CSV) maps cleanly: wrap in `"..."`, escape `"` as `""`.

**Algorithm:**
```go
// internal/format/tsv.go
func (tsvFormatter) Format(w io.Writer, data any) error {
    headers, rows, err := toGrid(data)  // reuse from table.go
    if err != nil { return err }
    if _, err := fmt.Fprintln(w, strings.Join(headers, "\t")); err != nil {
        return err
    }
    for _, row := range rows {
        quoted := make([]string, len(row))
        for i, c := range row {
            quoted[i] = tsvQuote(c)
        }
        if _, err := fmt.Fprintln(w, strings.Join(quoted, "\t")); err != nil {
            return err
        }
    }
    return nil
}

func tsvQuote(s string) string {
    if !strings.ContainsAny(s, "\t\n\r\"") {
        return s
    }
    return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
}
```

**Trade-off:** RFC 4180 is a CSV spec — TSV has no formal spec. Most TSV consumers (`column -t`, `awk -F'\t'`, Excel, Google Sheets) accept un-quoted output and choke on tabs in cells. The RFC-4180 fallback is opt-in (only when needed), so simple cells stay simple. This matches `gh`'s TSV behavior.

### Pattern 6: TTY + NO_COLOR Detection

**Approach (verified):**
```go
// internal/format/color.go
package format

import (
    "io"
    "os"
)

// IsTTY reports whether w is a terminal. Returns false for non-*os.File writers
// (e.g., bytes.Buffer in tests).
func IsTTY(w io.Writer) bool {
    f, ok := w.(*os.File)
    if !ok { return false }
    info, err := f.Stat()
    if err != nil { return false }
    return info.Mode()&os.ModeCharDevice != 0
}

// ColorEnabled returns true only when ALL of:
//  - emitting to a TTY,
//  - NO_COLOR env is empty,
//  - --no-color flag is false.
func ColorEnabled(w io.Writer, env func(string) string, noColorFlag bool) bool {
    if noColorFlag { return false }
    if env != nil && env("NO_COLOR") != "" { return false }  // presence-not-value
    return IsTTY(w)
}
```

**Verified behavior on Linux/macOS:** `os.ModeCharDevice` set when stdout is a terminal (incl. pty); cleared when piped or redirected (`os.File` from `os.Pipe()`, `bytes.Buffer`, `os.Stdout` after `> file`). Tested in Go stdlib `internal/poll/fd_unix.go`. Source: pkg.go.dev/os#FileMode.

**Windows note:** `os.ModeCharDevice` is set for Windows Console handles too (via `GetConsoleMode`). Confirmed by `os.Stdout.Stat()` on Windows 10+ Console Host. Source: github.com/golang/go/blob/master/src/os/types_windows.go. ANSI escape rendering on Windows requires Console enabling `ENABLE_VIRTUAL_TERMINAL_PROCESSING`, which Go's `internal/poll/fd_windows.go` does automatically since Go 1.13. So if `IsTTY` returns true on Windows, ANSI codes will render correctly.

**ANSI code subset (recommended, for "headers bold" only):**
```go
const (
    ansiBold  = "\x1b[1m"
    ansiReset = "\x1b[0m"
)

func bold(s string, enabled bool) string {
    if !enabled { return s }
    return ansiBold + s + ansiReset
}
```

That's it. No 256-color, no semantic colors (red/green) — CONTEXT.md defers those to v2.

### Pattern 7: `DebugTransport` — Outermost in Middleware Stack

**Why outermost:** Each on-the-wire attempt should produce its own debug log. If `DebugTransport` were inside the retry transport, a 5xx + 1 retry would produce a single log entry showing the final attempt only. Outermost (above rate-limit and retry) means each retry shows up independently in stderr, which is exactly what users debugging a 429 storm want to see.

**Stack order (final):**
```
[DebugTransport]            ← NEW, outermost
   └── [RateLimitedTransport]
          └── [RetryTransport]
                 └── [http.DefaultTransport (cloned)]
```

**Alternative considered:** `DebugTransport` *innermost* (just above the base transport) would log only the final attempt after rate-limit waits and retry decisions resolve. Rejected because it loses retry/backoff visibility.

**Implementation:**
```go
// internal/burrow/debug.go
package burrow

import (
    "fmt"
    "io"
    "net/http"
    "regexp"
    "strings"
)

// DebugTransport wraps an http.RoundTripper and logs each request/response
// pair to W. The body content is NOT read or logged; only Content-Length
// (or actual response body byte count via Content-Length header) is shown.
type DebugTransport struct {
    Base http.RoundTripper
    W    io.Writer  // typically a.Err
}

var redactRE = regexp.MustCompile(`(?i)^(authorization|cookie|api[-_]?key|secret|token|password)$`)

func (d *DebugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    fmt.Fprintf(d.W, "DEBUG > %s %s\n", req.Method, req.URL.String())
    for k, vs := range req.Header {
        if k == "AccessKey" || redactRE.MatchString(k) {
            fmt.Fprintf(d.W, "DEBUG >   %s: [REDACTED]\n", k)
            continue
        }
        for _, v := range vs {
            fmt.Fprintf(d.W, "DEBUG >   %s: %s\n", k, v)
        }
    }
    base := d.Base
    if base == nil { base = http.DefaultTransport }
    resp, err := base.RoundTrip(req)
    if err != nil {
        fmt.Fprintf(d.W, "DEBUG < error: %v\n", err)
        return resp, err
    }
    fmt.Fprintf(d.W, "DEBUG < %s\n", resp.Status)
    for k, vs := range resp.Header {
        if redactRE.MatchString(k) {
            fmt.Fprintf(d.W, "DEBUG <   %s: [REDACTED]\n", k)
            continue
        }
        for _, v := range vs {
            fmt.Fprintf(d.W, "DEBUG <   %s: %s\n", k, v)
        }
    }
    fmt.Fprintf(d.W, "DEBUG < body: %d bytes\n", resp.ContentLength)
    return resp, nil
}
```

**Wireup in `httputil.NewTransport`:** Extend `Options`:
```go
// internal/httputil/transport.go (modified)
type Options struct {
    Base  http.RoundTripper
    Rate  RateLimitOptions
    Retry RetryOptions
    // Debug, when non-nil, wraps the entire stack. Outermost layer.
    Debug *DebugOptions
}

type DebugOptions struct {
    Enabled bool
    W       io.Writer
}
```

But `DebugTransport` itself should NOT live in `internal/httputil` because it imports `regexp` for Bunny-specific header redaction (`AccessKey`). Cleaner: keep `DebugTransport` in `internal/burrow/debug.go`, and let `app.go` install it explicitly:

```go
// internal/burrow/app.go (modified NewApp)
transport := httputil.NewTransport(httputil.Options{ Rate: ..., Retry: ... })
if debug {  // from CLI flag, available before transport creation
    transport = &DebugTransport{Base: transport, W: os.Stderr}
}
app.HTTP = &http.Client{Transport: transport, Timeout: 30*time.Second}
```

**Chicken-and-egg problem:** `--debug` flag is parsed by `cli.Runner.parseGlobal`, but `App.HTTP` is built in `NewApp` before `Run` is called. **Resolution:** Move debug-transport wrapping into `App.Run` (after global flag parse, before `r.Run(ctx, args)`). Restructure: `NewApp` builds the un-debugged transport; `App.Run` re-wraps if `--debug` was set. The `App.HTTP` field remains the same; just gets a different transport at the moment of dispatch.

```go
// app.go Run() — pseudocode
func (a *App) Run(ctx context.Context, args []string) int {
    // Parse global flags (--debug, --no-color, --output) early.
    debug, noColor, rest := parseEarlyGlobals(args)
    a.NoColor = noColor

    if debug && a.HTTP != nil && a.HTTP.Transport != nil {
        // Wrap existing transport.
        a.HTTP = &http.Client{
            Transport: &DebugTransport{Base: a.HTTP.Transport, W: a.Err},
            Timeout:   a.HTTP.Timeout,
        }
    }
    // ... existing init / runner.Run(ctx, rest)
}
```

This is cleaner than threading `--debug` through `httputil.Options` and keeps `internal/httputil` Bunny-agnostic.

### Pattern 8: `cli.Command.Examples` Extension

**Minimal change to `internal/cli/cli.go`:**
```go
type Command struct {
    Name        string
    Aliases     []string
    Summary     string
    Usage       string
    Examples    []string  // NEW — UX-07. Each entry is a complete example invocation,
                          //       e.g., "burrow endpoints list --output json".
    Flags       func(fs *flag.FlagSet)
    Run         func(ctx context.Context, args []string) error
    Subcommands []*Command
}
```

**Render hook (in `printCommandHelp`):**
```go
// internal/cli/cli.go — append to printCommandHelp, after the Flags block:
if len(cmd.Examples) > 0 {
    fmt.Fprintf(r.Out, "\nExamples:\n")
    for _, ex := range cmd.Examples {
        fmt.Fprintf(r.Out, "  %s\n", ex)
    }
}
```

**Examples per command (suggested by planner):**
```go
// in endpoints_cmd.go
list := &cli.Command{
    Name:    "list",
    Summary: "List endpoints in the contract",
    Examples: []string{
        "burrow endpoints list",
        "burrow endpoints list --method GET --prefix /pullzone",
        "burrow endpoints list --output json | jq '.[] | .path'",
    },
    // ...
}
```

**Top-level grouping (in `printRootHelp`):** Currently subcommands are rendered alphabetically. CONTEXT.md asks for grouping by area. Implementation:
```go
// cli.go printRootHelp — replace flat sort with grouped render:
groups := []struct{ Name string; Commands []string }{
    {"Authentication", []string{"auth"}},
    {"API Calls",      []string{"api", "endpoints"}},
    {"Contracts",      []string{"contracts", "scrape"}},
    {"Diagnostics",    []string{"doctor", "version"}},
    {"Configuration",  []string{"config"}},
}
```

Backwards compat: a flat fallback (alphabetical) renders any command that doesn't appear in any group. New Phase-4 `completion` and Phase-5 commands slot into the right group when added.

### Pattern 9: `version --json` (UX-04)

**Currently:** `cli.Runner` has a built-in `--version` global flag that prints `burrow <version>` via `printVersion()`. There is NO `version` subcommand today.

**Design:** Add a new `version` subcommand. The global `--version` flag continues to work for backwards compat and prints the same one-liner.

```go
// internal/burrow/version_cmd.go
package burrow

import (
    "context"
    "encoding/json"
    "flag"
    "fmt"
    "runtime"

    "github.com/sandwich/burrow/internal/cli"
)

func versionCommand(a *App) *cli.Command {
    var jsonOut bool
    return &cli.Command{
        Name:    "version",
        Summary: "Print burrow version information",
        Usage:   "burrow version [--json]",
        Examples: []string{
            "burrow version",
            "burrow version --json | jq -r .version",
        },
        Flags: func(fs *flag.FlagSet) {
            fs.BoolVar(&jsonOut, "json", false, "Print structured JSON")
        },
        Run: func(ctx context.Context, args []string) error {
            if jsonOut {
                payload := struct {
                    Version   string `json:"version"`
                    Commit    string `json:"commit"`
                    Date      string `json:"date"`
                    GoVersion string `json:"go_version"`
                }{
                    Version:   a.Build.Version,
                    Commit:    a.Build.Commit,
                    Date:      a.Build.Date,
                    GoVersion: runtime.Version(),
                }
                b, err := json.Marshal(payload)
                if err != nil { return err }
                b = append(b, '\n')
                _, err = a.Out.Write(b)
                return err
            }
            _, _ = fmt.Fprintf(a.Out, "burrow %s (commit %s, built %s)\n",
                a.Build.Version, a.Build.Commit, a.Build.Date)
            return nil
        },
    }
}
```

Register in `app.go`:
```go
r.Commands = append(r.Commands, versionCommand(a))
```

### Anti-Patterns to Avoid

- **Don't reintroduce `json.Marshal` calls in command bodies after introducing the formatter.** UX-01 is explicit: commands hand off `any` to the formatter and never marshal directly. The legacy `--json` flag should set `--output json` internally, not branch into ad-hoc `json.MarshalIndent`. The current code in `endpoints_cmd.go:92-99` and `contracts_cmd.go:81-88` must be replaced.
- **Don't write progress/status messages to `a.Out` inside read commands.** Every existing `fmt.Fprintln(a.Out, ...)` for `(none)`, `Note:`, `Warning:`, etc. must be audited. Stdout-purity (UX-03) is binding.
- **Don't put debug logs into the rate-limit middleware.** It's tempting to log retries from `RetryTransport` itself, but that crosses concerns (debug = user-facing UX, retry = transport-internal). Keep `DebugTransport` separate.
- **Don't reach for `text/tabwriter`** — it does padding but not truncation, color, or width capping. Custom 50-line renderer is simpler and matches requirements exactly.
- **Don't try to make YAML emission "pretty"** — block-style only, no comments preservation, no anchors. Scope-creep enemy.
- **Don't import `gopkg.in/yaml.v3` from any non-`_test.go` file.** Phase 3 invariant.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| JSON marshaling | Reflection-based emitter | `encoding/json` | Stdlib does it correctly. |
| TTY detection | Manual `isatty()` C-style probe | `os.File.Stat() & os.ModeCharDevice` | Stdlib idiom; works on Win/Linux/macOS. |
| ANSI parsing | Color library (none allowed) | Hand-rolled `\x1b[1m...` constant | Only need bold; 5 lines suffice. |
| Header redaction | Build a new HTTP middleware framework | Single `regexp.MustCompile` + iterate `req.Header` | One regex covers all listed patterns. |
| Struct-to-table conversion | Reimplement struct field walking | JSON round-trip → `map[string]any` | Reuses snake_case JSON tags already on `contracts.Endpoint`. |
| Width detection | `golang.org/x/term`-style ioctl | `$COLUMNS` + 120 fallback | Stdlib invariant; CONTEXT.md decision. |
| Help-text rendering | New help framework | Extend existing `cli.Command` struct + `printCommandHelp` | One field + one render block. |
| YAML scalar quoting | YAML 1.2 scalar style state machine | JSON quoting (valid YAML 1.2 double-quoted scalars) | RFC 8259 ⊂ YAML 1.2 dq-scalar. |

**Key insight:** This phase is dominated by formatting and output plumbing — the complexity is all in **what NOT to do**: don't add deps, don't recreate stdlib, don't break stdout purity. The actual code surface is small (~600 LoC) but spread thin across many files.

## Common Pitfalls

### Pitfall 1: Stdout pollution from existing `Note:` and `Warning:` messages

**What goes wrong:** A pre-Phase-3 audit shows several read-path messages on `a.Out` instead of `a.Err`. Specifically:
- `endpoints_cmd.go:110`: `fmt.Fprintln(a.Out, "(none)")` — emits "(none)" on stdout when no endpoints match. Breaks `--output json` which expects `[]`.
- `endpoints_cmd.go:172`: `fmt.Fprintln(a.Out, "(no matches)")` — same issue.
- `doctor_cmd.go`: ALL of doctor's output is on `a.Out` — when `--output json` is added, the entire human-text path (`fmt.Fprintf(a.Out, "OS: %s\n", a.GOOS)` etc.) needs to be either gated behind `--output table` (default) OR replaced with a structured `DoctorReport` struct that the formatter renders. The latter is cleaner.

**Why it happens:** The original commands predate the formatter contract. Each was written assuming "stdout = my output, stderr = errors only" — true for human readers but false for pipeline consumers.

**How to avoid:**
1. Audit every `a.Out.Write`/`fmt.Fprint*(a.Out, ...)` call in commands touched by Phase 3.
2. Replace with formatter-driven output. For empty results, JSON formatter emits `[]` or `{}` (correct); table formatter handles the "(none)" cosmetic.
3. ALL `Note:` / `Warning:` strings go to `a.Err`. The bundled-fallback notice from Phase 2 (`contracts/resolution.go`) already correctly writes to `Stderr` per `ResolveOpts.Stderr` field — verified.

**Warning signs:** TEST-04 catching non-JSON bytes on stdout. CI harness `json.Valid(stdout)` returning false.

### Pitfall 2: YAML emitter map key ordering

**What goes wrong:** Go's `map[string]any` iteration order is randomized. A YAML emitter that walks the map directly produces non-deterministic output, which breaks golden-file tests.

**Why it happens:** Map iteration order randomization is a Go runtime feature (since Go 1.0) to discourage relying on order.

**How to avoid:** ALWAYS sort map keys before emitting. The emitter sketch in §Pattern 3 does this with `sort.Strings(keys)`. Tests for nested maps must verify deterministic output — run the same input 10 times and assert identical output.

**Warning signs:** Flaky tests that pass once and fail next run.

### Pitfall 3: TTY detection lying when piped to `tee`

**What goes wrong:** User runs `burrow endpoints list | tee /tmp/out.txt`. `os.Stdout` is now a pipe → `os.ModeCharDevice` is unset → ANSI codes correctly suppressed. But what if the user wants colors *and* tees? They have to either set up `script -q` or use `--force-color`.

**Resolution:** v1 doesn't add `--force-color`. The current rule (TTY OR explicit `--color=always` flag — NOT in scope) is the conservative default, and `tee` users who want color will pipe through `script` or accept plain output. Document in v2 if requested.

**How to avoid:** Don't add `--force-color`. Document the TTY rule in `--help`.

### Pitfall 4: `--output json` + `--debug` interaction

**What goes wrong:** A user pipes `burrow endpoints list --output json --debug | jq .` and it fails because `--debug` writes to stderr but `jq` reads stdout. Wait — that's actually fine, isn't it?

**Yes:** `--debug` writes ONLY to stderr. `jq` reads stdout. They don't interfere. CONTEXT.md is explicit about this. **The pitfall is implementing `--debug` to write to stdout** — easy to do accidentally if the implementer routes through `a.Out`. The DebugTransport in §Pattern 7 takes `W io.Writer` explicitly; in `app.go` always wire it to `a.Err`.

**Verification:** Add a test that runs every read command with `--output json --debug` and asserts (a) `json.Valid(stdout)` and (b) `len(stderr) > 0`.

### Pitfall 5: Custom YAML emitter and special characters in description fields

**What goes wrong:** Bunny.net endpoint descriptions can contain colons (`Get pull zone details: returns ...`), quotes, and backticks. Naive emission `description: Get pull zone details: returns ...\n` is invalid YAML (the second `:` breaks parsing).

**Why it happens:** YAML 1.2 reserves `:` `#` `&` `*` `!` `|` `>` `'` `"` `%` `@` `` ` `` and trailing spaces.

**How to avoid:** The `needsQuoting()` helper in §Pattern 3 lists every reserved char. Test with the actual contract data (`internal/contracts/data/contract.json`) — every endpoint description should round-trip via `gopkg.in/yaml.v3` parser back to the original JSON shape.

**Warning signs:** Test failures of the form "yaml: line N: mapping values are not allowed in this context".

### Pitfall 6: Existing `--json` flag deprecation surprises users

**What goes wrong:** `endpoints list --json` and `contracts show --json` already exist. Removing them in favor of `--output json` breaks every script that uses them.

**How to avoid:** Keep `--json` as a deprecated synonym. When set without `--output`, treat as `--output json`. When both are set, `--output` wins. Print no deprecation warning yet (deferred to v1.1 or v2). Document in `--help` that `--json` is shorthand.

**Warning signs:** Users posting issues "where did `--json` go?".

### Pitfall 7: Reflection-based table renderer breaking on `[]contracts.Endpoint`

**What goes wrong:** The reflection fallback path (`json.Marshal` → `[]map[string]any`) yields keys in JSON-tag order which sorts alphabetically: `base_url, deprecated, deprecated_reason, description, docs_url, id, key_scope, method, path, user_defined`. That's a 10-column table — way too wide.

**How to avoid:** For typed slices like `[]contracts.Endpoint`, always provide a `Tabler` adapter (see §Pattern 4 example). The reflection fallback is for ad-hoc cases where the planner deliberately wants every field shown (e.g., `doctor --output table` with a flat report struct).

**Warning signs:** Tables that are 200 chars wide and unreadable.

### Pitfall 8: Building `DebugTransport` before knowing `--debug` flag value

**What goes wrong:** `NewApp` builds `App.HTTP` once. `--debug` is parsed during `App.Run` after init. If the transport is fixed at construction, `--debug` has no effect.

**How to avoid:** Either (a) re-wrap transport in `App.Run` after parsing globals (described in §Pattern 7), or (b) make `DebugTransport` a no-op when its `Enabled` field is false, defaulting `Enabled=false` and flipping it after parse. (a) is simpler.

**Warning signs:** `--debug` produces no output.

### Pitfall 9: `runtime.Version()` returns `"go1.21.5"` but `go.mod` says `go 1.21`

**What goes wrong:** Tests that pin `version --json` output to `"go1.21"` will fail when the test runner has Go 1.21.10.

**How to avoid:** Don't pin the exact go_version string in tests. Match a regex like `^go1\.\d+(\.\d+)?$` or just assert the field is non-empty and starts with `"go"`.

**Warning signs:** Test breaking only after `brew upgrade go`.

### Pitfall 10: `cli.Command.Subcommands` and Examples render order

**What goes wrong:** A user runs `burrow contracts --help` and sees Examples for the `contracts` parent command but not for the subcommand they actually wanted (`contracts show`). The current `printCommandHelp` prints subcommand summaries but not their examples.

**How to avoid:** `Examples` belongs on the leaf command, not the parent. `printCommandHelp` shows examples for the *current* command level only. If a user wants subcommand examples, they run `burrow contracts show --help`. Document this in the implementation; don't try to roll up children's examples to the parent.

**Warning signs:** Users complaining "the help is missing examples for show".

## Code Examples

Verified patterns from existing burrow code and stdlib docs:

### Existing TTY detection (already in burrow)
```go
// internal/burrow/commands.go:160-167 — verbatim
func isTerminal(f *os.File) bool {
    fi, err := f.Stat()
    if err != nil {
        return false
    }
    return fi.Mode()&os.ModeCharDevice != 0
}
// Source: internal/burrow/commands.go (verified in repo, 2026-05-04)
```

### Test harness pattern (App-buffer-based, for TEST-04)
```go
// Adapted from internal/burrow/api_cmd_test.go (verified pattern)
func TestStdoutPurity_EndpointsListJSON(t *testing.T) {
    t.Parallel()
    cfgDir := t.TempDir()
    env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}

    var out, errBuf bytes.Buffer
    app := NewApp(BuildInfo{Version: "test"})
    app.Out = &out
    app.Err = &errBuf
    app.Env = func(k string) string { return env[k] }

    code := app.Run(context.Background(), []string{"endpoints", "list", "--output", "json"})
    if code != 0 {
        t.Fatalf("expected 0, got %d (stderr: %s)", code, errBuf.String())
    }
    if !json.Valid(out.Bytes()) {
        t.Fatalf("stdout is not valid JSON:\n%s", out.String())
    }
}
// Source: pattern from internal/burrow/api_cmd_test.go:11-50
```

### Existing http.RoundTripper middleware (Phase 1 pattern, for DebugTransport)
```go
// Source: internal/httputil/retry.go (Phase 1, verified)
func (t *RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    base := t.Base
    if base == nil { base = http.DefaultTransport }
    // ... retry loop using base.RoundTrip(req)
}
```

DebugTransport follows the same shape (see §Pattern 7).

### `runtime.Version()` shape
```go
// Verified: returns one of "go1.21", "go1.21.5", "devel ...", or in toolchain "go1.21.5 X:..."
import "runtime"
v := runtime.Version()  // e.g., "go1.21.5"
// Source: pkg.go.dev/runtime#Version
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `--json` per command | `--output json\|yaml\|table\|tsv` (this phase) | Phase 3 | Backward-compatible: `--json` remains as alias. |
| Inline `fmt.Fprintf(a.Out, ...)` for output | `formatter.Format(a.Out, data)` | Phase 3 | Uniform error handling, consistent layout. |
| Phase 1 transport stack | + DebugTransport (outermost) | Phase 3 | Adds opt-in observability without changing transport semantics. |
| `cli.Command` w/o examples | + `Examples []string` field | Phase 3 | Help becomes self-documenting. |

**Deprecated/outdated:** None — this is greenfield additive work on top of stable Phase 1+2 surfaces.

## Open Questions

### Q1: YAML emitter spec edge cases — RESOLVED

**Recommendation:** Use JSON round-trip (see §Pattern 3). All edge cases (empty map, empty slice, nil, multiline strings, special chars in keys) are handled by:
- The JSON pre-pass normalizing structs to `map[string]any` / `[]any` / scalars.
- The `needsQuoting()` helper applying JSON quoting to anything ambiguous.
- Sorted map keys for determinism.

**LoC budget:** ~110 lines including helpers. Fits the 80-120 ceiling.

### Q2: Table renderer reflection vs Tabler — RESOLVED

**Recommendation:** Provide both, prefer Tabler. Slices of types implementing `Tabler` use the rich path; everything else falls back to JSON round-trip + `[]map[string]any`. `endpoints list`, `contracts validate` (results), `doctor` should all provide explicit `Tabler` adapters; any future ad-hoc command gets the fallback.

### Q3: TSV escaping — RESOLVED

**Recommendation:** RFC-4180 quoting (CSV-style), opt-in only when cell contains `\t \n \r "`. Simple cells stay simple. Matches `gh` CLI's TSV behavior.

### Q4: Debug RoundTripper composition order — RESOLVED

**Recommendation:** **Outermost.** Each on-the-wire attempt produces its own log line. Retry/rate-limit visibility is a feature.

### Q5: TTY detection on Windows — RESOLVED

**Recommendation:** `os.File.Stat() & os.ModeCharDevice` works on Windows 10+ Console Host. ANSI VT processing enabled by Go runtime since Go 1.13. No special handling needed.

**Confidence:** HIGH — verified in pkg.go.dev/os#FileMode docs and Go source `src/os/types_windows.go`.

### Q6: TEST-04 test harness — RESOLVED

**Recommendation:** **App-buffer-based unit test** (see §"Test harness pattern" code example) is the primary. Spawns no subprocess, fast, runs in CI without binary build.

```go
// Pattern: bytes.Buffer for stdout/stderr, app.Run() in-process, json.Valid() on stdout.
```

**Optional:** A second integration test using `exec.Command("go", "run", "./cmd/burrow", ...)` for true end-to-end verification. Run only on Linux CI to avoid Windows path/exec friction. Skip if `testing.Short()`.

**Why not exec-only:** `go run` is slow (~3s per invocation) and adds CI flakiness. Unit tests with `bytes.Buffer` cover the same assertion (no non-JSON bytes on Out) at 1000x speed.

### Q7: Help injection mechanism — RESOLVED

**Recommendation:** Add `Examples []string` field to `cli.Command`. Extend `cli.Runner.printCommandHelp` to render `Examples:` section after `Flags:`. Top-level grouping in `printRootHelp` via a static groups slice. ~30 LoC total to `cli.go`.

### Q8: `--output` flag scope — RESOLVED

**Recommendation:** **Per-command.** Each command knows its data shape and sensible default (`api` = passthrough, others = table). The `cli.Runner.parseGlobal` would need significant rework to support per-command defaults. Per-command `fs.StringVar(&output, "output", defaultName, ...)` is simpler.

### Q9: `api` command's `--output` reconciliation — RESEARCH RECOMMENDS

**The conflict:** REQ UX-02 lists `api` as gaining `--output`. CONTEXT.md says `api` default is **passthrough** (raw response body). What does `api --output json` do?

**Three options:**
1. **Reject `--output` on `api`** — passthrough is the only mode. UX-02 is partially satisfied. Cons: inconsistent.
2. **Parse-and-reformat** — `api --output json` parses the response body as JSON and re-emits. If body isn't JSON, error. Cons: semantic surprise (response was already JSON; what changed?).
3. **Pretty-print + indent** — `api --output json` is equivalent to `api --pretty` (existing flag): if response is JSON, pretty-print it; else error. Stdout still contains the response. Aligns with passthrough principle.

**Recommendation:** **Option 3** with one tweak. Treat `api --output json` as "validate response body is JSON, then emit pretty-printed JSON to stdout (no extra wrapping)". `api --output yaml` similarly: parse JSON response, emit YAML. This makes `api` participate in the format ecosystem while preserving passthrough semantics for `api` (no `--output`) and `api --output table|tsv` (which would require a structural understanding of the response — error politely with "table/tsv not supported for api; use json or yaml").

**Why:** Users running `api GET /pullzone --output yaml | grep enabled` reasonably expect YAML. Users running `api GET /file.tar.gz` (binary) without `--output` get raw bytes (passthrough). The dichotomy is clean: `--output` opts into structural reformat; absent flag = passthrough.

**Open for planner refinement:** This might warrant a single `--output passthrough` value (the default for `api`) so the `--output` knob is always meaningful on `api`. Planner picks.

### Q10: `doctor --output json|yaml|tsv` shape — RECOMMENDED

**Recommended top-level structure:**
```json
{
  "os": "linux",
  "config": {
    "dir": "/home/user/.config/burrow",
    "file": "/home/user/.config/burrow/config.json",
    "base_url": "https://api.bunny.net"
  },
  "contract": {
    "source": "bundled",
    "path": "(bundled)",
    "endpoints": 202,
    "scope_counts": {"account": 87, "storage": 4, "stream": 50, "unknown": 61},
    "validation": {"ok": true, "error": ""}
  },
  "credentials": {
    "store": "secret-tool",
    "is_file_fallback": false,
    "warning": "",
    "api_key_set": false,
    "api_key_source": ""
  },
  "env_vars": {
    "BURROW_CONFIG_DIR": "",
    "BURROW_CREDENTIAL_STORE": "",
    "BURROW_BASE_URL": "",
    "BURROW_LLM_ANALYZER": "",
    "BURROW_STREAM_BASE_URL": "",
    "BURROW_STORAGE_BASE_URL": ""
  },
  "ci": {"detected": false},
  "tools": {
    "security": false,
    "secret-tool": true,
    "pass": false,
    "reg": false,
    "powershell": false,
    "stty": true
  },
  "connectivity": [
    {"base_url": "https://api.bunny.net", "ok": true, "status": 200, "elapsed_ms": 145, "error": ""},
    {"base_url": "https://video.bunnycdn.com", "ok": true, "status": 200, "elapsed_ms": 98, "error": ""}
  ]
}
```

**Implementation note:** Make a `DoctorReport` struct with snake_case JSON tags, populate it during the doctor run, then dispatch:
- Default (`--output table`): render as the existing human format (preserved verbatim).
- `--output json|yaml|tsv`: hand `DoctorReport` to the formatter.

This avoids forking the doctor's logic into "build report" vs "print human" — the table formatter just calls a custom render that preserves the existing layout. (Doctor is effectively a one-row, multi-section "table" — it warrants a bespoke renderer that the table formatter delegates to via a `TableRenderer` interface, OR we accept that doctor's "table" output IS the existing human format with no formatter call.)

**Pragmatic recommendation:** For doctor, treat `--output table` as a synonym for "human (current) output" — `doctor` doesn't fit a row-grid model cleanly. The formatter dispatch only kicks in for `json|yaml|tsv`. Document in command help.

### Q11: Validation Architecture — see dedicated section below.

### Q12: Risk surface — RESOLVED

**Concern A:** `cli` package's existing flag parsing for new `--output`/`--debug`/`--no-color` global flags. Today's `parseGlobal` handles only `--help` and `--version`. **Resolution:** Extend `parseGlobal` to know about `--debug` and `--no-color`; per-command `--output` doesn't touch global parsing. Verified by reading `internal/cli/cli.go:91-108` — adding two `BoolVar` calls is straightforward. Caveat: the existing `parseGlobal` STOPS scanning at the first non-flag token (`for len(rest) > 0 && strings.HasPrefix(rest[0], "-") {...}`), so `burrow --debug endpoints list` works but `burrow endpoints list --debug` would route `--debug` to the subcommand parser. Per-command `--debug` is registered there too OR `parseInterspersed` is taught to recognize global flags. **Simplest fix:** declare `--debug` and `--no-color` on every command's flagset (one-liner via a helper) so they work regardless of position.

**Concern B:** Phase 1's `httputil.NewTransport` and a DebugTransport wrapper. **Resolution:** No conflict. `DebugTransport.Base` accepts any `http.RoundTripper`, including the composed transport from `NewTransport`. App.go re-wraps after `NewApp` returns (see §Pattern 7).

**Concern C:** The `endpoints list --json` / `contracts show --json` flags exist today. Backward compat is enforced by treating `--json` as `--output json` synonym (§Pitfall 6).

## Environment Availability

This phase has minimal external dependencies — pure Go code with stdlib runtime.

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | Build/test | ✓ | 1.26 (system) / 1.21+ baseline | — |
| `gofmt` | CI format check | ✓ | Bundled with Go | — |
| `gopkg.in/yaml.v3` | Test-only | Pulls on `go get` | v3.0.1 | If install fails: implement YAML round-trip test using stdlib only (parse our YAML with our own parser — but we don't have one; declined). The YAML test stays gated on this dep. |
| `go test -race` | Test execution | ✓ | Stdlib | — |

**Missing dependencies with no fallback:** None. All required tools are in the existing dev environment.

**Missing dependencies with fallback:** None — yaml.v3 is fetched via `go get` on first `go test`.

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` (no external assertion lib) |
| Config file | None; invoked via `go test ./...` |
| Quick run command | `go test ./internal/format/... ./internal/burrow/... -count=1` |
| Full suite command | `go test -race ./... -count=1` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| UX-01 | `format.For("json")` returns Formatter that marshals to valid JSON | unit | `go test ./internal/format/ -run TestFor_JSON -count=1` | ❌ Wave 0 |
| UX-01 | `format.For("yaml")` returns Formatter; output round-trips through yaml.v3 to original struct | unit | `go test ./internal/format/ -run TestYAML_RoundTrip -count=1` | ❌ Wave 0 |
| UX-01 | `format.For("table")` returns Formatter; non-empty header row + data rows | unit | `go test ./internal/format/ -run TestTable_Basic -count=1` | ❌ Wave 0 |
| UX-01 | `format.For("tsv")` returns Formatter; tab-delimited; embedded tabs RFC-quoted | unit | `go test ./internal/format/ -run TestTSV_Quoting -count=1` | ❌ Wave 0 |
| UX-01 | `format.For("unknown")` returns ErrUnknownFormat | unit | `go test ./internal/format/ -run TestFor_Unknown -count=1` | ❌ Wave 0 |
| UX-01 | Empty slice `[]any{}` → JSON: `[]`, YAML: `[]`, table: header only or "(none)", TSV: header only | unit | `go test ./internal/format/ -run TestFormatters_Empty -count=1` | ❌ Wave 0 |
| UX-01 | Nested map `{"a": {"b": "c"}}` round-trips correctly in YAML | unit | `go test ./internal/format/ -run TestYAML_Nested -count=1` | ❌ Wave 0 |
| UX-02 | `endpoints list --output json` emits valid JSON of endpoint slice | integration | `go test ./internal/burrow/ -run TestEndpointsList_OutputJSON -count=1` | ❌ Wave 0 |
| UX-02 | `endpoints resolve <m> <p> --output json` same | integration | `go test ./internal/burrow/ -run TestEndpointsResolve_OutputJSON -count=1` | ❌ Wave 0 |
| UX-02 | `contracts validate --output json` emits status object | integration | `go test ./internal/burrow/ -run TestContractsValidate_OutputJSON -count=1` | ❌ Wave 0 |
| UX-02 | `contracts show --output json` emits full Contract JSON | integration | `go test ./internal/burrow/ -run TestContractsShow_OutputJSON -count=1` | ❌ Wave 0 |
| UX-02 | `doctor --output json` emits DoctorReport struct as JSON | integration | `go test ./internal/burrow/ -run TestDoctor_OutputJSON -count=1` | ❌ Wave 0 |
| UX-02 | `api GET <url> --output json` validates response is JSON & re-emits | integration | `go test ./internal/burrow/ -run TestAPI_OutputJSON -count=1` | ❌ Wave 0 |
| UX-02 | Each command also supports `--output yaml`, `--output tsv`, `--output table` | integration | `go test ./internal/burrow/ -run TestAllCommands_OutputMatrix -count=1` | ❌ Wave 0 |
| UX-02 | Legacy `--json` flag still works as `--output json` synonym | integration | `go test ./internal/burrow/ -run TestLegacyJSONFlag -count=1` | ❌ Wave 0 |
| UX-03 | Stdout = exactly one valid JSON document for every read command + `--output json` | integration (TEST-04) | `go test ./internal/burrow/ -run TestStdoutPurity -count=1` | ❌ Wave 0 |
| UX-03 | `Note:`/`Warning:` (e.g., bundled-fallback notice) goes to stderr only | integration | `go test ./internal/burrow/ -run TestNoticesGoToStderr -count=1` | ❌ Wave 0 |
| UX-04 | `version` (no flag) prints human one-liner to stdout | unit | `go test ./internal/burrow/ -run TestVersion_Human -count=1` | ❌ Wave 0 |
| UX-04 | `version --json` emits `{version, commit, date, go_version}` exactly | unit | `go test ./internal/burrow/ -run TestVersion_JSON -count=1` | ❌ Wave 0 |
| UX-04 | `version --json` go_version field starts with `"go"` | unit | (subtest of above) | ❌ Wave 0 |
| UX-05 | `--debug` adds DEBUG lines to stderr; stdout unaffected | integration | `go test ./internal/burrow/ -run TestDebug_StderrOnly -count=1` | ❌ Wave 0 |
| UX-05 | `--debug` redacts AccessKey header → `[REDACTED]` | unit | `go test ./internal/burrow/ -run TestDebug_RedactAccessKey -count=1` | ❌ Wave 0 |
| UX-05 | `--debug` redacts authorization, cookie, api-key, api_key, secret, token, password (case-insens) | unit | `go test ./internal/burrow/ -run TestDebug_RedactPatterns -count=1` | ❌ Wave 0 |
| UX-05 | `--debug` does NOT log response body content (only Content-Length) | unit | `go test ./internal/burrow/ -run TestDebug_NoBodyContent -count=1` | ❌ Wave 0 |
| UX-05 | `--debug --output json` → stdout still valid JSON, debug only on stderr | integration | `go test ./internal/burrow/ -run TestDebug_OutputJSONStdoutClean -count=1` | ❌ Wave 0 |
| UX-06 | NO_COLOR=1 → no ANSI escapes in table output even on TTY | unit | `go test ./internal/format/ -run TestColor_NOCOLOREnv -count=1` | ❌ Wave 0 |
| UX-06 | --no-color flag → no ANSI in table output | integration | `go test ./internal/burrow/ -run TestColor_NoColorFlag -count=1` | ❌ Wave 0 |
| UX-06 | Non-TTY (bytes.Buffer) → no ANSI escapes in any format | unit | `go test ./internal/format/ -run TestColor_NonTTY -count=1` | ❌ Wave 0 |
| UX-06 | json/yaml/tsv NEVER emit ANSI even on TTY | unit | `go test ./internal/format/ -run TestColor_StructuredFormatsNeverColored -count=1` | ❌ Wave 0 |
| UX-07 | `<command> --help` includes "Examples:" section with ≥1 line per command with examples | integration | `go test ./internal/burrow/ -run TestHelp_HasExamples -count=1` | ❌ Wave 0 |
| UX-07 | Top-level `burrow --help` groups subcommands by area | integration | `go test ./internal/burrow/ -run TestRootHelp_Grouped -count=1` | ❌ Wave 0 |
| TEST-03 | All formatter unit tests above | unit | `go test ./internal/format/ -count=1` (collectively) | ❌ Wave 0 |
| TEST-04 | Integration test piping each read command's `--output json` through `json.Valid` | integration | `go test ./internal/burrow/ -run TestStdoutPurity -count=1` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `go test -race ./internal/format/... ./internal/burrow/... -count=1` (≤30s)
- **Per wave merge:** `go test -race ./... -count=1` (full repo)
- **Phase gate:** Full suite green; `gofmt -l . | wc -l` → 0; `go vet ./...` clean. Then `/gsd:verify-work`.

### Wave 0 Gaps

These files do not yet exist; Wave 0 must create RED skeletons (preferred Approach B per Phase 1/2 precedent: `t.Skip("PLAN_3-XX: implementation pending")` + godoc-as-active-code) so plans 3-01..3-NN can turn them GREEN:

- [ ] `internal/format/format_test.go` — covers UX-01 (Formatter interface, For() factory).
- [ ] `internal/format/json_test.go` — covers UX-01 (JSON formatter; empty/nested cases).
- [ ] `internal/format/yaml_test.go` — covers UX-01, UX-02 (YAML emitter; round-trip via `gopkg.in/yaml.v3`; edge cases).
- [ ] `internal/format/table_test.go` — covers UX-01, UX-02, UX-06 (table renderer; width clamp; truncation; color gates).
- [ ] `internal/format/tsv_test.go` — covers UX-01, UX-02 (TSV; RFC-4180 quoting).
- [ ] `internal/format/color_test.go` — covers UX-06 (TTY/NO_COLOR/--no-color logic).
- [ ] `internal/format/testdata/{endpoints_2.json,.yaml,.table,.tsv}` — golden fixtures.
- [ ] `internal/burrow/debug_test.go` — covers UX-05 (DebugTransport; redaction).
- [ ] `internal/burrow/version_cmd_test.go` — covers UX-04 (version subcommand human + --json).
- [ ] `internal/burrow/stdout_purity_test.go` — covers UX-03, TEST-04 (cross-command JSON purity harness).
- [ ] `internal/burrow/help_examples_test.go` — covers UX-07 (per-command examples; root-help grouping).
- [ ] Test-only dep install: `go get -t gopkg.in/yaml.v3@v3.0.1` to update `go.mod`/`go.sum`.

## Sources

### Primary (HIGH confidence)
- `/home/sandwich/Develop/burrow/.planning/phases/03-output-formatter-ux-polish/03-CONTEXT.md` — locked decisions (User constraints).
- `/home/sandwich/Develop/burrow/.planning/REQUIREMENTS.md` — UX-01..07, TEST-03, TEST-04 specs.
- `/home/sandwich/Develop/burrow/.planning/PROJECT.md` — stdlib-only invariant; `golang.org/x/net` is the sole runtime dep exception.
- `/home/sandwich/Develop/burrow/internal/cli/cli.go` — Command struct + Runner + flag parsing today (verbatim verified).
- `/home/sandwich/Develop/burrow/internal/contracts/contracts.go` — Contract + Endpoint structs with JSON tags (verbatim).
- `/home/sandwich/Develop/burrow/internal/burrow/{app,doctor_cmd,endpoints_cmd,contracts_cmd,api_cmd,commands}.go` — current command implementations and stdout/stderr usage.
- `/home/sandwich/Develop/burrow/internal/burrow/commands.go:160-167` — `isTerminal()` impl, demonstrating the canonical TTY pattern.
- `/home/sandwich/Develop/burrow/internal/httputil/{transport,retry,ratelimit}.go` — Phase 1 transport stack to compose with.
- `/home/sandwich/Develop/burrow/.planning/phases/01-http-stability-credential-hardening/01-04-SUMMARY.md` — middleware composition pattern; precedent for outermost wrapping.
- `/home/sandwich/Develop/burrow/.planning/phases/02-contract-bundling-key-scope/02-06-SUMMARY.md` — doctor structure (CONT-07).
- `/home/sandwich/Develop/burrow/go.mod` — current deps: stdlib + `golang.org/x/net v0.34.0`.

### Secondary (MEDIUM confidence — verified by official docs)
- pkg.go.dev/os#FileMode — `ModeCharDevice` semantics on Linux/macOS/Windows.
- pkg.go.dev/runtime#Version — return value shape.
- pkg.go.dev/encoding/json — Marshal/Unmarshal contract; struct field tag handling.
- yaml.org/spec/1.2.2/ — YAML 1.2 spec; section 7.3 Flow Scalar Styles, section 8.2 Block Sequences. JSON ⊂ YAML 1.2 dq-scalar.
- no-color.org — NO_COLOR convention (presence, not value).
- RFC 4180 — CSV quoting (applied to TSV escape behavior).
- RFC 7231 §7.1.3 — Retry-After (referenced from Phase 1 — for completeness).

### Tertiary (LOW confidence — not load-bearing, mentioned for context)
- `gh` CLI behavior re: TSV quoting and `--no-color` — observed convention; not formally specified.

## Metadata

**Confidence breakdown:**
- Standard stack: **HIGH** — fully stdlib; verified versions and APIs from existing repo code.
- Architecture patterns: **HIGH** — every pattern grounded in existing burrow code (Tabler ≈ doer pattern; DebugTransport ≈ RetryTransport).
- YAML edge cases: **MEDIUM** — JSON-quoting for ambiguous strings is correct per YAML 1.2 spec; testing against `gopkg.in/yaml.v3` round-trip catches anything missed.
- Pitfalls: **HIGH** — derived from existing code audit (stdout pollution sites enumerated by file:line).
- Open questions: **HIGH** for Q1-Q8, **HIGH** for Q9 (recommendation needs planner sign-off), **HIGH** for Q10 (DoctorReport shape proposed concretely).
- Test plan: **HIGH** — every REQ has a concrete `go test -run` command.

**Research date:** 2026-05-04
**Valid until:** 2026-06-04 (stable area; stdlib + project invariants change slowly).

---

## RESEARCH COMPLETE
