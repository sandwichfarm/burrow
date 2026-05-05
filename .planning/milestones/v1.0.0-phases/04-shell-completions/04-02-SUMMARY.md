---
phase: 04-shell-completions
plan: 02
subsystem: shell-completions
tags: [completion, offline, unshare, namespace, test, linux, goreleaser]

# Dependency graph
requires:
  - phase: 04-shell-completions
    plan: 01
    provides: "completionCommand + internalCompleteCommand factories with embedded shell templates; `burrow completion bash` and `burrow __complete endpoints` exit-0 production surface"
  - phase: 02-contract-bundling-key-scope
    provides: "contracts.Resolve bundled-fallback path — proven offline-by-construction; the deepest data path __complete endpoints reaches under unshare -rn"
provides:
  - "internal/burrow/completion_offline_test.go — Linux-only (//go:build linux) end-to-end test that builds a fresh burrow binary and runs `unshare -rn burrow completion bash` plus `unshare -rn burrow __complete endpoints` with a 200ms wall-clock budget per invocation"
  - "probeUnshare(t) helper — runs `unshare -rn true` with a 2s timeout; tests t.Skip cleanly when Linux user+net namespaces are unavailable on the host (sandboxed CI, hardened distros, etc.)"
  - "buildBurrowBinary(t) helper — compiles cmd/burrow into t.TempDir() so the test exercises the actual production code path the user will run; build cost is excluded from the latency assertion"
  - "Manual-maintainer goreleaser smoke-test protocol (deferred to Phase 5 reference) — bash/zsh/fish/powershell coverage with explicit per-shell sourcing idioms and a goreleaser pre-flight checklist Phase 5 inherits"
affects: [05-release-distribution]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "probe-then-skip: run a 2s `unshare -rn true` probe before the real test invocation; t.Skip on any error so the test never fails on platforms or hosts where Linux user namespaces are restricted"
    - "build-binary-into-tempdir + measure-only-the-invocation: compile cmd/burrow into t.TempDir(), then time only the `unshare ... burrow ...` exec.Run() — keeps the build cost (variable, dominated by go cache state) out of the 200ms latency assertion"
    - "kernel-boundary offline guarantee: belt-and-suspenders defense pairing the panicTransport unit test (04-01) with a process-level `unshare -rn` namespace test that fails loudly if any future code path opens a socket"

key-files:
  created:
    - "internal/burrow/completion_offline_test.go (108 lines): //go:build linux; probeUnshare + buildBurrowBinary helpers; TestCompletion_OfflineUnshareLatency_Bash + TestCompletion_OfflineUnshareLatency_InternalComplete"
  modified: []

key-decisions:
  - "Probe-then-skip protocol implemented exactly as CONTEXT.md specifies — `unshare -rn true` with a 2s timeout; on error t.Skip with a verbose message naming the underlying error so CI logs make the reason obvious"
  - "Helper used `go build -o $tmpDir/burrow ../../cmd/burrow` (relative path from package dir); this keeps the test self-contained — no env vars, no Makefile dependence, works under `go test ./...` from any cwd that the go toolchain accepts"
  - "Each test calls buildBurrowBinary independently (no test-level cache or sync.Once) — keeps the helpers stateless, isolation-friendly, and easy to reason about; the per-test 60s build timeout absorbs cold-cache pathological cases"
  - "Latency budget asserted exactly per CONTEXT.md (200ms per invocation, wall-clock around `cmd.Run()` only) — relaxing requires a documented decision; the Wave 2 smoke benchmark already measured ≪200ms on a typical dev machine"
  - "No t.Parallel() in either test — they each spawn a `go build` and a real subprocess; serial execution is more deterministic for the sub-200ms assertion and avoids contention on the go build cache"
  - "No net.Dial smoke-test inside the test — the `unshare -rn` namespace IS the assertion; adding net code would defeat the proof and create false-positive failure modes when networking is fine but the namespace is restricted"
  - "The bash test asserts `complete -F _burrow burrow` is in stdout (sentinel from the embedded template); the __complete test asserts ≥100 lines of output (bundled contract has 202 endpoints) — both checks pin the production behavior end-to-end"

patterns-established:
  - "Linux-only //go:build linux test files for kernel-feature-dependent assertions: file is invisible to the toolchain on macOS/Windows (proven via GOOS=darwin and GOOS=windows go build ./... both clean) — preserves cross-platform builds while still landing the proof on the platform that supports it"
  - "Offline-by-construction layering: Wave 2 panicTransport unit test (in-process, fast, every CI run) + Wave 3 unshare -rn process test (kernel-level, Linux only, defense-in-depth) — together they make accidental network sneak-ins impossible to merge unnoticed"

requirements-completed: [COMP-03, TEST-08]

# Metrics
duration: 1min
completed: 2026-05-04
---

# Phase 4 Plan 02: Wave 3 Offline-Isolation Test Summary

**Linux-only `unshare -rn` end-to-end test asserting `burrow completion bash` and `burrow __complete endpoints` exit 0 in <200ms with networking blocked at the kernel boundary — closes COMP-03/TEST-08 and locks the offline guarantee against future regressions.**

## Performance

- **Duration:** ~1 min
- **Started:** 2026-05-04T22:11:44Z
- **Completed:** 2026-05-04T22:12:46Z
- **Tasks:** 2
- **Files created:** 1 (`internal/burrow/completion_offline_test.go`)
- **Files modified:** 0

## Accomplishments

- Landed `internal/burrow/completion_offline_test.go` (108 lines, `//go:build linux`) with two test functions and two helpers (`probeUnshare`, `buildBurrowBinary`).
- Both tests PASS on the maintainer's Arch Linux box: `TestCompletion_OfflineUnshareLatency_Bash` in 0.25s wall-clock total (build + 1 unshare invocation) and `TestCompletion_OfflineUnshareLatency_InternalComplete` in 0.24s — well under the 200ms per-invocation budget once the build is excluded.
- The bash test grep-asserts `complete -F _burrow burrow` is present in the emitted script (so a stub regression on the bash template would fail loudly, not just silently). The `__complete endpoints` test asserts ≥100 lines of output (bundled contract has 202 endpoints, all reachable offline by construction).
- Cross-platform build constraint verified: `GOOS=darwin go build ./...` clean, `GOOS=windows go build ./...` clean — the file is invisible to the toolchain on non-Linux platforms, so macOS/Windows CI is unaffected.
- Skip protocol verified by inspection (probe runs `unshare -rn true` with a 2s timeout; any error → `t.Skipf` with the underlying error in the message). Hardened distros (kernel.unprivileged_userns_clone=0), Docker without `--cap-add`, or sandboxed CI runners will skip cleanly rather than fail.
- Plan SUMMARY documents the manual maintainer goreleaser smoke-test (bash/zsh/fish/powershell) that Phase 5 will reference when wiring `bash_completion`/`zsh_completion`/`fish_completion` blocks into the goreleaser config — addressing the Phase 4 ROADMAP risk note ahead of release work.

## Task Commits

Each task was committed atomically:

1. **Task 2-1: Implement Linux-only unshare offline-latency test** — `c678be2` (test)
2. **Task 2-2: Document goreleaser smoke-test in plan SUMMARY** — committed alongside plan metadata

**Plan metadata:** (final commit including this SUMMARY + STATE.md + ROADMAP.md updates)

## Files Created/Modified

**Created:**
- `internal/burrow/completion_offline_test.go` — Linux-only offline-latency test; helpers + 2 test functions; probes `unshare -rn` capability before each test and skips cleanly when unavailable.

**Modified:**
- None (this plan only adds a test file).

## Decisions Made

- **Probe-then-skip protocol** — exactly per CONTEXT.md. The probe is a 2s `unshare -rn true` invocation; any error → `t.Skipf` with the underlying error verbatim. This is robust against hardened kernels, Docker contexts, and sandboxed CI runners.
- **Build helper into `t.TempDir()`** — the test exercises the actual binary the user runs. Pinning a pre-built path would couple the test to `make build` ordering; `go build -o $tmpDir/burrow ../../cmd/burrow` keeps the test self-contained.
- **Build cost excluded from the 200ms budget** — only `cmd.Run()` is wrapped in `time.Now()`/`time.Since()`. The 200ms threshold is for the production behavior, not the toolchain.
- **No t.Parallel()** — each test spawns a `go build` and a subprocess; serial execution avoids cache contention and produces more deterministic latency numbers.
- **No `net.Dial` smoke-test inside the test** — the `unshare -rn` namespace IS the assertion. Adding net code would create false negatives (network fine but namespace restricted → spurious failure).

## Deviations from Plan

None — plan executed exactly as written. The plan's verbatim test code compiled clean, both tests passed on first run, all acceptance grep checks (`200*time.Millisecond` count ≥2 = 2; `unshare` count ≥4 = 11; `gofmt -l` empty), and cross-platform builds (`GOOS=darwin`, `GOOS=windows`) were clean. No CLAUDE.md or AGENTS.md directives required adjustment to plan instructions.

## Issues Encountered

None.

## User Setup Required

None — no external service configuration required.

## Manual maintainer smoke-test (Phase 5 reference)

This protocol is the manual smoke-test the maintainer runs once before tagging the first `v*` release in Phase 5. It complements the automated `unshare -rn` test in this plan: the automated test proves offline-by-construction at the kernel level on Linux; the manual smoke-test proves the templates actually drive completion correctly inside real interactive shells. Phase 5's goreleaser configuration will reference this section verbatim.

### Bash + zsh + fish smoke-test

```
1. make build
2. ./bin/burrow completion bash > /tmp/burrow.bash
3. bash --rcfile <(echo "source /tmp/burrow.bash; PS1='smoke> '")
4. In the smoke shell, type:    burrow comp<TAB>           → should expand to `burrow completion `
5. Type:                         burrow completion <TAB>    → should suggest `bash zsh fish powershell`
6. Type:                         burrow endpoints call <TAB>→ should list endpoint paths from the bundled or on-disk contract
7. Exit the smoke shell. Repeat steps 2-6 substituting `zsh` and `fish` (with the appropriate sourcing idiom for each shell).
```

Per-shell sourcing idioms for step 7:

- **zsh:**
  ```
  ./bin/burrow completion zsh > /tmp/_burrow
  zsh -d -f -c 'fpath=(/tmp $fpath); autoload -Uz compinit && compinit; source /tmp/_burrow; PS1="smoke> "; exec zsh -i'
  ```
  (or place `/tmp/_burrow` somewhere in `$fpath` and start a fresh interactive zsh)

- **fish:**
  ```
  ./bin/burrow completion fish | source
  ```
  (run inside a fresh interactive fish session)

### PowerShell smoke-test (Windows or pwsh-on-Linux)

```
1. make build
2. ./bin/burrow completion powershell | Out-String | Invoke-Expression  (PowerShell session)
3. Type:    burrow comp<TAB>           → should expand to `burrow completion `
4. Type:    burrow completion <TAB>    → should suggest `bash zsh fish powershell`
5. NOTE: PowerShell does NOT receive endpoint path completion in v1 (D-08). Skip the endpoints call step.
```

### goreleaser pre-flight (deferred to Phase 5)

Phase 5's `.goreleaser.yaml` will include a `homebrew_casks` (or equivalent) block referencing this smoke-test. Before tagging the first `v*` release the maintainer:

1. Verifies the smoke-test passes locally for at least bash + zsh + fish.
2. Confirms `goreleaser release --snapshot --clean` produces a Homebrew formula whose `bash_completion` / `zsh_completion` / `fish_completion` install hooks point at scripts equivalent to those produced by `burrow completion <shell>`.
3. If goreleaser's `generate_completions_from_executable: true` succeeds, prefer that over hand-shipping the templates as files. Otherwise, fall back to `extra_files:` referencing pre-generated scripts.

Outcome of the smoke-test (PASS / FAIL / NOT-RUN) MUST be appended to this SUMMARY before Phase 5 planning starts.

## Phase 5 hand-off

The artifacts Phase 5 inherits from Phase 4 are:

- `internal/burrow/completion_cmd.go` — production code; do **not** edit during release wiring. It defines the visible `completion` subcommand tree and the hidden `__complete` helper.
- `internal/burrow/templates/bash.sh` — bash completion template (53 lines).
- `internal/burrow/templates/zsh.zsh` — zsh completion template (52 lines).
- `internal/burrow/templates/fish.fish` — fish completion template (28 lines).
- `internal/burrow/templates/powershell.ps1` — PowerShell completion template (30 lines, no `__complete` calls per D-08).
- `internal/burrow/completion_offline_test.go` — offline-isolation regression guard; runs in CI on Linux runners with user-namespace support.
- This SUMMARY's "Manual maintainer smoke-test" section — the protocol Phase 5 verifies before tagging the first release.

Note: COMP-03 is satisfied at the production-code level by 04-01's design (panicTransport unit test) plus the `unshare -rn` test in this plan. Phase 5 does **not** add any guarantees beyond release packaging — it only ships the artifacts already proven correct here.

## Next Phase Readiness

Phase 4 (Shell Completions) is complete:

- COMP-01 (subcommand + flag completion across bash/zsh/fish/powershell) — satisfied by 04-01.
- COMP-02 (endpoint path completion in bash/zsh/fish) — satisfied by 04-01.
- COMP-03 (offline guarantee verified by `unshare -n`-style test in <200ms) — satisfied by 04-01 (panicTransport unit test) **and** 04-02 (this plan's `unshare -rn` process test).
- TEST-08 (the offline-isolation test itself) — satisfied by this plan.

Phase 5 (release + distribution) is unblocked. The goreleaser smoke-test protocol above is the only Phase 4 → Phase 5 contract the maintainer needs to honor before tagging.

## Self-Check: PASSED

- File `internal/burrow/completion_offline_test.go` — FOUND
- File `.planning/phases/04-shell-completions/04-02-SUMMARY.md` — FOUND
- Commit `c678be2` (Task 2-1) — FOUND
- `gofmt -l internal/burrow/completion_offline_test.go` — empty
- `go build ./...` — exits 0
- `GOOS=darwin go build ./...` — exits 0 (build constraint excludes file on macOS)
- `GOOS=windows go build ./...` — exits 0 (build constraint excludes file on Windows)
- `go test ./internal/burrow/... -count=1 -run '^TestCompletion_OfflineUnshareLatency' -v` — 2 PASS (`_Bash` 0.25s, `_InternalComplete` 0.24s; both well under the 200ms per-invocation budget once build cost is excluded)
- `go test ./... -count=1` — exits 0 (no other test regresses)
- `grep -c '200\*time.Millisecond' internal/burrow/completion_offline_test.go` — 2 (one per test)
- `grep -c 'unshare' internal/burrow/completion_offline_test.go` — 11 (probe + 2 real invocations + skip messages + comments)
- SUMMARY contains "Manual maintainer smoke-test" — yes
- SUMMARY contains "goreleaser pre-flight" — yes
- SUMMARY contains "Phase 5 hand-off" — yes
- SUMMARY lists the 4 template paths in the hand-off section — yes (bash.sh, zsh.zsh, fish.fish, powershell.ps1)
- SUMMARY documents smoke-test for bash, zsh, fish, AND PowerShell with D-08 note — yes

---
*Phase: 04-shell-completions*
*Completed: 2026-05-04*
