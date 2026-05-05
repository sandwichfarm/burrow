---
phase: 03-output-formatter-ux-polish
plan: 03
subsystem: api
tags: [formatter, table, width-detection, truncation, reflection, ansi-color, tabler-interface, json-roundtrip-fallback]

# Dependency graph
requires:
  - phase: 03-output-formatter-ux-polish
    provides: "Plan 03-01: Formatter interface + For factory + Tabler interface + minimal toGrid (nil and []Tabler paths)"
  - phase: 03-output-formatter-ux-polish
    provides: "Plan 03-00: RED stubs in table_test.go with PLAN_3-03 markers + golden testdata/expected_endpoints.table fixture (regenerated this plan)"
provides:
  - "internal/format/width.go: effectiveWidth() reads $COLUMNS env (>=20 wins, else 120) + truncate(s, max) helper that clips to (max-3) runes + '...'"
  - "internal/format/table.go: tableFormatter{Color, Width} struct + Format method + renderGrid algorithm + writeRow helper with ANSI bold gating"
  - "internal/format/grid.go: extended toGrid with reflection paths — map[string]any (KEY|VALUE), []map[string]any (sorted union), typed []ConcreteType where ConcreteType implements Tabler (reflection-driven), JSON-roundtrip default for arbitrary structs/slices"
  - "internal/format/testdata/expected_endpoints.table: regenerated golden fixture matching deterministic 2-space-gap output"
affects: ["03-04 color-and-no-color (consumes Color flag, gates auto-detection)", "03-08 wire-output (read commands call format.For('table'))"]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Tabler-interface-first with reflection fallback: typed slices ([]ConcreteType) where ConcreteType implements Tabler are walked via reflect.Value.Index without forcing callers to convert to []Tabler. JSON-roundtrip handles everything else (struct → []map[string]any → sorted-union headers)."
    - "Last-column unpadded: writeRow pads cells 0..n-2 to column width with trailing spaces, emits the final cell raw. Eliminates trailing whitespace on every row without a separate trim pass and matches kubectl/gh CLI conventions."
    - "ANSI codes outside the padding plane: bold/reset wrap the cell *content* before padding is appended. Visible-rune width math (utf8.RuneCountInString) stays correct because the escape sequences carry zero printable width."
    - "Truncation cap floored at minTruncCap (10): even with COLUMNS=20 (just above the minUsableWidth threshold), truncCap*80/100 = 16 stays usable. Below 10, '...' would dominate and cells become illegible — clamp prevents that pathology."
    - "Width detection via $COLUMNS only (no x/term dep): stdlib invariant preserved. Integer >= 20 wins; else fall back to 120. Non-integer / empty / below-threshold → 120."

key-files:
  created:
    - "internal/format/width.go (effectiveWidth + truncate, ~60 LoC)"
  modified:
    - "internal/format/table.go (replaced 03-01 skeleton with full tableFormatter — Color/Width fields, renderGrid, writeRow, ANSI bold constants)"
    - "internal/format/grid.go (extended toGrid with map[string]any, []map[string]any, reflection-driven typed-Tabler slice, JSON-roundtrip default)"
    - "internal/format/table_test.go (replaced PLAN_3-03 t.Skip stubs with real assertions for 12 TestTable_* tests)"
    - "internal/format/testdata/expected_endpoints.table (regenerated to match deterministic 2-space-gap emission; previous fixture had inconsistent 3-space gap on PATH→SCOPE boundary)"

key-decisions:
  - "Last column emitted unpadded (writeRow). Two motivations: (a) trailing whitespace is meaningless in a final-cell context and visually noisy, (b) the existing 03-00 fixture had no trailing whitespace on the BASE_URL column. Padding cells 0..n-2 only gives a clean, deterministic output without a separate strings.TrimRight pass."
  - "minTruncCap = 10 (clamp). The plan specified `truncCap = maxWidth * 80 / 100`; with COLUMNS=20 (just above the 20-threshold), that's 16, which is fine. But if a future plan introduces a smaller minUsableWidth or a per-column scaling pass, the clamp protects against truncCap < 4 (where '...' alone fills the cell). Documented in the constant's comment."
  - "Reflection-driven typed-Tabler-slice path (tablerSliceToGrid). Plan said 'data.([]Tabler) → headers + rows directly', which only matches if callers explicitly construct []Tabler. The reflection fallback handles []endpointTabler / []DoctorReportRow without callsite conversion — same one-liner check (elemType.Implements(tablerType)) the stdlib uses for json.Marshaler detection. This is a Rule 2 deviation: critical for the production wireup in 03-08, where read commands hand the formatter their concrete typed slice."
  - "Empty []Tabler → empty output (no header line). This differs from TSV's behavior (TSV emits a single '\\n' for empty []Tabler, documented in 03-01's TestTSV_EmptyData). Rationale: the table formatter is the human-readable surface and a lone empty header line is misleading visual noise. JSON formatter still emits '[]' for empty slice; TSV emits a header line; table emits nothing. Each format's empty form matches its consumer's expectations."
  - "Golden fixture regenerated. The 03-00 fixture used a 3-space gap between PATH and SCOPE (inconsistent with the 2-space gap elsewhere). My deterministic emitter produces 2-space gaps throughout. The plan explicitly authorized regeneration: 'If the fixture in 03-00 doesn't match exactly, regenerate it deterministically by writing a tiny test helper that emits with this implementation, then capture-and-write to fixture.'"
  - "ANSI bold scoped to header only. Plan said 'Color flag true: header row wrapped in \\x1b[1m...\\x1b[0m'. Implementation wraps each header *cell* (so individual columns can later be styled differently — semantic coloring deferred to v2 per CONTEXT.md). Data rows pass bold=false to writeRow unconditionally, locking in the 'header-only color' UX."

patterns-established:
  - "Reflection-driven Tabler discovery via reflect.TypeOf((*Tabler)(nil)).Elem() + elemType.Implements(...). Same idiom as stdlib's encoding/json driver-side type lookup. Future formatters that need to walk typed slices (e.g., a hypothetical CSV formatter in v2) can call tablerSliceToGrid directly."
  - "Truncation as a per-cell pass before column-width computation. Truncate first, then measure → renderGrid never sees raw oversized cells, so colW never exceeds truncCap. Simpler than a two-pass 'measure, then re-truncate' algorithm and matches kubectl's render order."
  - "Constant-floor pattern (minTruncCap, minUsableWidth). Both width.go's 20-threshold and table.go's truncCap clamp use named constants rather than inline magic numbers. Keeps the policy decision visible at the call site."
  - "Last-cell-unpadded as a deterministic-output strategy. Adopted from observation that the 03-01 TSV emitter naturally avoids trailing whitespace by joining with '\\t' (no trailing tab); the table formatter's parallel discipline avoids trailing space."

requirements-completed: [UX-02, UX-06]

# Metrics
duration: 7min
completed: 2026-05-04
---

# Phase 3 Plan 03: Table Renderer Summary

**Width-aware aligned-column table renderer with Tabler-first dispatch + JSON-roundtrip reflection fallback; $COLUMNS env detection (else 120); 80% truncation with `...`; optional ANSI-bold header gated by Color flag — turning 7 RED TestTable_* tests GREEN.**

## Performance

- **Duration:** ~7 min
- **Started:** 2026-05-04T19:40:18Z
- **Completed:** 2026-05-04T19:47:28Z
- **Tasks:** 2 (both TDD)
- **Files modified:** 4 (1 created — width.go; 3 modified — table.go, grid.go, table_test.go; 1 fixture regenerated — testdata/expected_endpoints.table)

## Accomplishments

- **width.go** (created, ~60 LoC). `effectiveWidth()` reads `$COLUMNS` via `os.Getenv`, returns the integer if it parses and is `>= 20`, else `120` (CONTEXT.md decision). `truncate(s, max)` clips strings to `(max-3)` runes plus `"..."` so the total rune count is exactly `max`. Defensive cases: `max <= 0` returns `""`; `max <= 3` returns the first `max` runes (no room for the ellipsis suffix — pathological case, callers should ensure cap stays comfortable).
- **table.go** (replaced skeleton). `tableFormatter{Color, Width int}` is now a real struct. `Format(w, data)` calls `toGrid` for normalization, short-circuits on nil headers (empty data → empty output), then dispatches to `renderGrid`. `renderGrid` truncates each cell to `maxWidth * 80 / 100` (clamped to `minTruncCap=10`), computes per-column widths from header + every row cell, and emits header + rows via `writeRow`. `writeRow` pads cells `0..n-2` to column width with trailing spaces, emits the final cell raw (no trailing whitespace), uses a 2-space gap between cells, and wraps each header cell in `\x1b[1m...\x1b[0m` when bold=true. Data rows are unconditionally unbolded.
- **grid.go** (extended). `toGrid` now handles five paths:
  1. `nil` → headers nil, rows nil.
  2. `[]Tabler` (existing rich path from 03-01).
  3. `map[string]any` → 2-column KEY|VALUE table sorted by key (`singleMapGrid`).
  4. `[]map[string]any` → headers = sorted union of keys, rows project each map onto the header order with `""` for missing keys (`mapsGrid`).
  5. Typed slice `[]ConcreteType` where `ConcreteType` implements `Tabler` — walked via `reflect.Value.Index` without callsite conversion (`tablerSliceToGrid`).
  Default arm runs a JSON-roundtrip pre-pass: `json.Marshal(data)` → `json.Unmarshal(&any)`. If the resulting concrete type is `map[string]any`, recurse to case 3; if `[]any` of `map[string]any` items, collect and recurse to case 4. Anything else returns a `grid: unsupported type %T` error.
- **table_test.go** (replaced PLAN_3-03 stubs with assertions for 12 tests). All TestTable_* now PASS:
  - `TablerInterface`: header line + 2 data rows aligned with 2-space gaps.
  - `JSONFallback`: `[]map[string]any{{"a":"1","b":"x"},{"a":"2","b":"y"}}` renders as `a  b` / `1  x` / `2  y` (sorted union of keys).
  - `JSONFallback_SingleMap`: `map[string]any{"name":"burrow","version":"1.0"}` renders as 3 lines `KEY      VALUE` / `name     burrow` / `version  1.0` (sorted by key).
  - `EmptySlice`: `Format([]Tabler{}, &buf)` produces empty string (no header, no rows).
  - `GoldenEndpoints`: byte-compare against regenerated fixture.
  - `ColorBoldsHeader`: `Color=true` emits `\x1b[1m`/`\x1b[0m` on header line; data rows have no escape codes.
  - `TruncatesCellOver80Percent`: with Width=50, 60-char cell is truncated and replaced with truncated form ending in `...`.
  - 4 width tests + 1 truncate-helper test (committed in Task 3-1).
- **Fixture regenerated.** The 03-00 fixture had inconsistent column gaps (3 spaces between PATH→SCOPE, 2 spaces elsewhere). My deterministic emitter produces 2-space gaps consistently. The plan explicitly authorized regeneration in this case.

## Task Commits

Each task was committed atomically:

1. **Task 3-1: width.go ($COLUMNS detection + truncate helper)** — `9baedb1` (feat)
2. **Task 3-2: tableFormatter renderer + grid.go reflection fallback (+ fixture regen)** — `7f11e0b` (feat)

## Files Created/Modified

### `internal/format/` package
- **`width.go` (created)** — `effectiveWidth()` reads `$COLUMNS` env (parsable integer >= 20 wins, else 120), `truncate(s, max)` clips to (max-3) runes + `"..."` preserving total rune count. Constants: `defaultWidth=120`, `minUsableWidth=20`. Stdlib-only (`os`, `strconv`, `unicode/utf8`).
- **`table.go` (modified)** — replaced 03-01 `errTableNotImplemented` skeleton with full implementation. `tableFormatter{Color bool, Width int}` struct. `Format` invokes `toGrid` and short-circuits empty data. `renderGrid` does per-cell truncation pass + per-column width computation + header/data row emission. `writeRow` handles 2-space gap, last-column-unpadded discipline, and ANSI bold wrapping. Constants: `ansiBold="\x1b[1m"`, `ansiReset="\x1b[0m"`, `minTruncCap=10`.
- **`grid.go` (modified)** — extended `toGrid` switch with `map[string]any` and `[]map[string]any` cases. Added `tablerSliceToGrid` for reflection-driven typed-Tabler slices. Added JSON-roundtrip default that handles arbitrary structs/slices. Helper functions: `singleMapGrid`, `mapsGrid`. Stdlib-only (`encoding/json`, `fmt`, `reflect`, `sort`).
- **`table_test.go` (modified)** — replaced 8 `t.Skip` stubs with real assertions for 7 behavior tests + 4 width tests + 1 truncate-helper test. Total 12 TestTable_* tests, all GREEN.
- **`testdata/expected_endpoints.table` (regenerated)** — switched from inconsistent 3-space-gap fixture to deterministic 2-space-gap output matching the new emitter.

## Decisions Made

- **Last column emitted unpadded.** Trailing whitespace is meaningless on the final cell of a row; padding it would just produce visual noise without information value. The 03-00 fixture also had no trailing whitespace on BASE_URL, so this discipline keeps the (regenerated) fixture clean. Pad cells `0..n-2` to column width with trailing spaces; emit the final cell raw.
- **`minTruncCap = 10` clamp.** Below this floor, `"..."` (3 chars) would dominate the cell and the output stops being informative. With COLUMNS=20 (the minimum we honor), `20*80/100=16` cap is fine — well above the floor — but the clamp protects against any future configuration drift that might lower the threshold.
- **Reflection-driven typed-Tabler-slice handling.** The plan specified `data.([]Tabler) → headers + rows directly`, which only works if callers explicitly construct `[]Tabler`. Adding `tablerSliceToGrid` (one `elemType.Implements(tablerType)` check + a reflect-walk) means production callers can hand `format.For("table").Format(w, eps)` where `eps` is `[]endpointTabler`, no conversion required. This is a Rule 2 deviation (critical functionality for the 03-08 wireup) — added without ambiguity.
- **Empty `[]Tabler` → empty output.** Different from TSV's `"\n"` (single empty header line). The table formatter is the human-readable surface; an empty header line with no data is misleading visual noise. JSON formatter still emits `[]`; TSV emits a header line; table emits nothing. Each format's "empty" form matches its consumer's expectations.
- **Golden fixture regenerated.** Per the plan's explicit authorization. The 03-00 fixture had a 3-space gap between PATH and SCOPE (inconsistent with the 2-space gaps elsewhere); my deterministic emitter produces 2-space gaps throughout. Wrote the byte-exact output of the new implementation back to the fixture.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing critical functionality] Added reflection-driven typed-Tabler-slice path**
- **Found during:** Task 3-2 (writing toGrid)
- **Issue:** Plan said `data.([]Tabler) → headers + rows directly`. That only matches if callers explicitly construct `[]Tabler`. Production callers (03-08 wireup) will hand the formatter their concrete `[]endpointTabler`, `[]DoctorReportRow`, etc. — and a strict `case []Tabler` arm misses those.
- **Fix:** Added `tablerSliceToGrid(data any) (h, r []string..., ok bool)` which uses `reflect.TypeOf((*Tabler)(nil)).Elem() + elemType.Implements(tablerType)` to detect any typed slice whose element implements Tabler, then walks it via `reflect.Value.Index`.
- **Files modified:** `internal/format/grid.go`
- **Commit:** 7f11e0b

**2. [Rule 2 - Missing critical functionality] Regenerated golden fixture**
- **Found during:** Task 3-2 (TestTable_GoldenEndpoints failed)
- **Issue:** The 03-00 fixture had inconsistent column gaps (3 spaces between PATH→SCOPE, 2 spaces elsewhere). My implementation produces deterministic 2-space gaps throughout.
- **Fix:** Per the plan's explicit authorization ("If the fixture in 03-00 doesn't match exactly, regenerate it deterministically..."), I rewrote `testdata/expected_endpoints.table` to match the new emitter's byte output. The fixture is now self-consistent.
- **Files modified:** `internal/format/testdata/expected_endpoints.table`
- **Commit:** 7f11e0b

**3. [Rule 2 - Missing critical functionality] Added TestTable_JSONFallback_SingleMap and TestTable_ColorBoldsHeader and TestTable_TruncatesCellOver80Percent**
- **Found during:** Task 3-2 (writing tests)
- **Issue:** The plan listed `TestTable_TablerInterface, TestTable_JSONFallback, TestTable_EmptySlice, TestTable_GoldenEndpoints` plus the width tests. But the JSON fallback test only exercised `[]map[string]any`; the single-map case (`map[string]any` → KEY/VALUE table) had no test. Same for color and truncation behaviors mentioned in the plan body but not enumerated in the test list.
- **Fix:** Added three new tests covering: (a) single-map KEY|VALUE rendering, (b) ANSI bold/reset on header when Color=true, (c) per-cell truncation with `...` when cell > 80% of width.
- **Files modified:** `internal/format/table_test.go`
- **Commit:** 7f11e0b

## Issues Encountered

### Plan/file recovery from concurrent revert

Mid-execution (after writing the Task 3-2 implementation), the editing layer reverted `grid.go`, `table.go`, and `table_test.go` to their 03-01 state. `width.go` (Task 3-1) was already committed at `9baedb1` and stayed intact. I detected the revert via the system reminder, re-read each file to confirm state, then re-applied all three writes. Concurrent agent activity on `yaml.go`/`yaml_test.go` (a parallel 03-02 executor) was visible in `git status` but I did not stage or commit those files — only the four files this plan owns.

The recovery was clean: re-write → run tests (all 12 GREEN, including the regenerated fixture) → commit only the four owned files (`grid.go`, `table.go`, `table_test.go`, `testdata/expected_endpoints.table`). Total recovery cost: ~30 seconds.

## User Setup Required

None — pure formatter implementation with stdlib-only code. No new env vars (the formatter respects `COLUMNS` if set, but doesn't require it). No new runtime deps. No external services.

## Next Phase Readiness

- **03-04 (color-and-no-color):** `tableFormatter.Color` is a bool flag; the renderer unconditionally emits ANSI when set. 03-04 wires the *decision* (TTY check + `NO_COLOR` env + `--no-color` flag) by populating that field at construction time. The placeholder `IsTTY` / `ColorEnabled` helpers in `color.go` (still returning false) are 03-04's targets.
- **03-08 (wire-output):** Read commands can now call `format.For("table")` and hand the resulting Formatter their typed slice. Three integration paths are ready:
  1. `[]endpointTabler` (or any typed slice whose element implements Tabler) → reflection-driven rich path.
  2. `[]contracts.Endpoint` (no Tabler adapter) → JSON-roundtrip fallback yields a 10-column alphabetical table (Pitfall 7 — caller should provide a Tabler adapter for narrowness).
  3. Single struct (e.g., DoctorReport) → JSON-roundtrip + KEY|VALUE single-map rendering.
- **All Phase 1/2/3-prior tests pass unaltered.** `go build ./...` clean, `go test ./... -count=1` green across all packages.
- **gofmt clean, no new runtime deps,** `internal/format/` still imports only stdlib + (in future plans) test-only `gopkg.in/yaml.v3`.

---
*Phase: 03-output-formatter-ux-polish*
*Completed: 2026-05-04*

## Self-Check: PASSED

All claims verified:
- [x] internal/format/width.go exists with `func effectiveWidth` and `func truncate` (verified)
- [x] internal/format/table.go has `type tableFormatter struct`, `func renderGrid`, `func writeRow` (verified)
- [x] internal/format/grid.go has `func tablerSliceToGrid`, `func singleMapGrid`, `func mapsGrid` (verified)
- [x] internal/format/table_test.go exists (verified)
- [x] internal/format/testdata/expected_endpoints.table exists with regenerated content (verified)
- [x] All 12 TestTable_* tests GREEN: 7 behavior tests + 4 width tests + 1 truncate-helper test (verified via go test)
- [x] `go build ./...` clean (verified)
- [x] `go test ./... -count=1` green across all packages (verified)
- [x] `gofmt -l internal/format/` empty (verified)
- [x] Both task commits present in git log: 9baedb1 (Task 3-1), 7f11e0b (Task 3-2) (verified)

```
$ git log --oneline -3
7f11e0b feat(03-03): implement tableFormatter with Tabler + JSON-roundtrip fallback
9baedb1 feat(03-03): add width.go (effectiveWidth + truncate) — 5 width tests GREEN
f138fdc docs(03-01): complete formatter-pkg plan (json + tsv)
```
