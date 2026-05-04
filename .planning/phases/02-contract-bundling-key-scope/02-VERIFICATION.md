---
phase: 02-contract-bundling-key-scope
verified: 2026-05-04T15:00:00Z
status: gaps_found
score: 3/5 success criteria mechanically supported
gaps:
  - truth: "A fresh install with no prior setup — `burrow endpoints list` returns a non-empty list of Bunny.net endpoints covering PullZone, Storage Zone, Stream, Statistics, Purge, and DNS"
    status: failed
    reason: "endpoints list calls contracts.Load(listPath) directly. When no on-disk contract.json exists, Load returns Default() (an empty contract). The bundled contract is NEVER consulted by endpoints list, endpoints resolve, endpoints call, contracts show, or contracts validate. Only doctor was wired through contracts.Resolve(). The bundled fallback works at the Resolve layer but the user-facing read commands bypass it."
    artifacts:
      - path: "internal/burrow/endpoints_cmd.go"
        issue: "Lines 70, 123, 210 call contracts.Load(...) instead of contracts.Resolve(...). On a fresh install with no on-disk contract, c.Endpoints is empty — `endpoints list` prints '(none)' and `endpoints call` cannot find any endpoint to match against."
      - path: "internal/burrow/contracts_cmd.go"
        issue: "show, validate, sync subcommands also use contracts.Load(...) directly; sync requires writes so Load is correct there, but show/validate should resolve through the bundled fallback."
    missing:
      - "Replace contracts.Load(listPath) in endpoints list with contracts.Resolve(...) using a ResolveOpts that includes FlagPath=listPath when explicitly set, otherwise the standard chain (env → config → bundled)."
      - "Same change for endpoints resolve and endpoints call."
      - "Same change for contracts show and contracts validate."
      - "Add a TestEndpointsList_FreshInstall_UsesBundled test that t.TempDir's the config dir and asserts >=80 endpoints printed."
      - "Add a TestEndpointsCall_FreshInstall_StorageScopeWarns test that asserts the storage warning fires against a bundled-only contract."
  - truth: "Running `burrow endpoints call <storage-endpoint>` with an account API key prints a clear stderr warning identifying that a storage zone password is required, before sending the request"
    status: failed
    reason: "Confirmed in behavioral spot-check: with no on-disk contract, calling GET /{storageZoneName}/{path}/ produces zero stderr warnings — request goes through silently because matchedEndpoint is nil (the empty Default() contract has no endpoints to match against). With an on-disk contract present (e.g., copy of bundled), the warning fires correctly. Same root cause as gap 1: endpoints call uses Load not Resolve."
    artifacts:
      - path: "internal/burrow/endpoints_cmd.go"
        issue: "Line 210 contract, err := contracts.Load(callContractPath). When fresh-install Load() returns empty Default(), the scope mismatch warning logic (lines 303-322) is unreachable because matchedEndpoint stays nil."
    missing:
      - "Wire endpoints call through contracts.Resolve so the bundled contract provides matchedEndpoint on a fresh install."
      - "TestEndpointsCall_FreshInstall_StorageScopeWarns covering the bundled-only path."
human_verification:
  - test: "Maintainer runs `burrow contracts sync` against live docs.bunny.net to verify merge semantics produce reasonable diffs"
    expected: "User-defined entries preserved; upstream changes warn but apply; no spurious deprecation cascades"
    why_human: "Requires live network and human judgment of diff quality"
  - test: "From a network-isolated workstation, run `burrow doctor` and confirm probes time out gracefully without hanging past 5s per service"
    expected: "Three ✗ marks on Connectivity section, doctor exits 0 within ~5 seconds"
    why_human: "Requires controlled network isolation"
---

# Phase 2: Contract Bundling + Key Scope Verification Report

**Phase Goal:** `burrow endpoints list` is useful immediately after install with no setup, and users receive clear guidance when their stored credential's scope doesn't match the target Bunny.net service.

**Verified:** 2026-05-04T15:00:00Z
**Status:** gaps_found
**Re-verification:** No — initial verification

## Goal Achievement

The phase delivered all the structural plumbing — `//go:embed`, the Resolve() chain, the Merge function with user-defined preservation, BaseURLFor with a 5-step precedence, scope-mismatch warnings, the doctor expansion, and a 202-endpoint curated bundled contract. The mechanical test surface is complete (every RED stub from Wave 0 is GREEN; full `go test -count=1 -race ./...` is green).

However, the phase goal — "useful immediately after install with no setup" — is **not** satisfied at the user-visible level. The bundled fallback only activates inside `contracts.Resolve()`, and only `doctor` was wired to call Resolve. The four user-facing read commands (`endpoints list`, `endpoints resolve`, `endpoints call`, `contracts show`/`validate`) all bypass Resolve and call `contracts.Load(path)` directly, which falls back to an empty `Default()` contract when the file is missing. A fresh install therefore sees:

- `burrow endpoints list` → `(none)` (Success Criterion 1 violated)
- `burrow endpoints call <storage-endpoint>` → no scope-mismatch warning (Success Criterion 2 violated, because the empty contract produces no `matchedEndpoint`)

`doctor` correctly reports "Contract source: bundled" and "Contract endpoints: 202", which makes the gap especially deceptive — diagnostics see the bundled contract, but actual endpoint operations don't.

### Observable Truths (mapped from Success Criteria)

| #   | Truth (from ROADMAP Success Criteria)                                                                                                                                                                                                    | Status     | Evidence                                                                                                                                                                                                                  |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | A fresh install with no prior setup — `burrow endpoints list` returns a non-empty list of Bunny.net endpoints covering PullZone, Storage Zone, Stream, Statistics, Purge, and DNS                                                          | ✗ FAILED   | Spot-check `BURROW_CONFIG_DIR=/tmp/empty burrow endpoints list` returned `(none)`. Bundled contract has 202 endpoints with required path coverage, but Load() doesn't reach it.                                       |
| 2   | Running `burrow endpoints call <storage-endpoint>` with an account API key prints a clear stderr warning identifying that a storage zone password is required, before sending the request                                                | ✗ FAILED   | Spot-check with no on-disk contract: zero stderr warnings. With on-disk contract: warning fires correctly. Root cause: same Load-vs-Resolve gap.                                                                          |
| 3   | Running `burrow contracts sync` when a user has manually added an endpoint tagged `user_defined: true` leaves that endpoint untouched after sync completes                                                                              | ✓ VERIFIED | TestContractsSync_PreservesUserDefined PASS; merge logic enforces UserDefined-wins rule; warned/asserted via TEST-09. Behavior is reachable because sync's Load is correct (it operates on the on-disk file by design). |
| 4   | Running `burrow doctor` reports the active credential store, warns if it is the plaintext file backend, and confirms connectivity to each Bunny service base URL                                                                          | ✓ VERIFIED | Live spot-check shows credential store, plaintext warning logic, contract source/counts/validation, and 3 ✓/✗ probe lines (api.bunny.net 200, video.bunnycdn.com 404, storage.bunnycdn.com 401 — all OK).            |
| 5   | Setting `BURROW_STREAM_BASE_URL` overrides the stream endpoint base URL without affecting requests to `api.bunny.net`                                                                                                                    | ✓ VERIFIED | Live spot-check: `BURROW_STREAM_BASE_URL=https://stream-test.example.com burrow endpoints call -v GET /library/{libraryId}/videos/{videoId} ...` outputs `> GET https://stream-test.example.com/library/1/videos/2`; `/pullzone` still routes to `https://api.bunny.net`. (Note: requires on-disk contract — would fail on fresh install per gap 1.)                                            |

**Score:** 3/5 truths verified (1 and 2 fail; 5 only works when contract is on-disk)

### Required Artifacts (must_haves)

| Artifact                                  | Expected                                                                                                                                            | Status     | Details                                                                                                                                                                                              |
| ----------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/contracts/data/contract.json`   | Curated 80+ endpoints covering all 6 surfaces                                                                                                       | ✓ VERIFIED | 202 endpoints; 5 sources (canonical spec URLs); paths /pullzone, /dnszone, /statistics, /purge, /library, /videolibrary, /storagezone present; key_scope distribution: 170 account / 28 stream / 4 storage |
| `internal/contracts/data/storage_fallback.json` | 4 documented Edge Storage operations                                                                                                                | ✓ VERIFIED | 4 ops (GET/PUT/DELETE file + GET dir-list), all key_scope=storage                                                                                                                                  |
| `internal/contracts/embedded.go`          | //go:embed + Bundled() + BundledRaw() + BundledSource()                                                                                             | ✓ VERIFIED | All three functions exist; embed directive immediately above var; tested by 4 PASS tests                                                                                                              |
| `internal/contracts/resolution.go`        | Resolve() + ResolveOpts + Source enum + SearchedPaths + bundledNoticeOnce                                                                           | ✓ VERIFIED | Layered chain works; sync.Once isolation pattern via ResolveOpts.NoticeOnce field; 6 PASS tests                                                                                                       |
| `internal/contracts/contracts.go` Endpoint extension | KeyScope, UserDefined, Deprecated, DeprecatedReason fields with snake_case omitempty tags                                                            | ✓ VERIFIED | All four fields present; JSON round-trip tests PASS; backward-compatible (zero-values for old contracts)                                                                                              |
| `internal/contracts/contracts.go` Merge   | Pure Merge(local, upstream, MergeOpts) (Contract, MergeReport) with identity-triple rules                                                            | ✓ VERIFIED | Merge function lines 297-418; 6 TestMerge_* PASS covering all rules; identity tuple (Method, Path, BaseURL); UserDefined wins; UpstreamReplaced reported; Deprecated marker preserved                  |
| `internal/bunny/baseurl.go`               | BaseURLFor + KeyScope + scope/env constants + default base URL constants                                                                            | ✓ VERIFIED | All constants present (DefaultAccountBaseURL/Stream/Storage; EnvGlobalBaseURL/Stream/Storage); 5-step precedence chain; tests PASS                                                                       |
| `internal/burrow/probe.go`                | probeBaseURLs concurrent fan-out helper + probeResult.OK()                                                                                          | ✓ VERIFIED | Bounded fan-out (max 4 in flight) via sync.WaitGroup + buffered channel; 5s per-probe timeout; never sends AccessKey; 3 PASS tests                                                                     |
| `internal/burrow/doctor_cmd.go`           | Extended with contract source + per-scope counts + validation + connectivity probes + per-service env reporting                                      | ✓ VERIFIED | All 6 doctor sections present (Phase 1 output preserved verbatim; new sections added); 6 new doctor PASS tests                                                                                       |
| `internal/burrow/endpoints_cmd.go`        | --ignore-scope flag + scope-mismatch + deprecated warnings + bunny.BaseURLFor wired                                                                  | ⚠️ PARTIAL  | Flag, warnings, and BaseURLFor wireup all present and tested. BUT: contract loading uses contracts.Load instead of contracts.Resolve, so all of this code is unreachable on a fresh install (see gap 1)            |
| `internal/burrow/contracts_cmd.go` sync wireup | Aggregate upstream into single Contract; call contracts.Merge with PreserveDeprecated=true; emit stderr warnings                                    | ✓ VERIFIED | Lines 391-417 implement the spec'd flow; UpstreamReplaced and Deprecated stderr warnings emitted; httputil.NewTransport preserved per Phase 1                                                          |

### Key Link Verification

| From                                          | To                                       | Via                                                              | Status      | Details                                                                                                                                              |
| --------------------------------------------- | ---------------------------------------- | ---------------------------------------------------------------- | ----------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/contracts/embedded.go`              | `internal/contracts/data/contract.json`  | //go:embed compile-time                                          | ✓ WIRED     | Directive immediately above var; binary embeds 69 KB JSON                                                                                            |
| `internal/contracts/resolution.go`            | `internal/contracts/embedded.go`         | calls Bundled() in fallback branch                               | ✓ WIRED     | Step 4 of Resolve() invokes Bundled()                                                                                                                |
| `internal/contracts/resolution.go`            | `internal/contracts/contracts.go`        | calls Load(path) for flag/env/config                             | ✓ WIRED     | All three explicit-path branches use Load()                                                                                                          |
| `internal/burrow/doctor_cmd.go`               | `internal/contracts/resolution.go`       | calls contracts.Resolve(opts) and reports Source                 | ✓ WIRED     | Lines 41-66 use Resolve; sourceDisplay correctly maps SourceEmbedded → "bundled"                                                                     |
| `internal/burrow/endpoints_cmd.go` (list)     | `internal/contracts/resolution.go`       | should call contracts.Resolve(...)                               | ✗ NOT_WIRED | Calls contracts.Load(listPath) directly — bypasses bundled fallback                                                                                  |
| `internal/burrow/endpoints_cmd.go` (resolve)  | `internal/contracts/resolution.go`       | should call contracts.Resolve(...)                               | ✗ NOT_WIRED | Calls contracts.Load(resolvePath) directly                                                                                                           |
| `internal/burrow/endpoints_cmd.go` (call)     | `internal/contracts/resolution.go`       | should call contracts.Resolve(...)                               | ✗ NOT_WIRED | Calls contracts.Load(callContractPath) directly — defeats CONT-03 for the call path                                                                  |
| `internal/burrow/contracts_cmd.go` (show/validate) | `internal/contracts/resolution.go`  | should call contracts.Resolve(...)                               | ✗ NOT_WIRED | Both subcommands use contracts.Load(...)                                                                                                             |
| `internal/burrow/endpoints_cmd.go`            | `internal/bunny/baseurl.go`              | calls bunny.BaseURLFor for effective base URL                    | ✓ WIRED     | Line 235 — 5-step precedence chain in effect                                                                                                         |
| `internal/burrow/contracts_cmd.go` (sync)     | `internal/contracts/contracts.go` Merge  | calls contracts.Merge(local, upstream, MergeOpts{PreserveDeprecated:true}) | ✓ WIRED     | Line 397; warnings emitted lines 399-404                                                                                                             |
| `internal/burrow/probe.go`                    | App.HTTP                                 | uses provided http.Client; never injects AccessKey               | ✓ WIRED     | Built via http.NewRequestWithContext; no auth header path                                                                                            |
| `internal/burrow/doctor_cmd.go`               | `internal/burrow/probe.go`               | calls probeBaseURLs(ctx, deps.HTTP, urls)                        | ✓ WIRED     | Line 174                                                                                                                                             |

### Data-Flow Trace (Level 4)

| Artifact                          | Data Variable                | Source                                        | Produces Real Data | Status         |
| --------------------------------- | ---------------------------- | --------------------------------------------- | ------------------ | -------------- |
| endpoints list                    | c.Endpoints                  | contracts.Load(listPath)                      | NO (empty Default on fresh install) | ✗ HOLLOW    |
| endpoints call (matchedEndpoint)  | matchedEndpoint              | contract.Endpoints scan after Load(callContractPath) | NO (empty on fresh install) | ✗ HOLLOW    |
| contracts show / validate         | c.Endpoints                  | contracts.Load(showPath/validatePath)         | NO (empty on fresh install) | ✗ HOLLOW    |
| doctor (activeContract)           | activeContract.Endpoints     | contracts.Resolve() → Bundled() fallback      | YES (202 entries from embedded) | ✓ FLOWING   |
| doctor (probe results)            | results []probeResult        | probeBaseURLs invocation                      | YES (live HEAD probes) | ✓ FLOWING   |
| BaseURLFor (effectiveBaseURL)     | effectiveBaseURL             | inputs from flag/env/endpoint/config          | YES (when matchedEndpoint flows from on-disk contract) | ✓ FLOWING (conditional) |
| Merge (merged contract)           | merged.Endpoints             | local + upstream Merge invocation             | YES (sync test PASS) | ✓ FLOWING   |

### Behavioral Spot-Checks

| Behavior                                                               | Command                                                                                                                                  | Result                                                          | Status   |
| ---------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- | -------- |
| Build clean                                                            | `go build ./...`                                                                                                                         | exit 0                                                          | ✓ PASS   |
| Vet clean                                                              | `go vet ./...`                                                                                                                           | exit 0                                                          | ✓ PASS   |
| Full test suite (race)                                                 | `go test -count=1 -race ./...`                                                                                                           | all 11 packages PASS                                            | ✓ PASS   |
| Bundled contract has ≥80 endpoints                                     | `jq '.endpoints \| length' internal/contracts/data/contract.json`                                                                       | 202                                                             | ✓ PASS   |
| Bundled contract has 5 sources                                         | `jq '.sources \| length' internal/contracts/data/contract.json`                                                                          | 5                                                               | ✓ PASS   |
| go:embed directive present                                             | `grep '//go:embed data/contract.json' internal/contracts/embedded.go`                                                                    | match                                                           | ✓ PASS   |
| Resolve function present                                               | `grep 'func Resolve' internal/contracts/resolution.go`                                                                                   | match                                                           | ✓ PASS   |
| Merge function present                                                 | `grep 'func Merge' internal/contracts/contracts.go`                                                                                      | match                                                           | ✓ PASS   |
| --ignore-scope flag wired                                              | `grep 'callIgnoreScope' internal/burrow/endpoints_cmd.go`                                                                                | 3 matches                                                       | ✓ PASS   |
| BURROW_STREAM_BASE_URL constant exists                                 | `grep 'EnvStreamBaseURL.*BURROW_STREAM_BASE_URL' internal/bunny/baseurl.go`                                                              | match                                                           | ✓ PASS   |
| Probe helper uses HEAD                                                 | `grep 'probeBaseURLs\|HEAD' internal/burrow/probe.go`                                                                                    | matches                                                         | ✓ PASS   |
| No new runtime deps (no x/time/rate)                                   | `go list -deps ./... \| grep '^golang.org\|^github.'`                                                                                    | only github.com/sandwich/burrow + golang.org/x/net (Phase 1)    | ✓ PASS   |
| **Fresh install — endpoints list returns ≥80 endpoints**               | `BURROW_CONFIG_DIR=/tmp/empty burrow endpoints list \| wc -l`                                                                            | 1 (literal "(none)" — empty contract)                           | ✗ **FAIL** |
| **Fresh install — endpoints call <storage> emits scope warning**       | `BURROW_CONFIG_DIR=/tmp/empty burrow endpoints call GET '/{storageZoneName}/{path}/' --param storageZoneName=t --param path=f 2>&1 \| grep -i 'storage'` | nothing (no warning emitted; matchedEndpoint nil)               | ✗ **FAIL** |
| With on-disk contract — endpoints list returns 202                     | `BURROW_CONFIG_DIR=/tmp/with-contract burrow endpoints list \| wc -l`                                                                    | 202                                                             | ✓ PASS   |
| With on-disk contract — endpoints call <storage> warns                 | `BURROW_CONFIG_DIR=/tmp/with-contract burrow endpoints call GET '/{storageZoneName}/{path}/' ...`                                        | "Warning: this endpoint requires a `storage` credential..."     | ✓ PASS   |
| BURROW_STREAM_BASE_URL routes stream calls (with on-disk contract)     | `BURROW_STREAM_BASE_URL=https://stream-test.example.com burrow endpoints call -v GET '/library/{libraryId}/videos/{videoId}' ...`        | `> GET https://stream-test.example.com/library/1/videos/2`      | ✓ PASS   |
| BURROW_STREAM_BASE_URL does NOT bleed into account scope                | same env, but call /pullzone                                                                                                            | `> GET https://api.bunny.net/pullzone`                          | ✓ PASS   |
| Doctor on fresh install reports bundled                                 | `BURROW_CONFIG_DIR=/tmp/empty burrow doctor \| grep -i 'Contract source'`                                                                | "Contract source: bundled"                                      | ✓ PASS   |
| Doctor reports 202 endpoints                                            | `BURROW_CONFIG_DIR=/tmp/empty burrow doctor \| grep -i 'Contract endpoints'`                                                             | "Contract endpoints: 202 (account=170, storage=4, stream=28, unknown=0)" | ✓ PASS   |
| Doctor probes connectivity (3 ✓ marks live)                             | `BURROW_CONFIG_DIR=/tmp/empty burrow doctor \| grep -E '✓\|✗'`                                                                          | 3 ✓ probes (api.bunny.net 200; video.bunnycdn.com 404; storage.bunnycdn.com 401) | ✓ PASS   |

### Requirements Coverage

| Requirement | Source Plan(s) | Description                                                                                                                       | Status                              | Evidence                                                                                                                                                                                              |
| ----------- | ------------- | --------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| CONT-01     | 02-00, 02-01  | Curated `internal/contracts/data/contract.json` embedded via go:embed covering 6 surfaces                                       | ✓ SATISFIED                          | 202 endpoints; embedded.go embed directive; required path coverage verified                                                                                                                          |
| CONT-02     | 02-01         | Bundled contract authored from official OpenAPI specs (Core/Stream/Shield/Storage/Edge Scripting)                                | ✓ SATISFIED                          | Sources array contains 5 canonical spec URLs                                                                                                                                                          |
| CONT-03     | 02-00, 02-02  | Layered resolution: on-disk → bundled with one-time stderr notice; useful immediately after install                              | ⚠️ **PARTIALLY SATISFIED**           | Resolve() + Source enum + sync.Once notice all work in isolation. Goal-level "useful immediately after install" fails because endpoints list/resolve/call don't call Resolve (see gap 1).            |
| CONT-04     | 02-00, 02-03  | `contracts sync` MERGES; user_defined preserved; conflicts warn                                                                  | ✓ SATISFIED                          | Merge function + sync wireup + TestContractsSync_PreservesUserDefined PASS + DeprecatedMarker test PASS                                                                                                |
| CONT-05     | 02-00, 02-04  | Each bundled endpoint has key_scope; mismatch warns at call before request                                                       | ⚠️ **PARTIALLY SATISFIED**           | Bundled annotations correct; warning logic in endpoints call works when matchedEndpoint exists (proven by 4 PASS tests); but on a fresh install matchedEndpoint is nil so warning never fires (gap 2) |
| CONT-06     | 02-00, 02-05  | BURROW_STREAM/STORAGE_BASE_URL override per-service base URL                                                                     | ⚠️ **PARTIALLY SATISFIED**           | BaseURLFor + env constants + tests pass; live spot-check confirms routing on contract-present path. Same gap: on fresh install, matchedEndpoint is nil so the per-service env path can't be exercised. |
| CONT-07     | 02-00, 02-06  | Doctor expanded: connectivity per base URL, contract validation, credential store report, bundled vs on-disk                     | ✓ SATISFIED                          | All 5 new doctor sections present; 6 new doctor tests + 3 probe tests PASS; Phase 1 output preserved                                                                                                  |
| TEST-05     | 02-01         | embedded.go tests assert non-empty, parses, expected groups                                                                       | ✓ SATISFIED                          | TestBundled_NonEmpty / Parses / HasExpectedGroups / Raw_RoundTrip — all PASS                                                                                                                            |
| TEST-09     | 02-03         | sync test asserts user_defined: true survives sync                                                                                | ✓ SATISFIED                          | TestContractsSync_PreservesUserDefined PASS; verbatim verification via golden file (testdata/contract_after_sync.json)                                                                                  |

**Summary:** 6/9 fully satisfied; 3/9 partially satisfied (CONT-03, CONT-05, CONT-06 all blocked by the same root cause — read commands bypass Resolve).

Note: REQUIREMENTS.md still shows CONT-01, CONT-02, CONT-04, CONT-06 as `[ ]` even though the implementation work is complete (or partially complete in CONT-06's case). This is a documentation drift — the maintainer should update REQUIREMENTS.md to reflect actual completion state once the wiring gap is closed.

### Anti-Patterns Found

| File                                          | Line | Pattern                              | Severity | Impact                                                                                                                                              |
| --------------------------------------------- | ---- | ------------------------------------ | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/burrow/endpoints_cmd.go`            | 70   | `contracts.Load(listPath)` instead of Resolve | 🛑 Blocker | Defeats CONT-03 for endpoints list — bundled fallback never reached on fresh install                                                                |
| `internal/burrow/endpoints_cmd.go`            | 123  | `contracts.Load(resolvePath)`        | 🛑 Blocker | Defeats CONT-03 for endpoints resolve                                                                                                               |
| `internal/burrow/endpoints_cmd.go`            | 210  | `contracts.Load(callContractPath)`   | 🛑 Blocker | Defeats CONT-03 for endpoints call AND CONT-05 (scope warning) AND CONT-06 (per-service env routing) on fresh install                              |
| `internal/burrow/contracts_cmd.go`            | (show/validate) | `contracts.Load(...)` for read-only commands | ⚠️ Warning | Defeats CONT-03 for contracts show/validate; less critical than endpoints list but a user expects show/validate to succeed on fresh install   |
| `.planning/phases/02-contract-bundling-key-scope/02-03-SUMMARY.md` | (file) | empty 0-byte file              | ℹ️ Info  | Plan 02-03 was completed (commits 01b0e34, 65aa6b9, 60e4563) but the SUMMARY.md is empty. Subsequent commit 6ad9936 is "docs(02): commit 02-01 + 02-03 SUMMARY artifacts after crash recovery" — recovery was incomplete for 02-03. |
| `.planning/REQUIREMENTS.md`                   | (table) | CONT-01/02/04/06 marked Pending despite completed implementation | ℹ️ Info | Documentation drift; should be flipped to Complete after the wiring gap is closed and CONT-06 once again passes end-to-end |

Pre-existing gofmt drift in 5+ files (cmd/burrow/main.go, internal/bunny/client.go, etc.) is tracked in `deferred-items.md` as Phase 5 cleanup and is not a Phase 2 regression.

### Human Verification Required

#### 1. Live `burrow contracts sync` against real Bunny.net docs

**Test:** Maintainer runs `burrow contracts sync` from a clone with no on-disk contract; reviews the diff vs the bundled contract; confirms no spurious deprecation warnings or content overwrites.
**Expected:** User-defined entries (none in bundled) stay untouched; upstream-replaced warnings reasonable; deprecation cascades only fire for genuinely-removed endpoints.
**Why human:** Requires live Bunny.net docs availability and human judgment of diff quality.

#### 2. Live connectivity-failure mode

**Test:** From a network-isolated workstation, run `burrow doctor` and confirm probes time out gracefully without hanging past 5s per service.
**Expected:** Three ✗ marks on Connectivity section; doctor exits 0 within ~5 seconds.
**Why human:** Requires controlled network isolation.

#### 3. Bundled-contract regeneration

**Test:** Maintainer re-runs the regen pipeline against current Bunny specs and confirms `data/contract.json` regenerates deterministically.
**Expected:** Same 5 sources, similar endpoint count (±5 entries); commit shows only meaningful spec changes.
**Why human:** Maintainer-only workflow; not in CI.

### Gaps Summary

**Single root cause:** Plans 02-01 through 02-06 implemented every primitive correctly (embed, Resolve, Merge, BaseURLFor, probes, doctor expansion), but **the wiring step that connects user-facing read commands to the new resolution chain was never executed**. Five command handlers in `endpoints_cmd.go` (3 sites) and `contracts_cmd.go` (2 sites for show/validate) still call `contracts.Load(path)` directly. `contracts.Load` returns `Default()` (empty) when the file is missing — so the bundled fallback is unreachable from any user-facing read command.

The phase mechanically passes its own tests because every test provides an explicit on-disk contract path, sidestepping the bundled fallback path. The Wave 0 test scaffold did not include a single test for the "fresh install, no contract" scenario for the read commands. Adding one would have surfaced this gap during execution.

**Tests that would fail today if added:**
- `TestEndpointsList_FreshInstall_UsesBundled` — would assert ≥80 endpoints printed when ConfigDir contains no contract.json
- `TestEndpointsCall_FreshInstall_StorageScopeWarns` — would assert the storage warning fires against a bundled-only contract
- `TestEndpointsResolve_FreshInstall_FindsBundledMatch` — would assert resolve finds the storage endpoint via the bundled fallback

**To close the gap (suggested follow-up plan 02-07-resolve-wireup):**
1. Replace each of the 5 `contracts.Load(...)` call sites in endpoints_cmd.go (list/resolve/call) and contracts_cmd.go (show/validate) with a `contracts.Resolve(ResolveOpts{...})` invocation. Use the explicit path flag value as `FlagPath` so users can still target a specific file.
2. Add the three fresh-install regression tests above to the test scaffold.
3. Update REQUIREMENTS.md CONT-01/02/03/04/05/06/07 status to Complete once the wireup ships and tests pass.
4. Backfill the empty `02-03-SUMMARY.md` from git history (commits 01b0e34, 65aa6b9, 60e4563) to restore traceability.

The Phase 1 surface (httputil/credentials/readme tests) is intact: full `go test -count=1 -race ./...` is green and zero new runtime deps were introduced beyond the Phase 1 `golang.org/x/net` exception.

---

_Verified: 2026-05-04T15:00:00Z_
_Verifier: Claude (gsd-verifier)_
