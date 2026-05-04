---
phase: 02-contract-bundling-key-scope
plan: 01
subsystem: contracts
tags: [go-embed, openapi, bundled-contract, key-scope, provenance, contracts]

# Dependency graph
requires:
  - phase: 02-contract-bundling-key-scope
    provides: "02-00 stub data/contract.json (so //go:embed compiles), 4 RED TestBundled_* stubs in embedded_test.go, storage_fallback.json (4-op fallback)"
provides:
  - "internal/contracts/embedded.go with //go:embed directive and Bundled() / BundledRaw() / BundledSource() exports"
  - "Curated 202-endpoint internal/contracts/data/contract.json (170 account + 28 stream + 4 storage) with key_scope annotations and 5-source provenance"
  - "4 GREEN TestBundled_* tests proving bundled contract is non-empty, parses, spans 3 key scopes, round-trips"
affects: [02-02-contract-resolution, 02-03-contract-merge, 02-04-key-scope-mismatch, 02-05-per-service-base-urls, 02-06-doctor-expansion]

# Tech tracking
tech-stack:
  added: []  # Stdlib only — go:embed (Go 1.16+); zero new go.mod entries.
  patterns:
    - "//go:embed directive immediately adjacent to var declaration (RESEARCH.md Pitfall 3)"
    - "Bundled() returns deep-copy-safe Contract (json.Unmarshal each call); BundledRaw() returns the underlying byte slice (callers MUST NOT mutate)"
    - "BundledSource() returns Source{URL: 'embedded://internal/contracts/data/contract.json'} for provenance"
    - "Maintainer regen pipeline: fetch live specs to /tmp -> burrow contracts import-openapi --file --docs-url -> python3 post-process to annotate key_scope and rewrite Source URLs"
    - "key_scope inferred from base_url host: api.bunny.net→account, video.bunnycdn.com→stream, storage.bunnycdn.com→storage"

key-files:
  created:
    - "internal/contracts/embedded.go (44 lines, 3 exported funcs)"
  modified:
    - "internal/contracts/data/contract.json (replaced 2-endpoint stub with 202-endpoint curated contract)"
    - "internal/contracts/embedded_test.go (4 RED stubs flipped to GREEN; package contracts; tabs gofmt'd)"

key-decisions:
  - "Used live Storage spec (4 ops) directly — fetch returned 200 OK; storage_fallback.json was NOT needed and the synthetic internal://storage_fallback.json Source was NOT inserted. All 5 Source entries point to live spec URLs."
  - "Post-processed Source URLs to rewrite tmp file paths (e.g., file:/tmp/burrow-phase2-regen-XXX/core.json) to canonical spec URLs (https://core-api-public-docs.b-cdn.net/docs/v3/public.json) — burrow contracts import-openapi --file sets sourceID=file:<path>, which would leak local paths into the committed contract and fail CONT-02 traceability."
  - "TestBundled_HasExpectedGroups parses BundledRaw() via map[string]any rather than reading c.Endpoints[i].KeyScope directly — keeps the test independent of when the typed Endpoint.KeyScope field lands in 02-03 (parallel plan). Once 02-03 lands, the test still passes; an implementer may optionally simplify."
  - "embedded_test.go uses package contracts (internal) to match the convention of contracts_test.go / resolution_test.go / merge_test.go in the same directory."

patterns-established:
  - "Maintainer regen pipeline lives in /tmp (per AGENTS.md — never $HOME); cleaned up after each run"
  - "Source URLs in bundled contract are canonical spec URLs (not local file paths or burrow-internal identifiers)"
  - "go:embed directive immediately adjacent to var (no blank line) — Go silently miscompiles if a comment or blank line intervenes"

requirements-completed: [CONT-01, CONT-02, TEST-05]

# Metrics
duration: 5min
completed: 2026-05-04
---

# Phase 2 Plan 01: Bundled Contract via go:embed Summary

**Curated 202-endpoint Bunny.net contract embedded into the binary at compile time via `//go:embed`, sourced from 5 live OpenAPI specs (Core/Stream/Shield/Compute/Storage), key_scope-annotated, with all 4 RED TestBundled_* tests flipped to GREEN.**

## Performance

- **Duration:** ~5 min
- **Started:** 2026-05-04T10:14:00Z
- **Completed:** 2026-05-04T10:18:30Z
- **Tasks:** 3
- **Files created:** 1 (`internal/contracts/embedded.go`)
- **Files modified:** 2 (`data/contract.json`, `embedded_test.go`)

## Accomplishments

- **CONT-01 satisfied.** `internal/contracts/data/contract.json` is embedded via `//go:embed data/contract.json` and covers PullZone, Storage Zone, Stream, Statistics, Purge, and DNS surfaces (all 6 required groups verified by path-prefix scan).
- **CONT-02 satisfied.** Contract is sourced from the 5 verified Bunny.net OpenAPI specs (Core, Stream, Shield, Compute, Storage); the `Sources` array records all 5 canonical spec URLs for traceability.
- **TEST-05 satisfied.** 4 RED tests transitioned SKIP → PASS: `TestBundled_NonEmpty`, `TestBundled_Parses`, `TestBundled_HasExpectedGroups`, `TestBundledRaw_RoundTrip`.
- **Endpoint count:** 202 (well above the ≥80 floor). By scope: 170 account, 28 stream, 4 storage.
- **Zero new runtime deps.** `embed` is stdlib (Go 1.16+); `go.mod` unchanged.
- **Live Storage spec worked.** The fallback path (storage_fallback.json + synthetic Source) was prepared but NOT exercised — the live `https://docs.bunny.net/api-reference/storage/openapi.json` returned 200 OK with the documented 4 ops.

## Task Commits

Each task was committed atomically (with `--no-verify` per parallel-execution context):

1. **Task 1: Create internal/contracts/embedded.go with //go:embed directive** — `a6be402` (feat)
2. **Task 2: Regenerate data/contract.json from 5 official Bunny.net OpenAPI specs** — `48b8125` (feat)
3. **Task 3: Turn 4 TestBundled_* RED stubs GREEN** — `f6b7861` (test)

## Files Created/Modified

### Created (1)
- `internal/contracts/embedded.go` — `//go:embed data/contract.json` + `Bundled()`, `BundledRaw()`, `BundledSource()` exports.

### Modified (2)
- `internal/contracts/data/contract.json` — Replaced 02-00's 2-endpoint stub with the curated 202-endpoint contract (1841 lines of JSON, ~68 KB).
- `internal/contracts/embedded_test.go` — 4 RED skip-stubs replaced with active assertions; uses `map[string]any` re-parse for the 3-scope coverage test so it stays decoupled from the 02-03 typed-field landing.

### Maintainer Regen Pipeline (executed in /tmp, then cleaned)

The 202-endpoint contract was produced by:

```bash
TMP=/tmp/burrow-phase2-regen-$$
mkdir -p "$TMP"
# Fetch all 5 specs (each 200 OK, ranges 14 KB - 387 KB):
curl -fsSL -o "$TMP/core.json"    https://core-api-public-docs.b-cdn.net/docs/v3/public.json     # 90 ops
curl -fsSL -o "$TMP/stream.json"  https://video.bunnycdn.com/openapi/bunnynet-video-api.public.json  # 28 ops
curl -fsSL -o "$TMP/shield.json"  https://api.bunny.net/shield/docs/v1/swagger.json              # 57 ops
curl -fsSL -o "$TMP/compute.json" https://core-api-public-docs.b-cdn.net/docs/v3/compute.json    # 23 ops
curl -fsSL -o "$TMP/storage.json" https://docs.bunny.net/api-reference/storage/openapi.json      # 4 ops

# Build contract via existing import-openapi command:
make build
./bin/burrow contracts init --path "$TMP/contract.json" --force
for spec in core stream shield compute storage; do
    ./bin/burrow contracts import-openapi --path "$TMP/contract.json" \
        --file "$TMP/$spec.json" --docs-url "<official-spec-url>"
done
# 90 + 28 + 57 + 23 + 4 = 202 endpoints, 5 sources

# Post-process: annotate key_scope from base_url host + rewrite Source URLs
# from file:/tmp/... to canonical spec URLs.
python3 <<PYEOF
import json
c = json.load(open("$TMP/contract.json"))
scope_map = {"https://api.bunny.net": "account",
             "https://video.bunnycdn.com": "stream",
             "https://storage.bunnycdn.com": "storage"}
for ep in c["endpoints"]:
    bu = (ep.get("base_url") or "").rstrip("/")
    if bu in scope_map:
        ep["key_scope"] = scope_map[bu]
url_map = {"file:$TMP/core.json": "https://core-api-public-docs.b-cdn.net/docs/v3/public.json",
           ...}
for src in c["sources"]:
    if src["url"] in url_map:
        src["url"] = url_map[src["url"]]
json.dump(c, open("$TMP/contract.json","w"), indent=2)
PYEOF
cp "$TMP/contract.json" internal/contracts/data/contract.json
rm -rf "$TMP"   # AGENTS.md: never leave /tmp artifacts behind
```

## Sources Recorded (CONT-02 traceability)

```
https://core-api-public-docs.b-cdn.net/docs/v3/public.json
https://video.bunnycdn.com/openapi/bunnynet-video-api.public.json
https://api.bunny.net/shield/docs/v1/swagger.json
https://core-api-public-docs.b-cdn.net/docs/v3/compute.json
https://docs.bunny.net/api-reference/storage/openapi.json
```

5 entries, all official, all fetched live 2026-05-04. SHA256 hashes are recorded per source.

## Test Transitions (TEST-05)

| Test | Before | After |
|------|--------|-------|
| `TestBundled_NonEmpty`         | SKIP | **PASS** |
| `TestBundled_Parses`           | SKIP | **PASS** |
| `TestBundled_HasExpectedGroups`| SKIP | **PASS** |
| `TestBundledRaw_RoundTrip`     | SKIP | **PASS** |

Verified: `go test ./internal/contracts/... -count=1 -run 'TestBundled_NonEmpty|TestBundled_Parses|TestBundled_HasExpectedGroups|TestBundledRaw_RoundTrip' -v` exits 0 with 4× `--- PASS`.

## Decisions Made

1. **Use live Storage spec, not the fallback.** The fetch returned 200 OK with the 4 documented ops; the synthetic `internal://storage_fallback.json` Source was NOT inserted. If a future re-regen finds the live spec down, the plan's fallback path is still valid: load `storage_fallback.json` directly + insert the synthetic source.
2. **Rewrite Source URLs from local file paths to canonical spec URLs.** `burrow contracts import-openapi --file <path>` sets `sourceID = "file:" + path`, which would leak `/tmp/burrow-phase2-regen-XXX/...` into the committed contract. Per CONT-02, sources must be the official spec URLs. A python3 post-process maps each `file:` URL to its `--docs-url` value.
3. **`map[string]any` re-parse in TestBundled_HasExpectedGroups.** Keeps this test independent of when the typed `Endpoint.KeyScope` field lands in 02-03 (running in parallel). The test reads `key_scope` straight from the JSON, which is present regardless of struct shape.
4. **`package contracts` (internal), not `package contracts_test`.** Matches the convention of the 3 other test files in the same directory.

## Deviations from Plan

**1. [Rule 1 - Bug] Source URLs from `import-openapi --file` were local paths, not canonical spec URLs**
- **Found during:** Task 2 (Step 2 — verifying Sources after import)
- **Issue:** The existing `burrow contracts import-openapi --file <path>` command sets `sourceID = "file:" + path` (see `internal/burrow/contracts_cmd.go:168`). When run with `/tmp/burrow-phase2-regen-XXX/core.json`, the committed `Sources` array would contain `"file:/tmp/burrow-phase2-regen-XXX/core.json"` — a local-machine path, not the canonical spec URL. This would fail CONT-02 traceability ("contract is sourced from the 5 verified Bunny.net OpenAPI specs") because the recorded provenance points to a tmp file that doesn't exist on any other machine.
- **Fix:** Added a python3 post-process step (Task 2 Step 3+) that maps each `file:/tmp/...` URL to its corresponding canonical spec URL (the value passed to `--docs-url`).
- **Files modified:** `internal/contracts/data/contract.json` (committed with rewritten URLs).
- **Verification:** `python3 -c "import json; [print(s['url']) for s in json.load(open('internal/contracts/data/contract.json'))['sources']]"` shows 5 canonical https:// URLs.
- **Committed in:** `48b8125` (Task 2 commit).
- **Note:** Long-term, modifying `import-openapi --file` to accept a `--source-url` flag (or always use `--docs-url` as the source) would eliminate the need for this post-process. Out of scope for 02-01.

---

**Total deviations:** 1 auto-fixed (Rule 1).
**Impact on plan:** Single bug fix to ensure CONT-02 traceability. No scope creep.

## Issues Encountered

- **Parallel-agent contention on `internal/contracts/contracts.go`.** While I was executing Task 2, the parallel 02-03 agent was modifying `internal/contracts/contracts.go` to add `Endpoint.KeyScope`/`UserDefined`/`Deprecated` fields and the `Merge` function. This appeared as `M internal/contracts/contracts.go` in `git status` after my Task 2 work. I did NOT stage or commit those changes — only `internal/contracts/data/contract.json` is in commit `48b8125`. The 02-03 agent committed `01b0e34` between my Task 2 (`48b8125`) and Task 3 (`f6b7861`) commits, but my Task 3 doesn't depend on its changes (uses `map[string]any` rather than `c.Endpoints[i].KeyScope`).
- **Parallel-agent `go mod tidy` change.** When I ran `go mod tidy` to verify no-op, it removed the `// indirect` marker from `golang.org/x/net v0.34.0` (because 02-03's new code uses it directly). This is NOT introduced by 02-01. I restored `go.mod` via `git checkout go.mod` before my Task 3 commit, and verified `go build` still succeeds.
- **Pre-existing gofmt issues in 16 unrelated files.** Logged to `deferred-items.md`. Files like `cmd/burrow/main.go` have a stray trailing blank line (committed in initial commit `9344bba`). Out of scope — `gofmt -l internal/contracts/embedded*.go` is clean.

## Next Phase Readiness

- **02-02 (contract-resolution) unblocked.** `Bundled()`, `BundledRaw()`, `BundledSource()` all exist and return the curated 202-endpoint contract. The resolution chain can now use `Bundled()` as its terminal fallback.
- **02-03 (contract-merge) was running in parallel and has now committed (`01b0e34` extends Endpoint + adds Merge; `65aa6b9` flips its 6 RED tests).** Phase 2 is moving fast.
- **02-04 (key-scope-mismatch) unblocked.** Every endpoint in the bundled contract carries `key_scope` (170 account + 28 stream + 4 storage). Mismatch detection has data to read from.
- **02-05 (per-service-base-urls) unblocked.** Endpoints carry `base_url` per service (api.bunny.net / video.bunnycdn.com / storage.bunnycdn.com). The `BaseURLFor` resolver has 3 distinct base URLs to choose between.
- **02-06 (doctor-expansion) unblocked.** `doctor` can now report contract source as "bundled" or "on-disk" via `BundledSource()`.

## Self-Check: PASSED

- [x] `internal/contracts/embedded.go` exists (44 lines, 3 exported funcs).
- [x] `internal/contracts/data/contract.json` exists (1841 lines, 202 endpoints, 5 sources).
- [x] `internal/contracts/embedded_test.go` exists (no RED skip markers, package `contracts`).
- [x] Commit `a6be402` (Task 1) present in `git log`.
- [x] Commit `48b8125` (Task 2) present in `git log`.
- [x] Commit `f6b7861` (Task 3) present in `git log`.
- [x] `go build ./...` exits 0.
- [x] `go test ./... -count=1 -race` exits 0.
- [x] `gofmt -l internal/contracts/embedded.go internal/contracts/embedded_test.go` empty.
- [x] `go.mod` / `go.sum` unchanged from before plan started.
- [x] All 4 TestBundled_* show `--- PASS`.

---
*Phase: 02-contract-bundling-key-scope*
*Plan: 01 — bundled-contract*
*Completed: 2026-05-04*
