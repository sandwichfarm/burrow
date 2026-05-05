---
phase: 2
slug: contract-bundling-key-scope
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-05-04
---

# Phase 2 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (Go 1.21+) — stdlib `testing`, table-driven, mock RoundTripper, `testdata/` fixtures |
| **Config file** | none — Go conventions; `go.mod` declares minimum version |
| **Quick run command** | `go test ./internal/contracts/... ./internal/openapi/... ./internal/burrow/... ./internal/bunny/... -count=1` |
| **Full suite command** | `go test ./... -count=1 -race` |
| **Estimated runtime** | ~5–10 seconds (no external network; mock RoundTripper for HTTP, embedded contract for offline) |

---

## Sampling Rate

- **After every task commit:** Run quick command for the affected package(s)
- **After every plan wave:** Run full suite (`go test ./... -race`)
- **Before `/gsd:verify-work`:** Full suite must be green AND `gofmt -l .` empty
- **Max feedback latency:** 10 seconds

---

## Per-Task Verification Map

> Wave/task ordering is finalized by the planner; this is a starting allocation.

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 2-00-01 | 00-test-scaffolding | 0 | CONT-01..07/TEST-05/09 | RED stubs + fixtures | `go test ./internal/contracts/... -count=1` (compile+skip) | ❌ W0 | ⬜ pending |
| 2-01-01 | 01-bundled-contract | 1 | CONT-01, CONT-02 | data fixture | `[[ -s internal/contracts/data/contract.json ]]` | ❌ W0 | ⬜ pending |
| 2-01-02 | 01-bundled-contract | 1 | CONT-01 | unit (embed compiles) | `go test ./internal/contracts/... -run TestBundled` | ❌ W0 | ⬜ pending |
| 2-01-03 | 01-bundled-contract | 1 | TEST-05 | unit (parses, expected groups) | `go test ./internal/contracts/... -run TestBundled_Parses` | ❌ W0 | ⬜ pending |
| 2-02-01 | 02-resolution | 1 | CONT-03 | unit (search chain) | `go test ./internal/contracts/... -run TestResolve` | ❌ W0 | ⬜ pending |
| 2-02-02 | 02-resolution | 1 | CONT-03 | unit (sync.Once notice) | `go test ./internal/contracts/... -run TestResolve_BundledNotice` | ❌ W0 | ⬜ pending |
| 2-03-01 | 03-merge-semantics | 1 | CONT-04 | unit (merge upstream) | `go test ./internal/contracts/... -run TestMerge_Upstream` | ❌ W0 | ⬜ pending |
| 2-03-02 | 03-merge-semantics | 1 | CONT-04 | unit (user_defined wins) | `go test ./internal/contracts/... -run TestMerge_UserDefined` | ❌ W0 | ⬜ pending |
| 2-03-03 | 03-merge-semantics | 1 | CONT-04 | unit (deprecated marker) | `go test ./internal/contracts/... -run TestMerge_DeprecatedMark` | ❌ W0 | ⬜ pending |
| 2-03-04 | 03-merge-semantics | 1 | TEST-09 | unit (sync preserves user) | `go test ./internal/burrow/... -run TestContractsSync_PreservesUserDefined` | ❌ W0 | ⬜ pending |
| 2-04-01 | 04-key-scope | 2 | CONT-05 | unit (Endpoint.KeyScope) | `go test ./internal/contracts/... -run TestEndpoint_KeyScope` | ❌ W0 | ⬜ pending |
| 2-04-02 | 04-key-scope | 2 | CONT-05 | integration (call warns) | `go test ./internal/burrow/... -run TestEndpointsCall_ScopeMismatch` | ❌ W0 | ⬜ pending |
| 2-04-03 | 04-key-scope | 2 | CONT-05 | integration (--ignore-scope) | `go test ./internal/burrow/... -run TestEndpointsCall_IgnoreScope` | ❌ W0 | ⬜ pending |
| 2-05-01 | 05-base-url-resolver | 2 | CONT-06 | unit (precedence chain) | `go test ./internal/bunny/... -run TestBaseURLFor` | ❌ W0 | ⬜ pending |
| 2-05-02 | 05-base-url-resolver | 2 | CONT-06 | integration (env vars work) | `go test ./internal/burrow/... -run TestEndpointsCall_PerServiceEnv` | ❌ W0 | ⬜ pending |
| 2-06-01 | 06-doctor-expansion | 3 | CONT-07 | unit (contract source) | `go test ./internal/burrow/... -run TestDoctor_ContractSource` | ❌ W0 | ⬜ pending |
| 2-06-02 | 06-doctor-expansion | 3 | CONT-07 | unit (connectivity probe) | `go test ./internal/burrow/... -run TestDoctor_ConnectivityProbes` | ❌ W0 | ⬜ pending |
| 2-06-03 | 06-doctor-expansion | 3 | CONT-07 | unit (validate report) | `go test ./internal/burrow/... -run TestDoctor_ContractValidation` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/contracts/embedded_test.go` — stubs for CONT-01 / TEST-05
- [ ] `internal/contracts/resolution_test.go` — stubs for CONT-03
- [ ] `internal/contracts/merge_test.go` — stubs for CONT-04 / TEST-09
- [ ] `internal/contracts/testdata/test_contract.json` — small bundled stand-in (3-4 endpoints across all 3 scopes)
- [ ] `internal/contracts/testdata/contract_with_user_defined.json` — fixture for sync preservation test
- [ ] `internal/contracts/testdata/contract_after_sync.json` — golden output for merge test
- [ ] `internal/contracts/testdata/openapi_spec_pullzone.json` — small fixture for import test
- [ ] `internal/contracts/testdata/openapi_spec_storage.json` — small fixture (or fallback marker)
- [ ] `internal/contracts/data/storage_fallback.json` — manually-curated 4 Storage Zone endpoints (per research finding)
- [ ] `internal/bunny/baseurl_test.go` — stubs for CONT-06 BaseURLFor precedence chain
- [ ] `internal/burrow/contracts_sync_test.go` extension — TestContractsSync_PreservesUserDefined stub
- [ ] `internal/burrow/endpoints_cmd_test.go` extension — scope mismatch + --ignore-scope tests
- [ ] `internal/burrow/doctor_cmd_test.go` extension — contract source + connectivity probe + validation tests

*Note: `internal/contracts/contracts_test.go` exists already — extend, don't replace.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Live `burrow contracts sync` against real Bunny docs | CONT-04 | Requires live Bunny docs availability + maintainer judgment on merge results | After Phase 2 ships: maintainer runs `burrow contracts sync` on a clone with no on-disk contract; reviews diff against bundled contract; confirms no spurious deprecation warnings or content overwrites. |
| Live `burrow doctor` connectivity probes | CONT-07 | Verifies real network reachability across all Bunny base URLs | Maintainer runs `burrow doctor` from a connected workstation; expects ✓ status for api.bunny.net, video.bunnycdn.com, storage.bunnycdn.com. From a network-isolated env: expects clear ✗ status with timeout/error per service, no hang. |
| Bundled contract regeneration via maintainer pipeline | CONT-02 | Maintainer-only workflow (would re-run during release prep) | Document in CONTRIBUTING.md (Phase 5): `make refresh-contracts` invokes `burrow contracts import-openapi --merge` against each spec URL, regenerates `data/contract.json`. |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 10s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
