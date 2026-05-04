---
phase: 04-shell-completions
verified: 2026-05-04T22:20:00Z
status: passed
score: 3/3 must-haves verified
---

# Phase 4: Shell Completions Verification Report

**Phase Goal:** Users can tab-complete `burrow` subcommands, flags, and known endpoint paths in bash, zsh, fish, and PowerShell without any network activity.
**Verified:** 2026-05-04T22:20:00Z
**Status:** passed
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths (ROADMAP Success Criteria)

| #   | Truth                                                                                                                        | Status     | Evidence                                                                                                                                                                                                  |
| --- | ---------------------------------------------------------------------------------------------------------------------------- | ---------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | Running `burrow completion bash` (and `zsh`, `fish`, `powershell`) prints a script that can be sourced or installed.         | VERIFIED   | All 4 templates exist (bash.sh 53L, zsh.zsh 52L, fish.fish 28L, powershell.ps1 30L); `bin/burrow completion bash` emits substantive script with `complete -F _burrow burrow`; PowerShell template emits `Register-ArgumentCompleter -CommandName burrow`; tests `TestCompletion_{Bash,Zsh,Fish,PowerShell}ScriptEmitted` PASS. |
| 2   | Tab-completing `burrow endpoints call <TAB>` suggests endpoint paths from local contract, no network, no credentials.       | VERIFIED   | `bin/burrow __complete endpoints` returns 202 lines from bundled contract; `bash.sh:48` shells out to `burrow __complete endpoints` for endpoint position; zsh/fish do likewise; `TestInternalComplete_NoNetworkNoCredentialAccess` proves no HTTP via panicTransport; `TestInternalComplete_StdoutOnlyNoStderrNotice` proves zero stderr noise. |
| 3   | Completion completes successfully in <200ms with networking blocked.                                                         | VERIFIED   | `TestCompletion_OfflineUnshareLatency_Bash` and `TestCompletion_OfflineUnshareLatency_InternalComplete` both PASS in 0.23-0.24s wall-clock total (build+invocation), with the per-invocation latency assertion `elapsed > 200*time.Millisecond` not triggered. Manual measurement: 3 runs at ~2ms each on dev host. |

**Score:** 3/3 truths verified

### Required Artifacts

| Artifact                                                       | Expected                                                                                  | Status     | Details                                                                                                                                                  |
| -------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ---------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/burrow/completion_cmd.go`                            | `completionCommand` + `internalCompleteCommand` factories with go:embed templates         | VERIFIED   | 152 lines, 2 factories, 4 `//go:embed templates/*`, sort.Strings ordering, `&sync.Once{}` + `io.Discard` on Resolve.                                       |
| `internal/burrow/templates/bash.sh`                            | Bash template with `complete -F _burrow burrow` + `__complete endpoints` callout         | VERIFIED   | 53 lines; both directives present; covers globals + per-subcommand flags + endpoint-path completion at COMP_CWORD==3.                                     |
| `internal/burrow/templates/zsh.zsh`                            | Zsh template with `compdef _burrow burrow` + dynamic path callout                         | VERIFIED   | 52 lines; `#compdef burrow`, `compdef _burrow burrow`, `compadd ${(f)"$(burrow __complete endpoints)"}` for dynamic paths.                                  |
| `internal/burrow/templates/fish.fish`                          | Fish template with `complete -c burrow` + endpoints subcommand clause                    | VERIFIED   | 28 lines; per-subcommand completes, global flags, lazy `(burrow __complete endpoints)` invocation under `__fish_seen_subcommand_from endpoints`.            |
| `internal/burrow/templates/powershell.ps1`                     | PowerShell template, NO `__complete` invocation (D-08)                                    | VERIFIED   | 30 lines; `Register-ArgumentCompleter -CommandName burrow`; grep count for `__complete` = 0 (D-08 enforced).                                              |
| `internal/cli/cli.go` (Hidden field)                           | `Hidden bool` field on `Command` + filter in `printRootHelp`                              | VERIFIED   | `Hidden bool` declared at L45; filter logic at L325 (grouped sections) and L343 (Other fallback).                                                          |
| `internal/burrow/completion_cmd_test.go`                       | 9 GREEN tests covering D-01..D-08                                                          | VERIFIED   | 279 lines; all 9 tests PASS (no skips); covers bash/zsh/fish/powershell emission, hidden-in-help, endpoints listing, placeholder preservation, no-network, no-stderr-notice. |
| `internal/burrow/completion_offline_test.go`                   | Linux-only `unshare -rn` test, <200ms budget                                              | VERIFIED   | 109 lines; `//go:build linux`; 2 tests both PASS in 0.23-0.24s; probe-then-skip protocol via `probeUnshare`; build helper isolated from latency assertion. |
| `internal/burrow/testdata/completion_test_contract.json`       | 5-endpoint offline contract fixture                                                        | VERIFIED   | 30 lines; `jq '.endpoints \| length' = 5`; covers account/storage/stream key_scope; 3 paths preserve `{paramName}` placeholders.                          |

### Key Link Verification

| From                          | To                                          | Via                                                | Status | Details                                                                                       |
| ----------------------------- | ------------------------------------------- | -------------------------------------------------- | ------ | --------------------------------------------------------------------------------------------- |
| `internal/burrow/app.go`      | `completionCommand` + `internalCompleteCommand` | `r.Commands = []*cli.Command{ ... completionCommand(a), internalCompleteCommand(a, deps) }` | WIRED  | app.go:129-130 registers both top-level commands; the runner routes `completion` and `__complete`. |
| `completion_cmd.go`           | `templates/*.{sh,zsh,fish,ps1}`             | `//go:embed templates/<file>` package-var bindings | WIRED  | 4 //go:embed directives at L20/23/26/29; bound to `bashTemplate`/`zshTemplate`/`fishTemplate`/`powershellTemplate`; emitted byte-for-byte via `io.WriteString(a.Out, tpl)`. |
| `completion_cmd.go`           | `contracts.Resolve`                         | `contracts.Resolve(ResolveOpts{Env, ConfigDir, NoticeOnce: &sync.Once{}, Stderr: io.Discard})` | WIRED  | L122-127: caller-private `*sync.Once{}` + `io.Discard` enforce D-04 stderr-purity.            |
| `bash.sh`/`zsh.zsh`/`fish.fish` | `burrow __complete endpoints`             | shell-out at TAB time (`compgen`, `compadd`, `complete -a`) | WIRED  | All 3 shell templates contain a `burrow __complete endpoints` callout; PowerShell intentionally does NOT (D-08). |
| `cli.go printRootHelp`        | `Command.Hidden`                            | grouped-loop skip + Other-fallback skip            | WIRED  | cli.go:325 and L343 both check `c.Hidden` before rendering. Verified runtime: `bin/burrow --help \| grep -c '__complete' = 0`. |

### Data-Flow Trace (Level 4)

| Artifact                              | Data Variable     | Source                                   | Produces Real Data | Status   |
| ------------------------------------- | ----------------- | ---------------------------------------- | ------------------ | -------- |
| `__complete endpoints` Run handler    | `contract.Endpoints` | `contracts.Resolve(...)` (bundled fallback or on-disk JSON) | Yes                | FLOWING  |
| `bin/burrow __complete endpoints`     | stdout lines      | `fmt.Fprintln(a.Out, p)` over sorted paths | Yes (202 lines from bundled contract) | FLOWING |
| `bin/burrow completion bash`          | stdout (script)   | `io.WriteString(a.Out, bashTemplate)` from go:embed | Yes (53 lines, real script) | FLOWING |

All wired artifacts that emit dynamic data are confirmed flowing — no hollow props, no static fallbacks.

### Behavioral Spot-Checks

| Behavior                                                          | Command                                                            | Result   | Status |
| ----------------------------------------------------------------- | ------------------------------------------------------------------ | -------- | ------ |
| Build cleanly                                                      | `go build ./...`                                                   | exit 0   | PASS   |
| Race-suite passes                                                  | `go test -count=1 -race ./...`                                     | all packages OK | PASS |
| Cross-platform build (Linux-only test gated by build constraint)  | `GOOS=darwin go build ./...` and `GOOS=windows go build ./...`     | both exit 0 | PASS |
| Bash script header sensible                                        | `bin/burrow completion bash \| head -1`                            | "# burrow bash completion script — generated by `burrow completion bash`" | PASS |
| Endpoint path count >= 80                                          | `bin/burrow __complete endpoints \| wc -l`                         | 202      | PASS   |
| __complete hidden from --help                                      | `bin/burrow --help \| grep -c '__complete'`                        | 0        | PASS   |
| PowerShell template excludes __complete (D-08)                    | `bin/burrow completion powershell \| grep -c '__complete'`         | 0        | PASS   |
| Completion latency well under 200ms                                | 3 timed runs of `bin/burrow __complete endpoints`                  | ~2ms each | PASS  |
| All 9 completion unit tests GREEN                                 | `go test -count=1 -run '^TestCompletion_\|^TestInternalComplete_' ./internal/burrow/...` | 11 PASS / 0 FAIL / 0 SKIP | PASS |
| Linux unshare offline tests PASS                                   | `go test -count=1 -run '^TestCompletion_OfflineUnshareLatency' ./internal/burrow/...` | 2 PASS in 0.24s/0.23s | PASS |
| gofmt clean                                                         | `gofmt -l completion_cmd.go completion_cmd_test.go completion_offline_test.go cli.go` | empty   | PASS |

### Requirements Coverage

| Requirement | Source Plan(s)        | Description                                                                                       | Status   | Evidence                                                                                                                            |
| ----------- | --------------------- | ------------------------------------------------------------------------------------------------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| COMP-01     | 04-00, 04-01          | `burrow completion bash\|zsh\|fish\|powershell` prints a static script suitable for sourcing.    | SATISFIED | All 4 leaf subcommands emit their embedded templates byte-for-byte; live tests for each shell pass; manual `bin/burrow completion bash` shows real script output. |
| COMP-02     | 04-00, 04-01          | Completions cover top-level subcommands, common flags, and contract-aware endpoint paths.        | SATISFIED | bash/zsh/fish templates encode globals + per-subcommand flags; `__complete endpoints` returns 202 contract paths offline; placeholders preserved verbatim. |
| COMP-03     | 04-00, 04-01, 04-02   | Completion subcommands strictly offline; verified by `unshare -n`-style test in <200ms.          | SATISFIED | panicTransport unit test (D-06) plus Linux `unshare -rn` process tests both PASS; latency well under 200ms.                          |
| TEST-08     | 04-00, 04-02          | Offline guarantee verified by a test that runs subcommand under blocked networking, <200ms.      | SATISFIED | `internal/burrow/completion_offline_test.go` (`//go:build linux`) implements `unshare -rn burrow ...` with `200*time.Millisecond` budget. |

No orphaned requirements. REQUIREMENTS.md table marks all four as Phase 4 / Complete.

### Anti-Patterns Found

| File                                                  | Line | Pattern        | Severity | Impact                                                                                  |
| ----------------------------------------------------- | ---- | -------------- | -------- | --------------------------------------------------------------------------------------- |
| `internal/burrow/completion_cmd_test.go`              | 16, 190, 214 | "placeholder" word | Info     | False positive — refers to `{paramName}` URL placeholders, a legitimate domain term in D-05. Not a stub. |

No TODO/FIXME/XXX/HACK markers. No `return nil`/`return []`/empty handler patterns. No `console.log`. All Run handlers have real bodies.

### Human Verification Required

The automated checks cover the entire goal. The two items below are NOT blockers — they are the manual maintainer smoke-tests already documented in `04-02-SUMMARY.md` for Phase 5 release prep, surfaced here for completeness.

1. **Interactive bash/zsh/fish smoke-test (Phase 5 prerequisite)**
   - **Test:** Source the emitted scripts in fresh interactive shells and tab-complete `burrow comp<TAB>`, `burrow completion <TAB>`, `burrow endpoints call <TAB>`.
   - **Expected:** Subcommand expansion, list of `bash zsh fish powershell`, list of bundled endpoint paths.
   - **Why human:** Real shells render TAB completion via the user-facing terminal; cannot be automated without a TTY simulator. Documented protocol exists in 04-02-SUMMARY.md.

2. **PowerShell smoke-test (Windows or pwsh-on-Linux)**
   - **Test:** `./bin/burrow completion powershell | Out-String | Invoke-Expression`, then tab-complete `burrow comp<TAB>` and `burrow completion <TAB>`.
   - **Expected:** Subcommand expansion + list of 4 shells. Endpoint completion intentionally absent (D-08).
   - **Why human:** Same as bash/zsh/fish — interactive shell test. Documented protocol exists in 04-02-SUMMARY.md.

### Gaps Summary

None. Phase 4 achieves its goal:

- All 4 shells receive a working completion script via `burrow completion <shell>`.
- bash/zsh/fish call `burrow __complete endpoints` lazily for endpoint-path completion against the local contract; PowerShell intentionally omits this per D-08.
- The `__complete` subcommand is hidden from `burrow --help` via the new `cli.Command.Hidden` field while remaining fully routable.
- Offline-by-construction is proven at two layers: a panicTransport unit test (in-process) and an `unshare -rn` Linux process test (kernel-level), both well under the 200ms budget (measured at ~2ms in this verification, with per-invocation latency assertions of ≤200ms in the test).
- All 4 phase requirements (COMP-01, COMP-02, COMP-03, TEST-08) are satisfied with concrete, verifiable evidence in production code and tests.

The remaining "human verification" items are the interactive shell smoke-tests for Phase 5 release prep, already documented in 04-02-SUMMARY.md — they are NOT gaps in this phase's deliverable.

---

_Verified: 2026-05-04T22:20:00Z_
_Verifier: Claude (gsd-verifier)_
