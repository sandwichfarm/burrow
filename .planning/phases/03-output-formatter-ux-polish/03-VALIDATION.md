---
phase: 3
slug: output-formatter-ux-polish
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-05-04
---

# Phase 3 — Validation Strategy

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (Go 1.21+); table-driven; mock RoundTripper for HTTP; `gopkg.in/yaml.v3` as TEST-ONLY dep |
| **Quick run command** | `go test ./internal/format/... ./internal/burrow/... -count=1` |
| **Full suite command** | `go test ./... -count=1 -race` |
| **Estimated runtime** | ~5–10 seconds |

## Sampling Rate
- After every task: quick run for affected packages
- After every wave: full suite + `gofmt -l .` empty
- Before verify: full suite + integration test for stdout-json-purity (TEST-04)

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test | Command | File | Status |
|---------|------|------|-------------|------|---------|------|--------|
| 3-00-01 | 00-test-scaffolding | 0 | UX-01..07/TEST-03/04 | RED stubs + fixtures | `go test ./... -count=1` (compile+skip) | ❌ W0 | ⬜ |
| 3-01-01 | 01-formatter-pkg | 1 | UX-01 | unit (interface + factory) | `go test ./internal/format/... -run TestFor` | ❌ W0 | ⬜ |
| 3-01-02 | 01-formatter-pkg | 1 | UX-01 | unit (json passthrough) | `go test ./internal/format/... -run TestJSON` | ❌ W0 | ⬜ |
| 3-01-03 | 01-formatter-pkg | 1 | UX-02 | unit (tsv) | `go test ./internal/format/... -run TestTSV` | ❌ W0 | ⬜ |
| 3-02-01 | 02-yaml-emitter | 1 | UX-02 | unit (block-style) | `go test ./internal/format/... -run TestYAML` | ❌ W0 | ⬜ |
| 3-02-02 | 02-yaml-emitter | 1 | UX-02 | round-trip (yaml.v3 test dep) | `go test ./internal/format/... -run TestYAML_RoundTrip` | ❌ W0 | ⬜ |
| 3-02-03 | 02-yaml-emitter | 1 | invariant | grep (no runtime yaml.v3) | `! grep -rn 'yaml.v3' internal/format/*.go internal/burrow/*.go internal/contracts/*.go internal/bunny/*.go internal/credentials/*.go internal/httputil/*.go internal/cli/*.go internal/openapi/*.go internal/readme/*.go internal/scrape/*.go internal/config/*.go internal/executil/*.go cmd/` | ✅ | ⬜ |
| 3-03-01 | 03-table-renderer | 1 | UX-02 | unit (Tabler interface + JSON fallback) | `go test ./internal/format/... -run TestTable` | ❌ W0 | ⬜ |
| 3-03-02 | 03-table-renderer | 1 | UX-06 | unit ($COLUMNS + 120 default) | `go test ./internal/format/... -run TestTable_Width` | ❌ W0 | ⬜ |
| 3-04-01 | 04-color-and-no-color | 2 | UX-06 | unit (NO_COLOR env + flag) | `go test ./internal/format/... -run TestColor` | ❌ W0 | ⬜ |
| 3-04-02 | 04-color-and-no-color | 2 | UX-06 | unit (TTY-only) | `go test ./internal/format/... -run TestColor_NonTTY` | ❌ W0 | ⬜ |
| 3-05-01 | 05-debug-transport | 2 | UX-05 | unit (redaction regex) | `go test ./internal/burrow/... -run TestDebugTransport_Redaction` | ❌ W0 | ⬜ |
| 3-05-02 | 05-debug-transport | 2 | UX-05 | unit (stderr only) | `go test ./internal/burrow/... -run TestDebugTransport_StdoutUnaffected` | ❌ W0 | ⬜ |
| 3-06-01 | 06-version-json | 2 | UX-04 | unit (--json shape) | `go test ./internal/burrow/... -run TestVersion_JSON` | ❌ W0 | ⬜ |
| 3-07-01 | 07-help-examples | 2 | UX-07 | unit (every cmd has Examples) | `go test ./internal/burrow/... -run TestHelp_Examples` | ❌ W0 | ⬜ |
| 3-08-01 | 08-wire-output | 3 | UX-02 | integration (endpoints list --output json) | `go test ./internal/burrow/... -run TestEndpointsList_OutputJSON` | ❌ W0 | ⬜ |
| 3-08-02 | 08-wire-output | 3 | UX-02 | integration (each cmd --output) | `go test ./internal/burrow/... -run TestOutputFlags_AllReadCommands` | ❌ W0 | ⬜ |
| 3-08-03 | 08-wire-output | 3 | TEST-04 | integration (json.Valid stdout purity) | `go test ./internal/burrow/... -run TestStdoutPurity_JSON` | ❌ W0 | ⬜ |
| 3-08-04 | 08-wire-output | 3 | TEST-03 | unit (formatter test surface complete) | `go test ./internal/format/... -count=1` | ❌ W0 | ⬜ |

*Status: ⬜ pending · ✅ green · ❌ red*

## Wave 0 Requirements

- [ ] `internal/format/format_test.go` — interface + factory stubs (UX-01)
- [ ] `internal/format/json_test.go` — json passthrough (UX-01)
- [ ] `internal/format/yaml_test.go` — block emitter + round-trip stubs (UX-02)
- [ ] `internal/format/table_test.go` — Tabler + JSON fallback + width stubs (UX-02, UX-06)
- [ ] `internal/format/tsv_test.go` — tsv stubs (UX-02)
- [ ] `internal/format/color_test.go` — NO_COLOR + TTY stubs (UX-06)
- [ ] `internal/format/testdata/expected_endpoints.{json,yaml,table,tsv}` — golden files for endpoints list output
- [ ] `internal/format/testdata/expected_doctor.{json,yaml}` — golden files for doctor structured output
- [ ] `internal/burrow/debug_test.go` — redaction + stdout-purity stubs (UX-05)
- [ ] `internal/burrow/version_cmd_test.go` extension — --json shape stub (UX-04)
- [ ] `internal/burrow/help_test.go` — every command has Examples stub (UX-07)
- [ ] `internal/burrow/output_integration_test.go` — per-command --output integration stubs (UX-02, TEST-04)

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Live `burrow doctor --output json | jq '.connectivity'` | UX-02 | Requires live network connectivity to Bunny services for connectivity probes to succeed | Maintainer runs `burrow doctor --output json` connected to internet; pipes through `jq` to confirm valid JSON; checks connectivity array shape |
| Visual table layout in real terminal | UX-02 / UX-06 | Subjective readability | Maintainer runs `burrow endpoints list` in a 100-col, 200-col, and 60-col terminal; confirms tables don't truncate primary columns illegibly |

## Validation Sign-Off
- [ ] Every task has `<automated>` verify
- [ ] Sampling continuity: no 3 tasks without verify
- [ ] Wave 0 covers all MISSING refs
- [ ] No watch-mode flags
- [ ] Feedback latency < 10s

**Approval:** pending
