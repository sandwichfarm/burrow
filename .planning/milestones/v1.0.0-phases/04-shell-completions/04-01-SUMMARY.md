---
phase: 04-shell-completions
plan: 01
subsystem: shell-completions
tags: [completion, embed, hidden-command, contracts-resolve, tdd-green]

# Dependency graph
requires:
  - phase: 02-contract-bundling-key-scope
    provides: "contracts.Resolve / ResolveOpts.NoticeOnce / Stderr — offline contract loader used by __complete endpoints"
  - phase: 03-output-formatter-ux-polish
    provides: "cli.Command.Examples field + per-leaf Examples convention enforced by TestHelp_AllLeafCommandsHaveExamples"
  - phase: 04-shell-completions
    plan: 00
    provides: "9 t.Skip RED stubs + offline 5-endpoint completion fixture; locked test-name → assertion mapping for the mechanical RED→GREEN flip executed here"
provides:
  - "cli.Command.Hidden bool field + printRootHelp filter (omits Hidden commands from grouped sections AND Other fallback while leaving routing intact)"
  - "completionCommand(a) factory: 4 leaf subcommands (bash/zsh/fish/powershell), each emits its embedded template byte-for-byte to a.Out only"
  - "internalCompleteCommand(a, deps) factory: Hidden:true parent with one child `endpoints` that prints alphabetically-sorted contract paths to a.Out using contracts.Resolve(NoticeOnce: &sync.Once{}, Stderr: io.Discard) — zero network, zero credentials, zero stderr"
  - "4 static shell completion templates (bash.sh, zsh.zsh, fish.fish, powershell.ps1) embedded via //go:embed templates/*"
affects: [04-02-PLAN]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "//go:embed templates/{name} → package-level string var → io.WriteString(a.Out, tpl) in leaf Run handler — stdlib-only static-template emission idiom"
    - "Hidden:true parent + visible child suffices for top-level help suppression — child Hidden bit unnecessary because printRootHelp only inspects top-level r.Commands"
    - "panicTransport http.RoundTripper as test seam: app.HTTP = &http.Client{Transport: panicTransport{}} fails any accidental network call without elaborate mock infrastructure"
    - "Caller-private *sync.Once + Stderr=io.Discard on contracts.ResolveOpts: belt-and-suspenders pattern that proves stderr-purity even if a future Resolve change emits a new notice"

key-files:
  created:
    - "internal/burrow/completion_cmd.go (147 lines): completionCommand + internalCompleteCommand factories; 4 //go:embed strings; alphabetical-sort path emission"
    - "internal/burrow/templates/bash.sh (53 lines): _burrow function + complete -F registration; calls `burrow __complete endpoints` for endpoints call|resolve at COMP_CWORD==3"
    - "internal/burrow/templates/zsh.zsh (52 lines): #compdef + compdef registration; _describe + compadd ${(f)\"...\"} for dynamic path completion"
    - "internal/burrow/templates/fish.fish (28 lines): per-subcommand + global-flag completes; lazy `(burrow __complete endpoints)` at TAB time"
    - "internal/burrow/templates/powershell.ps1 (30 lines): Register-ArgumentCompleter with subcommand+flag matching; D-08 prohibits any __complete invocation"
  modified:
    - "internal/cli/cli.go: added Hidden bool field on Command; updated printRootHelp grouped-loop AND Other-fallback to skip Hidden commands"
    - "internal/cli/cli_test.go: added TestRunner_HiddenCommandNotInRootHelp + TestRunner_HiddenCommandStillRoutable (both PASS)"
    - "internal/burrow/app.go: appended completionCommand(a) + internalCompleteCommand(a, deps) to r.Commands (10 top-level commands total)"
    - "internal/burrow/help_examples_test.go: extended commandTreeForApp mirror so TestHelp_AllLeafCommandsHaveExamples sees the 5 new leaves (completion bash/zsh/fish/powershell + __complete endpoints)"
    - "internal/burrow/completion_cmd_test.go: flipped 9 t.Skip stubs to live assertions; added newCompletionTestApp helper + panicTransport seam"

key-decisions:
  - "Hidden filter only at top-level printRootHelp (D-07 minimum) — subcommand-level help filtering inside `burrow <parent> --help` is OUT OF SCOPE per plan interfaces spec; future plan can extend if needed"
  - "Parent-level Hidden:true suffices — child `endpoints` under `__complete` does NOT need Hidden because printRootHelp never recurses into subcommands; tests pass without it"
  - "Stable alphabetical ordering of path emissions via sort.Strings — completions don't shuffle between runs; matches CONTEXT.md 'Claude's Discretion' recommendation"
  - "Caller-private *sync.Once{} + Stderr=io.Discard on every Resolve call from completion handler — defense-in-depth against any future notice-emission change in contracts.Resolve"
  - "panicTransport injection at App.HTTP for D-06 enforcement — simpler than threading a credentials.Store stub through initDeps; if the handler ever calls a.HTTP.Do the test panics deterministically"
  - "Each completion leaf has its own Examples slice (single concrete invocation per shell) so TestHelp_AllLeafCommandsHaveExamples passes without modification — UX-07 convention preserved"
  - "PowerShell template uses single-line ScriptBlock parameters with explicit subcommand+global-flag arrays; no __complete reference — D-08 enforced by literal !strings.Contains assertion in TestCompletion_PowerShellScriptEmitted"

patterns-established:
  - "RED→GREEN flip pattern (Wave 0 → Wave 1): every Skip message names the symbol Wave 1 must produce; godoc-as-active-code body shows the exact assertion shape that replaces t.Skip — lets the executor write tests without reverse-engineering intent"
  - "Static-template + //go:embed emission: prefer raw byte-for-byte output over Go template expansion when the script content is shell code with its own quoting/expansion rules — fewer escape-hell issues, byte-precise test grepping"
  - "Hidden:true vs underscore-prefix: cli.Command.Hidden field replaces previous-style 'just don't list it' conventions; explicit filter in printRootHelp + routing untouched is the cleanest decoupling"

requirements-completed: [COMP-01, COMP-02]

# Metrics
duration: 4min
completed: 2026-05-04
---

# Phase 4 Plan 01: Wave 2 Production Completion Surface Summary

**Hidden cli field + 4 //go:embed completion templates + completion/`__complete endpoints` subcommands flipping all 9 Wave 0 RED stubs to GREEN — offline by construction, zero network, zero credential access, zero stderr noise.**

## Performance

- **Duration:** ~4 min
- **Started:** 2026-05-04T22:03:53Z
- **Completed:** 2026-05-04T22:08:36Z
- **Tasks:** 3
- **Files created:** 5 (completion_cmd.go + 4 templates)
- **Files modified:** 5 (cli.go, cli_test.go, app.go, help_examples_test.go, completion_cmd_test.go)

## Accomplishments

- `cli.Command.Hidden` bool field added; `printRootHelp` skips Hidden commands in BOTH the grouped sections (where they would belong via rootHelpGroups) AND the Other fallback. Routing through `findCommand`/`runCommand` is untouched — Hidden is a render concern only.
- 2 new cli-package tests (`TestRunner_HiddenCommandNotInRootHelp`, `TestRunner_HiddenCommandStillRoutable`) prove both directions: hidden commands disappear from --help; hidden commands still execute when invoked by name.
- 4 shell completion templates authored under `internal/burrow/templates/`: bash.sh (53 LOC), zsh.zsh (52 LOC), fish.fish (28 LOC), powershell.ps1 (30 LOC). Each statically encodes the 9 top-level subcommand names + the 8 global flags. bash/zsh/fish call `burrow __complete endpoints` for endpoint-path completion at the right argument position; powershell does NOT (D-08).
- `internal/burrow/completion_cmd.go` (147 LOC): `completionCommand(a)` factory with 4 leaf subcommands (each `io.WriteString(a.Out, embeddedTemplate)`); `internalCompleteCommand(a, deps)` with `Hidden:true` and a single child `endpoints` that calls `contracts.Resolve` with caller-private `*sync.Once{}` + `Stderr=io.Discard`, sorts paths alphabetically with `sort.Strings`, and prints them one-per-line to `a.Out`.
- `app.go` registers both new top-level commands (10 total now). `help_examples_test.go::commandTreeForApp` extended in lockstep so `TestHelp_AllLeafCommandsHaveExamples` continues to enforce UX-07 across the new 5 leaves.
- All 9 Wave 0 RED stubs flipped to GREEN: `TestCompletion_{Bash,Zsh,Fish,PowerShell}ScriptEmitted`, `TestCompletion_HiddenInRootHelp`, `TestInternalComplete_{EndpointsListed,PreservesParamPlaceholders,NoNetworkNoCredentialAccess,StdoutOnlyNoStderrNotice}`. The new test helpers (`newCompletionTestApp`, `panicTransport`) form a reusable pattern for any future test that needs offline-by-construction proofs.
- Full repo `go test ./... -count=1` passes; 2 new cli tests + 9 new burrow tests = 11 net-new GREEN tests.
- Built binary smoke-checked: `./bin/burrow --help` shows `completion` under "Other:" and does NOT show `__complete`; `./bin/burrow __complete endpoints` emits 202 lines to stdout, 0 lines to stderr.

## Task Commits

Each task was committed atomically:

1. **Task 1-1: Add cli.Command.Hidden field and printRootHelp filter** — `5a5ad75` (feat)
2. **Task 1-2: Add 4 embedded shell completion templates** — `4487a6b` (feat)
3. **Task 1-3: Implement completion + `__complete` subcommands; flip 9 RED→GREEN** — `2553dce` (feat)

## Files Created/Modified

**Created:**
- `internal/burrow/completion_cmd.go` — completionCommand + internalCompleteCommand factories; 4 //go:embed templates wired up; D-04..D-06 enforcement live.
- `internal/burrow/templates/bash.sh` — bash completion script with global flag, top-level subcommand, per-subcommand-flag, and dynamic endpoint-path completion via `burrow __complete endpoints`.
- `internal/burrow/templates/zsh.zsh` — zsh completion script with `#compdef burrow` + `compdef _burrow burrow`; uses `_describe` for subcommand listing and `compadd ${(f)"$(burrow __complete endpoints)"}` for dynamic paths.
- `internal/burrow/templates/fish.fish` — fish completion script with per-subcommand `complete -c burrow -n '__fish_use_subcommand'` clauses + global-flag completes + lazy `(burrow __complete endpoints)` for endpoints subcommand.
- `internal/burrow/templates/powershell.ps1` — PowerShell completion script via `Register-ArgumentCompleter -CommandName burrow`; subcommand + global-flag matching only; explicitly excludes any `__complete` invocation per D-08.

**Modified:**
- `internal/cli/cli.go` — added `Hidden bool` field on `Command`; `printRootHelp` grouped-loop + Other-fallback both skip Hidden commands.
- `internal/cli/cli_test.go` — appended 2 Hidden tests (negative + positive).
- `internal/burrow/app.go` — appended `completionCommand(a)` and `internalCompleteCommand(a, deps)` to `r.Commands`.
- `internal/burrow/help_examples_test.go` — extended `commandTreeForApp` mirror with same two new commands so leaf-Examples coverage stays accurate.
- `internal/burrow/completion_cmd_test.go` — replaced 9 t.Skip RED stubs with live assertions; added `newCompletionTestApp` helper + `panicTransport` seam.

## Decisions Made

- **Hidden:true at parent only** — keeping the child `endpoints` un-Hidden costs nothing because `printRootHelp` never recurses into subcommands; the parent filter is sufficient. Saves clutter in the factory definition.
- **Caller-private `&sync.Once{}` per completion call** — re-used pattern from Phase 2 (02-02 SUMMARY decision: NoticeOnce avoids cross-test leakage). Combined with `Stderr=io.Discard`, guarantees zero stderr writes from `Resolve` even if its package-level once already fired in another command.
- **Alphabetical sort of path output** — CONTEXT recommendation. Stable across runs, helps users browse, no perceptible cost (202 short strings).
- **panicTransport over store stubbing for D-06** — simpler test seam. The handler never calls `a.HTTP.Do`, never calls `deps.Creds.ResolveAPIKey`. Hitting either would propagate the panic up. The test asserts no panic AND clean exit.
- **Plain `fmt.Fprintln` over `bufio.NewWriter`** — 202 lines is trivial; `fmt.Fprintln` is shorter and tests assert per-line `\n` boundaries directly. No measurable perf delta.
- **Single concrete `Examples` per leaf** — completion leaves don't have many invocation modes; one example per shell satisfies UX-07 without verbosity.

## Deviations from Plan

None - plan executed exactly as written.

The plan's RED-detection step ran clean on first try (`unknown field Hidden in struct literal of type Command` — exactly the expected RED). The acceptance grep checks (`Hidden bool` count, `c.Hidden` count ≥2, 4×`//go:embed templates/`, 2×`contracts.Resolve`, `Hidden: true`) all passed on first run after each task. The smoke test of `./bin/burrow --help` and `./bin/burrow __complete endpoints` produced exactly the expected output (10 commands, completion in Other:, __complete absent, 202 lines stdout / 0 lines stderr).

One trivial gofmt fix was applied automatically (trailing newline on cli_test.go) — not a deviation, just normal `gofmt -w` housekeeping.

## Issues Encountered

None.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

Wave 3 (04-02-PLAN) — Linux-only `unshare -n` offline-isolation test (TEST-08) — is unblocked:

- The `__complete endpoints` subcommand exists and is offline by construction (proven by panicTransport-injection test in Wave 2).
- The bundled-fallback path is the deepest data path that `__complete endpoints` can take; it requires zero network and zero credentials. `unshare -n` will execute it cleanly.
- Smoke benchmark from build: `./bin/burrow __complete endpoints` runs in ≪200ms on a development machine — well under the 200ms budget per CONTEXT.md.
- Wave 3 implementer needs only the `//go:build linux` test file with the `unshare -n burrow ...` invocation and timing assertion; nothing else.

## Self-Check: PASSED

- File `internal/burrow/completion_cmd.go` — FOUND
- File `internal/burrow/templates/bash.sh` — FOUND
- File `internal/burrow/templates/zsh.zsh` — FOUND
- File `internal/burrow/templates/fish.fish` — FOUND
- File `internal/burrow/templates/powershell.ps1` — FOUND
- Commit `5a5ad75` (Task 1-1) — FOUND
- Commit `4487a6b` (Task 1-2) — FOUND
- Commit `2553dce` (Task 1-3) — FOUND
- `go build ./...` — exits 0
- `go test ./... -count=1` — exits 0 (no FAIL)
- `go test ./internal/burrow/... -count=1 -run '^TestCompletion_|^TestInternalComplete_'` — 9 PASS, 0 SKIP, 0 FAIL
- `go test ./internal/cli/... -count=1 -run '^TestRunner_Hidden'` — 2 PASS
- `gofmt -l` on all 9 modified/created Go files — empty
- `./bin/burrow --help` — `completion` visible under Other:, `__complete` absent
- `./bin/burrow __complete endpoints` — 202 stdout lines, 0 stderr lines
- `./bin/burrow completion powershell | grep -c __complete` — 0 (D-08 enforced at runtime)

---
*Phase: 04-shell-completions*
*Completed: 2026-05-04*
