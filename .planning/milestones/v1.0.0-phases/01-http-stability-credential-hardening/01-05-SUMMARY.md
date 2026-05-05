---
phase: 01-http-stability-credential-hardening
plan: 05
subsystem: api
tags: [html-parser, x-net-html, ssr, shape-hash, sha256, regex-fallback, tokenizer]

requires:
  - phase: 01-http-stability-credential-hardening
    provides: "RED tests + 4 HTML fixtures (wellformed, missing_ssr, malformed, shape_changed) from 01-00"
provides:
  - "golang.org/x/net v0.34.0 runtime dependency (sole authorized addition per STAB-04)"
  - "internal/readme/ssr.go: x/net/html tokenizer-based SSR walker primary + legacy regex fallback"
  - "internal/readme/ssr.go: ExtractRawProps exported wrapper for 01-06 contracts shape-check wireup"
  - "internal/readme/shape.go: ShapeHash, CheckShape, ExpectedShapeHash with baked baseline"
  - "Baked expectedShapeHash = 8cd1a0ba36f5f29ed7795b68961bc15e4ad9150d9e5b14e8e4bdcd4f3bc8822d (5 top-level keys)"
affects: [01-06-credential-warnings, 01-07-auth-doctor-warnings]

tech-stack:
  added:
    - "golang.org/x/net v0.34.0 (html sub-package — first runtime dep beyond stdlib, authorized by STAB-04; pinned to v0.34.0 — highest version still compatible with Go 1.21)"
  patterns:
    - "Walker-first / regex-fallback dispatcher for HTML extraction (extractDataInitialProps tries html.NewTokenizer walker, falls back to legacy string-search on walker error, returns walker's clearer error on total failure)"
    - "SHA-256 over alphabetically-sorted top-level key names (NULL-byte separated) for shape-hash — stable across content changes, sensitive to add/remove of keys"
    - "Baked-baseline-from-fixture protocol: const placeholder triggers test-fails-once; captured hash copied into const for subsequent passes"
    - "stdlib html aliased as stdhtml when importing golang.org/x/net/html to avoid identifier collision"
    - "Defensive html.UnescapeString applied to extracted attribute (idempotent on already-decoded text, per RESEARCH Pitfall 6)"
    - "tokenizer attribute byte slices copied via string(v) before retention (per RESEARCH Pitfall 2 — attribute slices are reused)"

key-files:
  created:
    - internal/readme/shape.go
  modified:
    - go.mod
    - go.sum
    - internal/readme/ssr.go

key-decisions:
  - "Pinned golang.org/x/net to v0.34.0 (not @latest = v0.53.0): v0.34.0 is the highest x/net release whose go.mod retains 'go 1.18' compat; v0.35.0+ require Go 1.23+ and v0.51.0+ require Go 1.25+, both of which would force a bump of the project's 'go 1.21' directive. Plan tolerates 'anything >= v0.20.0'; v0.34.0 fits the constraint."
  - "Walker is primary, regex is fallback (not vice versa): tokenizer handles entity decoding, attribute order, quote variants, CDATA, and comments correctly out of the box; regex stays as a safety net for documents the tokenizer rejects mid-stream (e.g. unterminated tags before the script tag)."
  - "On total extractor failure, return walker error (not regex error) — clearer diagnostic; regex tends to emit 'unterminated data attr' which is less useful than 'ssr-props script tag not found'."
  - "ExtractRawProps exported here (not deferred to 01-06): plan-checker Issue #4 moved the helper to this plan because ssr.go is the rightful owner; 01-06 will only consume it."
  - "Used stdlib html.UnescapeString defensively even though x/net/html.TagAttr already returns decoded values (per RESEARCH Pitfall 6 — idempotent on decoded text, costs nothing, protects against future tokenizer behavior changes)."

patterns-established:
  - "Walker-first + regex-fallback HTML extraction dispatcher (any future scrape pkg can copy the pattern)"
  - "Top-level-keys SHA-256 shape hash: stable to content drift, sensitive to structural drift; warn-and-continue on mismatch"
  - "Baked-baseline-from-fixture via test-fails-once protocol (TestX_BakedHashMatchesFixture pattern)"

requirements-completed: [STAB-04, TEST-06]

duration: 4min
completed: 2026-05-03
---

# Phase 01 Plan 05: HTML Walker + Shape Hash Summary

**SSR extractor upgraded from string-search to golang.org/x/net/html tokenizer walker with regex fallback; SHA-256 shape-hash detector emits warning when Bunny SSR top-level key set diverges from baseline.**

## Performance

- **Duration:** 4 min
- **Started:** 2026-05-03T19:45:12Z
- **Completed:** 2026-05-03T19:49:58Z
- **Tasks:** 3
- **Files created:** 1
- **Files modified:** 3

## Accomplishments

- Pinned golang.org/x/net v0.34.0 — sole authorized new runtime dep per STAB-04, retains Go 1.21 compatibility (v0.35.0+ require Go 1.23+).
- Replaced brittle `strings.Index`-based SSR extractor with `html.NewTokenizer` walker that handles entity decoding, attribute order, and quote variants natively; preserved the legacy string-search code as `extractDataInitialPropsRegex` fallback.
- Exported `ExtractRawProps` so 01-06 can run `CheckShape` on raw SSR JSON without re-marshalling `HubProps`.
- Added `internal/readme/shape.go` with `ShapeHash`/`CheckShape`/`ExpectedShapeHash`. Baseline baked via test-fails-once protocol: `8cd1a0ba36f5f29ed7795b68961bc15e4ad9150d9e5b14e8e4bdcd4f3bc8822d` (5 top-level keys: apiDefinitions, document, oasPublicUrl, reqUrl, sidebar).
- All 8 readme tests turned GREEN: `TestSSR_WellFormed`, `TestSSR_RegexFallback`, `TestSSR_MissingTag`, `TestSSR_MalformedHTML`, `TestSSR_ShapeChangeWarning`, `TestShapeHash_StableAcrossContent`, `TestShapeHash_DetectsKeyAddRemove`, `TestShapeHash_BakedHashMatchesFixture`.
- Full-project `go test ./...` passes; no other package regressed.

## Task Commits

Each task was committed atomically:

1. **Task 1: Add golang.org/x/net v0.34.0 to go.mod** — `1880487` (chore)
2. **Task 2: Rewrite SSR extractor with x/net/html walker + regex fallback** — `5e7cf23` (feat)
3. **Task 3: Add ShapeHash/CheckShape/ExpectedShapeHash with baked baseline** — `40463b6` (feat)

## Files Created/Modified

### Created

- `internal/readme/shape.go` — ShapeHash (SHA-256 over sorted top-level key set), CheckShape (compares against baked baseline), ExpectedShapeHash (returns baked const). 60 lines.

### Modified

- `go.mod` — Added `require golang.org/x/net v0.34.0 // indirect`. (Direct/indirect distinction is automatic — `go mod tidy` post-01-06 wireup will likely flip it to direct.)
- `go.sum` — Two entries for golang.org/x/net v0.34.0 (h1 hash + go.mod hash). No transitive deps required because the html sub-package only imports stdlib paths.
- `internal/readme/ssr.go` — Renamed `extractDataInitialProps` → `extractDataInitialPropsRegex`; added `extractDataInitialPropsHTML` (tokenizer walker); added `extractDataInitialProps` dispatcher (walker first, regex fallback); added exported `ExtractRawProps` wrapper. Aliased stdlib `html` as `stdhtml` to avoid collision with `golang.org/x/net/html`. Added imports for `bytes`, `io`, and `golang.org/x/net/html`. Public `ParseInitialProps` signature preserved.

## Decisions Made

- **golang.org/x/net pinned at v0.34.0, not @latest** — v0.53.0 (latest) requires Go 1.25, which would force bumping the project's go directive from 1.21. v0.34.0 is the highest x/net release that retains `go 1.18` in its own go.mod, satisfying the project's Go 1.21+ floor without coercing an upgrade. Plan acceptance criterion was "anything >= v0.20.0"; v0.34.0 fits.
- **Walker is primary, regex is fallback** — tokenizer handles entity decoding, attribute order, quote variants, CDATA, and comments correctly out of the box. Regex stays as the safety net for documents that fail the tokenizer mid-stream (e.g. unterminated tags before reaching the script tag, which is exactly what `malformed.html` exercises).
- **Walker error returned on total dispatcher failure** — clearer diagnostic than the regex's "unterminated data attr"; regex's error tends to leak implementation detail.
- **ExtractRawProps exported here, not deferred to 01-06** — plan-checker Issue #4 (and the plan's Task 2 step 5) moved the helper to this plan because `ssr.go` is the rightful owner; 01-06 will only consume it.
- **stdhtml.UnescapeString applied defensively** — `golang.org/x/net/html.TagAttr` already decodes entities, but the call is idempotent on already-decoded text and costs nothing (per RESEARCH Pitfall 6). Protects against future tokenizer behavior changes.
- **NULL-byte separator between sorted keys in ShapeHash** — `key1\x00key2\x00...` rather than concatenation prevents `["ab","c"]` and `["a","bc"]` from colliding to the same digest. Matches the plan's specified hash construction.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] golang.org/x/net@latest required Go 1.25; pinned to v0.34.0 (Go 1.18+ compat) to preserve project's Go 1.21 directive**

- **Found during:** Task 1 (`go get golang.org/x/net@latest`)
- **Issue:** `go get golang.org/x/net@latest` resolved to v0.53.0 and silently bumped the project's `go` directive in go.mod from `go 1.21` to `go 1.25.0` because v0.53.0's own go.mod declares `go 1.25.0`. This would have broken the project's CLAUDE.md / PROJECT.md invariant of "Go 1.21+ minimum".
- **Investigation:** Probed every x/net version from v0.30.0 → v0.53.0 by reading each version's go.mod from `$GOMODCACHE/cache/download/golang.org/x/net/@v/*.mod`. Found the cliff:
  - v0.30.0 – v0.34.0 → `go 1.18` (compat with 1.21)
  - v0.35.0 – v0.44.0 → `go 1.23.0`
  - v0.45.0 – v0.50.0 → `go 1.24.0`
  - v0.51.0+ → `go 1.25.0`
- **Fix:** Reverted go.mod to `go 1.21`, deleted go.sum, then `go get golang.org/x/net@v0.34.0`. Plan's acceptance criterion permits "anything >= v0.20.0" — v0.34.0 satisfies.
- **Files modified:** go.mod, go.sum
- **Verification:** `grep '^go 1.21' go.mod` returns the original directive; `go build ./...` passes; `go test ./...` passes.
- **Committed in:** `1880487` (Task 1 commit)
- **Implication for future bumps:** When the project floor moves to Go 1.23 or higher, `go get golang.org/x/net@latest` becomes safe again. Until then, leave the dep pinned at v0.34.0 — `go mod tidy` will not auto-upgrade because it respects the floor.

---

**Total deviations:** 1 auto-fixed (1 blocking — environment / dep version)
**Impact on plan:** All deviations preserve plan intent. The version pin is the only viable option without breaking the project's stated Go 1.21+ floor.

## Issues Encountered

- **`go test ./internal/readme/...` cannot run mid-Task-2** — `ssr_test.go` imports symbols (`ShapeHash`, `CheckShape`, `ExpectedShapeHash`) that don't exist until Task 3, so the test build fails at the compile stage between Task 2's commit and Task 3's commit. This is **intentional compile-RED state** inherited from 01-00; verified Task 2's walker independently by replicating the function in a scratch `/tmp` module and running it against all 4 fixtures (wellformed → 536 bytes JSON, missing_ssr → tag-not-found error, malformed → tag-not-found error, shape_changed → 78 bytes JSON; no panics). Task 3's commit then turned all 8 tests green simultaneously.

## Test State After This Plan

| Package | go test result | Reason |
|---------|---------------|--------|
| `./internal/readme/...` | **PASS (8 tests)** | All TEST-06 walker + shape tests green: TestSSR_WellFormed, TestSSR_RegexFallback, TestSSR_MissingTag, TestSSR_MalformedHTML, TestSSR_ShapeChangeWarning, TestShapeHash_StableAcrossContent, TestShapeHash_DetectsKeyAddRemove, TestShapeHash_BakedHashMatchesFixture. |
| `./...` (full project) | **PASS** | bunny, burrow, cli, config, contracts, credentials, httputil, openapi, readme, scrape — all green. No regressions from x/net introduction. |

## Wireup Note for 01-06

01-06 (credential-warnings + contracts shape-check wireup) must call `readme.CheckShape` after `readme.ParseInitialProps` in `internal/burrow/contracts_cmd.go`, using `readme.ExtractRawProps` to get the JSON bytes. On `changed=true`, emit a warning to `App.Err` matching the existing `Warning: ...` prefix convention (see `internal/burrow/commands.go`). Suggested format:

```go
if raw, err := readme.ExtractRawProps(htmlBody); err == nil {
    if changed, got, err := readme.CheckShape(raw); err == nil && changed {
        fmt.Fprintf(a.Err, "Warning: Bunny docs SSR shape changed (got %s, expected %s) — sync may be incomplete\n",
            got, readme.ExpectedShapeHash())
    }
}
```

The shape baseline (`8cd1a0ba36f5f29ed7795b68961bc15e4ad9150d9e5b14e8e4bdcd4f3bc8822d`) is computed from the **synthetic** wellformed.html fixture (per 01-00 deviation #1 — Bunny's live docs are CSR-only). The first real-world `contracts sync` against an SSR-rendered Bunny page will likely WARN; that is expected and prompts a deliberate re-bake from a live capture in a follow-up plan.

## Next Plan Readiness

- 01-06 (credential-warnings) can wire `CheckShape` into `contracts_cmd.go` immediately — `ExtractRawProps` is exported and ready to consume.
- 01-07 (auth-doctor-warnings) is unaffected by this plan but inherits the gofmt-clean state.
- ROADMAP plan-progress for Phase 01 advances from 4/8 → 5/8.

## Self-Check

- `internal/readme/shape.go` exists ✓
- `internal/readme/ssr.go` modified ✓
- `go.mod` contains `golang.org/x/net v0.34.0` ✓
- `go.sum` non-empty ✓
- Commit `1880487` (Task 1) found in `git log` ✓
- Commit `5e7cf23` (Task 2) found in `git log` ✓
- Commit `40463b6` (Task 3) found in `git log` ✓
- `go test ./internal/readme/...` returns `ok` (8 tests pass) ✓
- `go test ./...` returns `ok` for every package ✓
- `gofmt -l internal/readme/` empty ✓
- `go vet ./internal/readme/...` clean ✓
- `go build ./...` exits 0 ✓
- No third-party deps beyond `golang.org/x/net` in go.mod ✓
- `expectedShapeHash` const matches captured hash (no `BAKE_FROM_FIXTURE` placeholder remaining) ✓

## Self-Check: PASSED

---
*Phase: 01-http-stability-credential-hardening*
*Completed: 2026-05-03*
