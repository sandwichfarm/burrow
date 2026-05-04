---
phase: 03-output-formatter-ux-polish
plan: 01
subsystem: api
tags: [formatter, json, tsv, rfc-4180, encoding-json, factory-pattern, sentinel-error]

# Dependency graph
requires:
  - phase: 03-output-formatter-ux-polish
    provides: "Plan 03-00 RED scaffolding: format.go placeholder, 6 format/*_test.go skeletons with PLAN_3-NN markers, golden testdata fixtures (expected_endpoints.json, expected_endpoints.tsv)"
provides:
  - "internal/format/format.go: real Formatter interface, For factory, ErrUnknownFormat sentinel"
  - "internal/format/tabler.go: Tabler interface (Headers/Row) used by tsv now and table renderer in 03-03"
  - "internal/format/json.go: jsonFormatter — encoding/json.MarshalIndent passthrough with single trailing newline"
  - "internal/format/tsv.go: tsvFormatter — header + tab-joined rows + RFC-4180 quoting on tab/newline/CR/double-quote"
  - "internal/format/grid.go: minimal toGrid covering nil and []Tabler paths; reflection fallback deferred to 03-03"
  - "internal/format/yaml.go, table.go: empty-struct skeletons returning sentinel not-implemented errors so the For switch compiles before 03-02/03-03"
  - "internal/format/color.go: IsTTY/ColorEnabled placeholders moved out of format.go (full impl in 03-04)"
affects: ["03-02 yaml-emitter", "03-03 table-renderer", "03-04 color-and-no-color", "03-08 wire-output"]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Sentinel error wrap: ErrUnknownFormat is errors.Is-checkable; For wraps it via fmt.Errorf with %w plus offending name and supported list"
    - "Value-typed Formatter receivers: jsonFormatter{} / tsvFormatter{} / yamlFormatter{} / tableFormatter{} are zero-size structs returned by value from For — no pointer-receiver / heap-escape mismatch when comparing concrete types"
    - "Skeleton-stub-then-replace: each pending formatter (yaml, table) is a real struct with a Format method that returns a package-private not-implemented sentinel until its dedicated plan lands; this preserves For's switch type-safety today without panicking on misuse"
    - "toGrid as the single TSV/table input adapter: tsv calls toGrid in 03-01 (only []Tabler path lit); 03-03 widens it to handle reflection-based fallbacks without changing tsv.go"

key-files:
  created:
    - "internal/format/tabler.go (Tabler interface)"
    - "internal/format/color.go (IsTTY/ColorEnabled placeholders moved out of format.go)"
    - "internal/format/yaml.go (skeleton — full emitter in 03-02)"
    - "internal/format/table.go (skeleton — full renderer in 03-03)"
    - "internal/format/json.go (full jsonFormatter implementation)"
    - "internal/format/tsv.go (full tsvFormatter + tsvQuote)"
    - "internal/format/grid.go (minimal toGrid for []Tabler)"
  modified:
    - "internal/format/format.go (replaced 03-00 placeholder with Formatter interface + For factory + ErrUnknownFormat)"
    - "internal/format/format_test.go (TestFor_Json/TSV/Unknown/Empty turn GREEN; YAML/Table remain SKIP)"
    - "internal/format/json_test.go (3 TestJSON_* tests turn GREEN, including subtests for nil/empty/map/nested)"
    - "internal/format/tsv_test.go (6 TestTSV_* tests turn GREEN; endpointTabler adapter declared test-only)"

key-decisions:
  - "Value-typed Formatter receivers (For returns jsonFormatter{} not &jsonFormatter{}). Symmetric across all four formatters; zero-size structs cost nothing to copy; reflect.TypeOf comparison in tests is unambiguous."
  - "ErrUnknownFormat is exported and wrapped via fmt.Errorf %w, not returned bare. This lets callers errors.Is-check the sentinel while still surfacing the offending name and supported list in the message."
  - "Empty []Tabler emits a single \\n (the result of joining nil headers). Documented in TestTSV_EmptyData. Alternative — emit nothing — was rejected because Fprintln always writes \\n; matching that behavior keeps tsv.go branch-free."
  - "Skeleton structs for yamlFormatter / tableFormatter return package-private not-implemented sentinels (errYAMLNotImplemented, errTableNotImplemented) rather than panicking. Misuse fails loudly without taking the process down."
  - "toGrid keeps the nil case alongside []Tabler in 03-01 even though tsv tests don't exercise it directly. Plan 03-03 will widen this with reflection; landing nil now matches the documented contract and avoids reshaping the function signature later."
  - "endpointTabler adapter lives in tsv_test.go (lowercase, test-only). The real adapter that 03-08 introduces in internal/burrow can mirror this shape without coupling production to test fixtures."

patterns-established:
  - "Compile-pressure stubs: types declared in their target file (json.go, tsv.go, yaml.go, table.go) so the For switch in format.go references real symbols today; bodies are replaced as each plan lands."
  - "Sentinel error wrap idiom for unknown-input factory errors: errors.Is checkable by callers, wrapped with %w and a human message via fmt.Errorf."
  - "Test-only adapter types live in *_test.go in the same package — endpointTabler in tsv_test.go shows the shape the production adapter (in internal/burrow during 03-08) will mirror."

requirements-completed: [UX-01, UX-02, TEST-03]

# Metrics
duration: 4min
completed: 2026-05-04
---

# Phase 3 Plan 01: Formatter Package — JSON + TSV Summary

**Formatter interface + For factory + Tabler in internal/format, with encoding/json passthrough JSON formatter and RFC-4180-quoted TSV formatter; 13 RED tests turn GREEN.**

## Performance

- **Duration:** 4 min
- **Started:** 2026-05-04T19:31:29Z
- **Completed:** 2026-05-04T19:35:25Z
- **Tasks:** 3
- **Files modified:** 10 (7 created, 3 modified — plus updated json_test.go and tsv_test.go to assert real behavior)

## Accomplishments
- Replaced the 03-00 placeholder `internal/format/format.go` with the locked Formatter contract: single-method interface, `For(name)` factory dispatching to the four named formatters, and `ErrUnknownFormat` sentinel that callers can `errors.Is`-check.
- Implemented `jsonFormatter` as a thin `encoding/json.MarshalIndent` passthrough with a single trailing newline; the golden fixture `testdata/expected_endpoints.json` now matches byte-for-byte against a typed `[]contracts.Endpoint` slice.
- Implemented `tsvFormatter` with RFC-4180 cell quoting (tab, newline, CR, double-quote trigger `"..."` wrapping with `""` escapes); the golden fixture `testdata/expected_endpoints.tsv` matches byte-for-byte against the canonical 2-endpoint input.
- Defined the `Tabler` interface (`Headers() []string; Row() []string`) in its own file and the minimal `toGrid` adapter in `grid.go` covering nil and `[]Tabler`. This is the contract 03-03's table renderer extends with a reflection fallback.
- Carved off `IsTTY`/`ColorEnabled` placeholders into `color.go` so `format.go` is now free of stub helpers — the only thing in `format.go` is the locked interface + factory + sentinel.
- 13 RED stubs turn GREEN: 4 `TestFor_*` (Json, TSV, Unknown, Empty), 3 `TestJSON_*` (incl. 4 subtests in `NoTrailingGarbage`), 6 `TestTSV_*`. The 22 RED stubs guarded by `PLAN_3-02..07` markers still skip cleanly.

## Task Commits

Each task was committed atomically:

1. **Task 1-1: Formatter interface + For factory + Tabler** — `00133db` (feat)
2. **Task 1-2: jsonFormatter (encoding/json passthrough)** — `cec683c` (feat)
3. **Task 1-3: tsvFormatter (RFC-4180 quoting) + toGrid for []Tabler** — `06a89d6` (feat)

## Files Created/Modified

### `internal/format/` package
- `format.go` — replaced placeholder. Declares `Formatter` interface (`Format(io.Writer, any) error`), `For(name string) (Formatter, error)` factory, `ErrUnknownFormat` sentinel. Returns sentinel-wrapping errors for unknown names and a bare `format: empty name` error for `""`.
- `tabler.go` — `Tabler` interface (`Headers() []string; Row() []string`). Empty file outside the interface; consumed by `tsv.go` now and `table.go` in 03-03.
- `color.go` — `IsTTY` / `ColorEnabled` placeholder helpers (return `false`); full impl lands in 03-04. Carved out of the old `format.go` to keep the interface file clean.
- `json.go` — `jsonFormatter` value-typed struct. `Format` calls `json.MarshalIndent(data, "", "  ")` and appends `\n`. Marshal errors wrapped with `"json: marshal: "` prefix; writer errors returned bare.
- `tsv.go` — `tsvFormatter` value-typed struct. `Format` invokes `toGrid`, emits header line via `fmt.Fprintln(strings.Join(headers, "\t"))`, then per-row emits each cell through `tsvQuote` and joins. `tsvQuote` uses `strings.ContainsAny(s, "\t\n\r\"")` as the trigger and `strings.ReplaceAll` for the `"` -> `""` escape.
- `grid.go` — `toGrid(data any) (headers []string, rows [][]string, err error)`. Switch arm for `nil` (no error, no rows) and `[]Tabler` (headers from rows[0], rows from each instance, empty slice -> nil/nil). Default arm returns an error pointing to 03-03 for the reflection fallback.
- `yaml.go` — `yamlFormatter` skeleton: empty struct, `Format` returns `errYAMLNotImplemented`. 03-02 replaces the body.
- `table.go` — `tableFormatter` skeleton: same pattern as yaml.go. 03-03 replaces the body.
- `format_test.go` — `TestFor_Json` / `TestFor_TSV` assert `reflect.TypeOf(f).String()` matches `"format.jsonFormatter"` / `"format.tsvFormatter"`. `TestFor_Unknown` checks `errors.Is(err, ErrUnknownFormat)`, presence of `"unknown format"` and `"\"nope\""` in the message. `TestFor_Empty` checks for `"empty name"`. `TestFor_YAML` and `TestFor_Table` retain `t.Skip("PLAN_3-02|PLAN_3-03: implementation pending")`.
- `json_test.go` — `TestJSON_EmptySlice` asserts `[]\n` for `[]any{}`. `TestJSON_NestedStruct` constructs a `[]contracts.Endpoint` slice matching the golden fixture and `bytes.Equal`s the result against `testdata/expected_endpoints.json`. `TestJSON_NoTrailingGarbage` runs four subtests (nil, empty-slice, map, nested) verifying single trailing `\n`, no double-newline tail, `json.Valid` on the body, and decoder consumption with no `dec.More()`.
- `tsv_test.go` — `endpointTabler` adapter declared test-only. `TestTSV_GoldenEndpoints` byte-compares against `testdata/expected_endpoints.tsv`. `TestTSV_QuoteOnTabInValue` / `_Newline` / `_EscapeDoubleQuoteAsTwo` exercise the quoting trigger + escape. `TestTSV_PlainCellsUnquoted` asserts identity-mapping for safe cells. `TestTSV_EmptyData` documents the deterministic `"\n"` output for empty `[]Tabler`.

## Decisions Made

- **Value-typed receivers across all four formatters.** `For` returns `jsonFormatter{}` / `tsvFormatter{}` / `yamlFormatter{}` / `tableFormatter{}` directly — not pointers. Each is a zero-size struct; equality by type is unambiguous; `reflect.TypeOf(f).String()` matches `"format.jsonFormatter"` exactly. RESEARCH Pattern 1 explicitly recommended this; the plan body asked the executor to pick consistently, and value-typed wins on simplicity.
- **`ErrUnknownFormat` is the sentinel; the message is the human-readable surface.** `For` wraps it via `fmt.Errorf("%w %q (supported: ...)", ErrUnknownFormat, name)`. Tests check both the wrap (via `errors.Is`) and the message contents (offending name + supported list).
- **Empty `[]Tabler` emits `"\n"`.** Single empty header line, the natural result of `fmt.Fprintln(w, strings.Join(nil, "\t"))`. Documented in `TestTSV_EmptyData`. The plan offered this or "nothing" as alternatives; emitting `"\n"` matches stdlib `Fprintln` semantics with no special-case branch.
- **Skeleton not-implemented sentinels for yaml.go and table.go.** Each is a real struct whose `Format` returns a package-private sentinel error (`errYAMLNotImplemented`, `errTableNotImplemented`). Avoids panics, lets callers detect the gap programmatically, and keeps `For`'s switch type-safe without exporting symbols that 03-02/03-03 will replace.

## Deviations from Plan

None — plan executed exactly as written.

The plan said *"Empty struct declarations live in their respective files"* and *"jsonFormatter, yamlFormatter, tableFormatter, tsvFormatter MUST be declared as struct types (so the For switch compiles)"*. To honor that and keep Task 1-1 committable on its own, I created `json.go` / `tsv.go` / `yaml.go` / `table.go` in Task 1-1 with empty-struct + sentinel-returning `Format` stubs, then expanded `json.go` in Task 1-2 and `tsv.go` in Task 1-3. This matches the plan's pattern for `yamlFormatter` and `tableFormatter` (skeleton stubs with not-implemented sentinels).

## Issues Encountered

None. All three tasks compiled, tested green, and committed without rework.

## User Setup Required

None — pure refactoring of placeholder code into real implementations. No external services, no new env vars, no new runtime deps. The yaml.v3 test-only dep added in 03-00 remains untouched.

## Next Phase Readiness

- **03-02 (yaml-emitter):** `yamlFormatter` skeleton exists; `Format` body needs replacement with the JSON-roundtrip + custom emitter described in RESEARCH Pattern 3. `internal/format/yaml_test.go` already imports `gopkg.in/yaml.v3` for round-trip assertions.
- **03-03 (table-renderer):** `tableFormatter` skeleton exists. `toGrid` exists with `nil` and `[]Tabler` paths lit; 03-03 widens it with reflection-based handling for arbitrary structs and `[]map[string]any`. `Tabler` interface is locked and consumed by `tsv.go` so changes ripple to two formatters.
- **03-04 (color):** `color.go` is carved out and ready for real `IsTTY` / `ColorEnabled` bodies.
- **03-08 (wire-output):** Read commands can now call `format.For("json")` / `format.For("tsv")` and hand the resulting Formatter `[]Tabler` (for tsv) or any JSON-marshalable value (for json). The `endpointTabler` adapter pattern in `tsv_test.go` is the model for the production adapter that 03-08 will introduce in `internal/burrow/endpoints_cmd.go`.

All Phase 1/2 tests still pass unaltered. `go build ./...` clean, `go vet ./...` clean, `gofmt -l internal/format/` empty, no `yaml.v3` import in any non-test source file.

---
*Phase: 03-output-formatter-ux-polish*
*Completed: 2026-05-04*

## Self-Check: PASSED

All claims verified:
- [x] internal/format/format.go exists, has `type Formatter interface` and `ErrUnknownFormat` (verified)
- [x] internal/format/tabler.go exists with `type Tabler interface` (verified)
- [x] internal/format/json.go exists with `type jsonFormatter struct` and real Format body (verified)
- [x] internal/format/tsv.go exists with `type tsvFormatter struct` and `func tsvQuote` (verified)
- [x] internal/format/grid.go exists with `func toGrid` (verified)
- [x] internal/format/color.go, yaml.go, table.go skeletons exist (verified)
- [x] All 13 target tests GREEN: 4 TestFor_* + 3 TestJSON_* + 6 TestTSV_* (verified via go test)
- [x] 22 tests still SKIP cleanly with PLAN_3-02..07 markers (verified)
- [x] `go build ./...` clean (verified)
- [x] `go vet ./...` clean (verified)
- [x] `gofmt -l internal/format/` empty (verified)
- [x] No yaml.v3 imports in non-test sources (verified — grep returns 0)
- [x] All 3 task commits present in git log: 00133db, cec683c, 06a89d6 (verified)

```
$ git log --oneline -3
06a89d6 feat(03-01): implement tsvFormatter (RFC-4180 quoting) + toGrid for []Tabler
cec683c feat(03-01): implement jsonFormatter (encoding/json passthrough)
00133db feat(03-01): land Formatter interface + For factory + Tabler
```
