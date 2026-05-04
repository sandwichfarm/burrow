---
phase: 02-contract-bundling-key-scope
plan: 00
subsystem: testing
tags: [tdd, contracts, embed, key-scope, base-url, doctor, fixtures, red-stubs]

# Dependency graph
requires:
  - phase: 01-http-stability-credential-hardening
    provides: "httputil.NewTransport stack, BoundedRead, mock RoundTripper test pattern, Approach B (t.Skip + godoc-as-active-code) RED stub convention from 01-00"
provides:
  - "Phase 2 RED test contract: 7 JSON fixtures + 19 RED stubs (4+6+6+3) in internal/contracts + 17 RED stubs (3+2+6+6) across internal/bunny + internal/burrow"
  - "internal/contracts/data/contract.json stub so //go:embed in 02-01 succeeds on first compile"
  - "internal/contracts/data/storage_fallback.json with the 4 documented Edge Storage operations"
  - "internal/contracts/testdata/* small fixtures (3-4 endpoints across all key scopes) for fast unit tests"
affects: [02-01-bundled-contract, 02-02-contract-resolution, 02-03-contract-merge, 02-04-key-scope-mismatch, 02-05-per-service-base-urls, 02-06-doctor-expansion]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Approach B (t.Skip + godoc-as-active-code) RED stub convention reused from Phase 1 plan 01-00 — file compiles today; symbol references live inside /* */ block comments and are uncommented when the symbol lands"
    - "JSON testdata under internal/contracts/testdata/ (Go convention: testdata is ignored by 'go build')"
    - "Embedded data under internal/contracts/data/ (separate dir so //go:embed has a clean root)"

key-files:
  created:
    - "internal/contracts/data/contract.json (stub bundled contract — 2 endpoints, account+storage)"
    - "internal/contracts/data/storage_fallback.json (4 Edge Storage ops, all key_scope=storage)"
    - "internal/contracts/testdata/test_contract.json (4 endpoints across account/storage/stream + empty)"
    - "internal/contracts/testdata/contract_with_user_defined.json (1 user_defined entry, TEST-09)"
    - "internal/contracts/testdata/contract_after_sync.json (golden output for sync-merge test)"
    - "internal/contracts/testdata/contract_with_deprecated.json (1 deprecated entry, CONT-04)"
    - "internal/contracts/testdata/openapi_spec_pullzone.json (3-op OpenAPI 3.0 spec for import-openapi tests)"
    - "internal/contracts/embedded_test.go (4 RED stubs: Bundled / BundledRaw)"
    - "internal/contracts/resolution_test.go (6 RED stubs: Resolve precedence + bundled-fallback notice)"
    - "internal/contracts/merge_test.go (6 RED stubs: Merge identity-triple + UpstreamWins/UserDefinedKept/Deprecated)"
    - "internal/bunny/baseurl_test.go (3 RED stubs: BaseURLFor 5-level precedence + scope-gating)"
  modified:
    - "internal/contracts/contracts_test.go (appended 3 RED stubs for Endpoint.KeyScope/UserDefined/Deprecated round-trip)"
    - "internal/burrow/contracts_sync_test.go (appended 2 RED stubs: PreservesUserDefined, DeprecatedMarker)"
    - "internal/burrow/endpoints_cmd_test.go (appended 6 RED stubs: scope-mismatch warn/suppress/empty/no-auth + per-service env routing)"
    - "internal/burrow/doctor_cmd_test.go (appended 6 RED stubs: ContractSource bundled/on-disk + ConnectivityProbes all-up/mixed + ContractValidation pass/fail)"

key-decisions:
  - "Used Approach B (t.Skip + /* godoc */) for ALL Phase 2 RED stubs because every symbol they pin (Bundled, Resolve, Merge, BaseURLFor, MergeOpts, KeyScope, EnvStreamBaseURL, etc.) does not exist yet — Approach A (compile-RED) would block 'go build' and freeze the rest of the plan suite"
  - "storage_fallback.json holds exactly 4 ops (file GET/PUT/DELETE + dir-list GET) per RESEARCH.md correction — earlier CONTEXT mentioned 12 but the documented Edge Storage surface is 4"
  - "test_contract.json deliberately includes one endpoint with empty key_scope (the user_defined POST /custom/local/path) so 02-04's 'no warn on empty scope' branch has a fixture"
  - "contract_after_sync.json and contract_with_user_defined.json are intentionally identical — the merge contract is 'user-defined entries pass through verbatim', so post-sync == pre-sync for the user-defined identity"
  - "doctor_cmd_test.go new tests assert presence of host/keyword strings rather than exact phrasing — implementer in 02-06 picks the 'Contract source: bundled' vs 'Contract: bundled (X)' wording"

patterns-established:
  - "RED-stub naming: TestXxx_Behavior with comment '// RED — turns GREEN in 02-NN (slug)' — slug matches phase plan name for traceability"
  - "JSON fixtures use snake_case keys (key_scope, user_defined, deprecated, deprecated_reason) — match the Endpoint struct json tags landing in 02-03; today they are silently ignored by json.Unmarshal into the existing struct"
  - "scope-mismatch warning string contract: 'Warning: this endpoint requires a <scope> ... --ignore-scope to suppress this warning' (substring assertions, not exact match) — gives 02-04 implementer wording flexibility while pinning the contract"

requirements-completed: [TEST-05, TEST-09]

# Metrics
duration: 6min
completed: 2026-05-04
---

# Phase 2 Plan 0: Test Scaffolding + Bundled Contract Stubs Summary

**14 new files (7 JSON fixtures, 4 new test files, 4 extended test files) plus a stub `data/contract.json` so `//go:embed` succeeds in 02-01; 36 RED test stubs across 8 files pin every Phase 2 public-symbol contract.**

## Performance

- **Duration:** 6 min
- **Started:** 2026-05-04T10:03:32Z
- **Completed:** 2026-05-04T10:09:52Z
- **Tasks:** 3
- **Files created:** 11
- **Files modified:** 4

## Accomplishments

- Wave 0 RED test contract for Phase 2 is in code: every Bundled/Resolve/Merge/BaseURLFor symbol that 02-01..02-06 will introduce has at least one stub that turns SKIP→PASS when the symbol lands with the spec'd behavior.
- Stub `internal/contracts/data/contract.json` (2 endpoints across account+storage) committed so the `//go:embed data/contract.json` directive in 02-01 compiles on first try (mitigates RESEARCH.md Pitfall 1).
- `internal/contracts/data/storage_fallback.json` committed with exactly 4 documented Edge Storage operations (GET/PUT/DELETE file + GET dir-list), all `key_scope=storage`, ready to be merged into the bundled contract by the 02-01 maintainer regen pipeline.
- Pre-existing Phase 1 test surface untouched: all 15 Phase 1 plans' tests still PASS (`go test ./... -count=1 -race` exits 0 with skips for the new RED stubs and zero failures).
- Zero production-code changes (verify: `git diff --stat HEAD~3 HEAD` shows only `_test.go` and `*.json` additions plus 3 modified test files).

## Task Commits

Each task was committed atomically:

1. **Task 1: Create stub data files + testdata fixtures** — `6365423` (feat)
2. **Task 2: Write RED test stubs in internal/contracts** — `b473b3b` (test)
3. **Task 3: Write RED test stubs for bunny.BaseURLFor + endpoints + doctor** — `ea7cc73` (test)

## Files Created/Modified

### Created (11)
- `internal/contracts/data/contract.json` — Stub bundled contract (2 endpoints, intended placeholder until 02-01)
- `internal/contracts/data/storage_fallback.json` — 4 Edge Storage operations, all key_scope=storage
- `internal/contracts/testdata/test_contract.json` — 4-endpoint fixture covering account/storage/stream + empty scope
- `internal/contracts/testdata/contract_with_user_defined.json` — TEST-09 user-defined fixture
- `internal/contracts/testdata/contract_after_sync.json` — Golden output for user-defined preservation test
- `internal/contracts/testdata/contract_with_deprecated.json` — CONT-04 deprecated marker fixture
- `internal/contracts/testdata/openapi_spec_pullzone.json` — Minimal OpenAPI 3.0 spec (3 ops)
- `internal/contracts/embedded_test.go` — 4 RED stubs (TestBundled_NonEmpty, TestBundled_Parses, TestBundled_HasExpectedGroups, TestBundledRaw_RoundTrip)
- `internal/contracts/resolution_test.go` — 6 RED stubs (TestResolve_FlagWins, EnvBeatsConfig, ConfigBeatsBundled, BundledFallback, BundledNoticeOnce, FlagMissingFileErrors)
- `internal/contracts/merge_test.go` — 6 RED stubs (TestMerge_AddsNewUpstream, UpstreamWinsOnConflict, UserDefinedKept, DeprecatedMark, UndeprecatedAgain, IdentityIsTriple)
- `internal/bunny/baseurl_test.go` — 3 RED stubs (TestBaseURLFor_PrecedenceChain table-driven, StreamEnvIgnoredForStorageScope, EmptyScopeFallsToAccount)

### Modified (4)
- `internal/contracts/contracts_test.go` — Appended 3 RED stubs (TestEndpoint_KeyScopeJSONRoundTrip, UserDefinedJSONRoundTrip, DeprecatedJSONRoundTrip)
- `internal/burrow/contracts_sync_test.go` — Appended 2 RED stubs (TestContractsSync_PreservesUserDefined, TestContractsSync_DeprecatedMarker)
- `internal/burrow/endpoints_cmd_test.go` — Appended 6 RED stubs (TestEndpointsCall_ScopeMismatch_Warns, IgnoreScope_Suppresses, EmptyScope_NoWarn, NoAuth_NoWarn, PerServiceEnv_StreamRoutes, PerServiceEnv_StorageRoutes)
- `internal/burrow/doctor_cmd_test.go` — Appended 6 RED stubs (TestDoctor_ContractSource_Bundled, ContractSource_OnDisk, ConnectivityProbes_AllUp, ConnectivityProbes_MixedFailure, ContractValidation_Pass, ContractValidation_Fail)

## RED Stub → GREEN Transition Map

| RED Stub | File | Turns GREEN in |
|---|---|---|
| TestBundled_NonEmpty / Parses / HasExpectedGroups / Raw_RoundTrip | embedded_test.go | 02-01 (bundled-contract) |
| TestResolve_FlagWins / EnvBeatsConfig / ConfigBeatsBundled / BundledFallback / BundledNoticeOnce / FlagMissingFileErrors | resolution_test.go | 02-02 (contract-resolution) |
| TestMerge_AddsNewUpstream / UpstreamWinsOnConflict / UserDefinedKept / DeprecatedMark / UndeprecatedAgain / IdentityIsTriple | merge_test.go | 02-03 (contract-merge) |
| TestEndpoint_KeyScopeJSONRoundTrip / UserDefinedJSONRoundTrip / DeprecatedJSONRoundTrip | contracts_test.go | 02-03 (Endpoint struct extension) |
| TestContractsSync_PreservesUserDefined / DeprecatedMarker | contracts_sync_test.go | 02-03 (Merge) + 02-06 (sync wiring) |
| TestEndpointsCall_ScopeMismatch_Warns / IgnoreScope_Suppresses / EmptyScope_NoWarn / NoAuth_NoWarn | endpoints_cmd_test.go | 02-04 (key-scope-mismatch) |
| TestEndpointsCall_PerServiceEnv_StreamRoutes / StorageRoutes | endpoints_cmd_test.go | 02-05 (per-service-base-urls) |
| TestBaseURLFor_PrecedenceChain / StreamEnvIgnoredForStorageScope / EmptyScopeFallsToAccount | baseurl_test.go | 02-05 (per-service-base-urls) |
| TestDoctor_ContractSource_Bundled / OnDisk | doctor_cmd_test.go | 02-06 (doctor-expansion) |
| TestDoctor_ConnectivityProbes_AllUp / MixedFailure | doctor_cmd_test.go | 02-06 (doctor-expansion) |
| TestDoctor_ContractValidation_Pass / Fail | doctor_cmd_test.go | 02-06 (doctor-expansion) |

**Total:** 36 RED stubs (13 in internal/contracts, 3 in internal/bunny, 20 in internal/burrow). All in `t.Skip("RED — ...")` mode; bodies live inside `/* ... */` block comments so file compiles today.

## Stub Data File Contents

### `internal/contracts/data/contract.json` (intentional 2-endpoint stub)
```json
{
  "version": 1,
  "endpoints": [
    {"method": "GET", "path": "/pullzone", "base_url": "https://api.bunny.net", "key_scope": "account", "description": "STUB — replace via maintainer regen pipeline in 02-01"},
    {"method": "GET", "path": "/{storageZoneName}/{path}/{fileName}", "base_url": "https://storage.bunnycdn.com", "key_scope": "storage", "description": "STUB — replace via maintainer regen pipeline in 02-01"}
  ]
}
```

This is intentionally tiny so `TestBundled_NonEmpty` (>=1 endpoint) and `TestBundled_HasExpectedGroups` (account + storage) pass once `Bundled()` lands. Plan 02-01 will replace this with the maintainer-regenerated full contract (~80+ endpoints across all 3 services).

### `internal/contracts/data/storage_fallback.json` (4 ops — final, not a stub)
```json
{
  "version": 1,
  "endpoints": [
    {"method": "GET",    "path": "/{storageZoneName}/{path}/{fileName}", "base_url": "https://storage.bunnycdn.com", "key_scope": "storage", "description": "Download file"},
    {"method": "PUT",    "path": "/{storageZoneName}/{path}/{fileName}", "base_url": "https://storage.bunnycdn.com", "key_scope": "storage", "description": "Upload file (Checksum header optional, SHA256 hex uppercase)"},
    {"method": "DELETE", "path": "/{storageZoneName}/{path}/{fileName}", "base_url": "https://storage.bunnycdn.com", "key_scope": "storage", "description": "Delete file"},
    {"method": "GET",    "path": "/{storageZoneName}/{path}/",            "base_url": "https://storage.bunnycdn.com", "key_scope": "storage", "description": "List directory"}
  ]
}
```

Per RESEARCH.md correction: the documented Edge Storage surface is 4 operations (file PUT/GET/DELETE + dir-list GET), not 12 as the original Phase 2 CONTEXT estimated. This is the final shape — the 02-01 import pipeline merges these 4 verbatim into the bundled contract.

## Decisions Made

- **Approach B (t.Skip + godoc-as-active-code) for all 36 RED stubs.** Approach A (compile-RED) would block `go build`, which would in turn block every other test in the project (`go test ./...` fails compile). Phase 1 plan 01-00 set the precedent and we mirrored it. Each stub has a top-level `t.Skip("RED — turns GREEN in 02-NN")` followed by `/* ... real body ... */`. When the implementer in 02-NN deletes the Skip and uncomments the block, the test goes GREEN.
- **storage_fallback.json holds exactly 4 ops, not 12.** The original Phase 2 CONTEXT estimated ~12 Storage Zone endpoints, but RESEARCH.md confirmed Edge Storage's documented surface is 4 (file PUT/GET/DELETE + dir-list). We use the smaller, correct number.
- **One test_contract.json fixture covers all branches.** The 4-endpoint fixture deliberately spans account, storage, stream, AND empty scope (via the user_defined POST /custom/local/path entry) so 02-04's "no warn on empty scope" path has a fixture without needing a separate file.
- **String-presence assertions over exact-match in doctor tests.** The new TestDoctor_* stubs assert substrings ("bundled", "api.bunny.net", "ok", "fail") rather than exact phrasing because the 02-06 implementer picks the final wording (e.g., "Contract source: bundled" vs "Contract: bundled (2 endpoints)"). This gives implementer flexibility while pinning the contract.
- **contract_after_sync.json is identical to contract_with_user_defined.json.** That IS the contract — user-defined entries pass through `Merge` verbatim. The golden file pins this invariant.

## Deviations from Plan

None — plan executed exactly as written. All 7 JSON fixtures created with the exact bodies specified in `<action>`, all test stubs match the spec'd structure, all acceptance criteria verified.

One minor observation: the plan's acceptance check `[[ $(grep -c "^func TestContractsSync_" internal/burrow/contracts_sync_test.go) -ge 3 ]]` literally won't match because the pre-existing test is `TestContracts_Sync_ReadMe` (with underscore between Contracts and Sync, not `TestContractsSync_`). The plan note says "pre-existing 1 + 2 new" implying it should match, but the regex is wrong. The intent (extend file with 2 new tests, preserve the existing one) is fully satisfied — the file now has 3 `TestContracts*` functions: 1 pre-existing + 2 new.

## Issues Encountered

`gofmt` reformatted `internal/bunny/baseurl_test.go`'s leading numbered-list comment (changed `1.` → `1.` with adjusted spacing on lines 9-13) on first run. Re-ran `gofmt -w` and confirmed clean. No semantic change.

## Verification Evidence

- `go build ./...` → exits 0 (build clean)
- `go test ./... -count=1 -race` → exits 0 (all packages PASS; new tests SKIP)
- `gofmt -l <all 8 newly-created/modified test files>` → empty output (gofmt clean)
- All 7 JSON fixtures parse with `python3 -c "import json,glob;[json.load(open(f)) for f in glob.glob('internal/contracts/{data,testdata}/*.json')]"` → "all parse OK"
- `git diff --stat HEAD~3 HEAD` → 16 files changed, +1383 −9 (only test_*.go and *.json modifications; zero production .go file changes)
- storage_fallback.json endpoint count: `python3 -c "import json;print(len(json.load(open('internal/contracts/data/storage_fallback.json'))['endpoints']))"` → `4`
- storage_fallback.json all-storage scope: `python3 -c "import json;eps=json.load(open(...))['endpoints'];print(all(e.get('key_scope')=='storage' for e in eps))"` → `True`
- test_contract.json scope coverage: → `['', 'account', 'storage', 'stream']`

## Next Phase Readiness

- **02-01 (bundled-contract) is unblocked.** `internal/contracts/data/contract.json` exists and is valid JSON, so the planned `//go:embed data/contract.json` directive will compile on first try. The 4 stubs in embedded_test.go are ready to flip to GREEN.
- **02-02..02-06 are unblocked in dependency order.** Each plan's verify command can reference the RED stub set listed above. When a plan implements its target symbols, deleting the `t.Skip` and uncommenting the block makes the test GREEN.
- **Pre-existing Phase 1 surface is intact.** No regressions; Wave 0 added scaffolding only.

## Self-Check: PASSED

All 12 created files exist on disk; all 4 modified files exist; all 3 task commits (6365423, b473b3b, ea7cc73) are present in `git log`.

---
*Phase: 02-contract-bundling-key-scope*
*Completed: 2026-05-04*
