---
phase: 05-oss-hygiene-release-cicd
plan: 08
subsystem: infra
tags: [manpages, mango, roff, makefile, build-tooling]

# Dependency graph
requires:
  - phase: 05-oss-hygiene-release-cicd
    provides: "Plan 05-06 pinned muesli/mango v0.2.0, muesli/mango-cobra v1.3.0, muesli/roff v0.1.0 as build-time-only direct deps via tools.go //go:build tools — those imports are now consumed by cmd/burrow-manpages/main.go"
provides:
  - "cmd/burrow-manpages generator binary using muesli/mango + muesli/roff to render man/man1/burrow.1 from the burrow CLI command tree"
  - "(*App).Commands() and (*App).buildCommands(deps) accessors on internal/burrow.App for static command-tree introspection without invoking runtime closures"
  - "make manpages Makefile target with idempotent file rule ($(MAN_FILE) re-runs only when generator source changes)"
  - "make clean-manpages target for maintainer cleanup of generated manpage output"
  - "MAN_DIR / MAN_FILE Makefile vars (overridable so goreleaser pre-build hook can pipe to a different location)"
  - "Verified runtime invariant: cmd/burrow's import closure remains free of muesli/* — `go list -deps ./cmd/burrow | grep -c muesli` returns 0 even with the new generator in the workspace"
  - "Foundation for Plan 05-09 .goreleaser.yaml pre-build hook (`make manpages` produces deterministic roff bundled into release archives)"
affects: [05-09]

# Tech tracking
tech-stack:
  added:
    - "(no new go.mod entries — consumed mango/roff already pinned in 05-06)"
  patterns:
    - "Build-time-only generator binary pattern: cmd/<name>/main.go imports build-tagged deps, lives outside cmd/burrow's import closure, invoked via Makefile target"
    - "Deterministic manpage generation via fixedTimeBuilder wrapper: mango's internal time.Now() call is intercepted by embedding *roff.Document and overriding Heading() with a pinned timestamp — preserves byte-identical output across runs"
    - "App.Commands() static-introspection accessor: (*App).buildCommands(appDeps{}) is safe because Run/Flags closures don't deref deps until invoked, so manpage generator reads Name/Summary/Usage/Examples without spinning up file/credential/HTTP infrastructure"

key-files:
  created:
    - cmd/burrow-manpages/main.go
    - .planning/phases/05-oss-hygiene-release-cicd/05-08-SUMMARY.md
  modified:
    - internal/burrow/app.go
    - Makefile
    - .gitignore

key-decisions:
  - "Used mango.NewManPage + mango.NewCommand + custom fixedTimeBuilder wrapper instead of walking roff directly. mango handles synopsis/options/commands section ordering and bold/italic typography for free; the wrapper only intercepts Heading() to make output deterministic. ~30 lines saved over a hand-rolled roff walker, and the resulting roff is the canonical mango shape that `man` renderers expect."
  - "Added (*App).Commands() public accessor and refactored Run() command-tree construction into (*App).buildCommands(deps). Production Run() path is unchanged; the generator can read static metadata with a zero appDeps{} because closures don't fire until cli.Runner invokes them. Keeps the manpage in sync with the actual CLI without duplicating the command list."
  - "Pinned fixedDate=2026-05-05 and fixedVersion=1.0.0 as constants in main.go rather than reading from BUILD env or git. The manpage timestamp is the manpage author date, not the build date — and a stale timestamp is harmless. Pinning beats reading $(date) which would re-break idempotency."
  - "Filtered Hidden cli.Commands (e.g., __complete) from the manpage output. They remain routable but should never appear in user-facing documentation — same predicate the existing root help uses."
  - "Gitignored /man/ rather than committing the generated burrow.1. The file is a build artifact regenerated on every `make manpages` invocation and bundled into release archives by goreleaser (Plan 09); committing it would create dirty git diffs whenever a maintainer regenerates locally."

patterns-established:
  - "Build-time-only generator: cmd/burrow-manpages/ imports muesli/mango directly (not blank-import-via-tools.go); the //go:build tools constraint on tools.go from Plan 06 keeps them OUT of cmd/burrow's runtime closure, but cmd/burrow-manpages IS allowed to consume them at run time because it itself is a build-time tool. Verify with go list -deps ./cmd/burrow | grep -c muesli (must be 0)."
  - "Deterministic mango output: wrap roff.NewDocument() with a Builder that intercepts Heading(section, title, description, ts time.Time) and substitutes a pinned timestamp before delegating to the embedded *roff.Document. mango's other Builder methods are forwarded via Go's method promotion."
  - "Static command-tree introspection: when a CLI builds commands as struct literals (Name/Summary/Usage/Examples set at construction; Run/Flags as closures), pass a zero deps struct to the constructor — the closures capture the zero deps but only deref them when invoked. Lets external tools (manpage generator, completion script renderer, doc generators) read CLI metadata without bringing up runtime infra."

requirements-completed: [REL-07]

# Metrics
duration: 3 min
completed: 2026-05-05
---

# Phase 5 Plan 8: Manpage Generator + Make Target Summary

**`make manpages` produces a deterministic man/man1/burrow.1 roff manpage from the burrow CLI command tree via a tiny `cmd/burrow-manpages` generator using muesli/mango + roff.**

## Performance

- **Duration:** 3 min
- **Started:** 2026-05-05T10:10:30Z (approx — based on previous commit timestamp)
- **Completed:** 2026-05-05T10:13:42Z
- **Tasks:** 2 / 2
- **Files modified:** 4 (1 created: cmd/burrow-manpages/main.go; 3 modified: internal/burrow/app.go, Makefile, .gitignore)

## Accomplishments

- Closed REL-07: `make manpages` produces a roff manpage that goreleaser (Plan 09) can plug into a pre-build hook so every release archive ships with `man/man1/burrow.1`.
- Verified byte-deterministic output: two consecutive `go run ./cmd/burrow-manpages` invocations produce identical SHA — idempotency invariant held under both direct invocation and `make manpages` re-runs (file rule rebuild test).
- Preserved runtime closure invariant: `go list -deps ./cmd/burrow | grep -c muesli` returns 0 even with the new generator in the workspace; v1 binary remains stdlib + golang.org/x/net only.
- Added `(*App).Commands()` accessor on internal/burrow without restructuring production code: refactored Run()'s 11-line struct-literal command list into `r.Commands = a.buildCommands(deps)` and exposed `Commands()` as the static-introspection entry point.
- Full test suite green (12 packages, 0 failures); `make build` and `make test` continue to work unchanged.

## Task Commits

Each task was committed atomically:

1. **Task 1: Write cmd/burrow-manpages/main.go — generator binary using mango/roff** — `79d7e10` (feat)
2. **Task 2: Add `make manpages` target to Makefile** — `c6a123b` (feat)

**Plan metadata:** to be appended at SUMMARY commit (this commit).

## Files Created/Modified

- `cmd/burrow-manpages/main.go` (NEW) — Build-time generator binary. Imports muesli/mango + muesli/roff + internal/burrow + internal/cli. Walks `app.Commands()`, registers each non-Hidden top-level command (and one level of subcommands) as a `mango.Command`, and emits roff to stdout via a `fixedTimeBuilder` wrapper that pins the title-heading timestamp to 2026-05-05. Includes prose sections: long description, environment variables (12 vars including BUNNY_API_KEY, BURROW_CONFIG_DIR, BURROW_CREDENTIAL_STORE, NO_COLOR, etc.), files (config/credentials/scrape-queue paths), reporting bugs, see also, author, copyright.
- `internal/burrow/app.go` (MODIFIED) — Added `(*App).buildCommands(deps appDeps) []*cli.Command` factored out of `Run()`'s command-construction block, plus public `(*App).Commands()` that calls `buildCommands(appDeps{})` for static introspection. Run()'s body now uses `r.Commands = a.buildCommands(deps)` — production behavior unchanged.
- `Makefile` (MODIFIED) — Added MAN_DIR ?= man/man1 and MAN_FILE = $(MAN_DIR)/burrow.1 vars, manpages and clean-manpages phony targets, and a file rule `$(MAN_FILE): cmd/burrow-manpages/main.go` that mkdir -p's MAN_DIR and pipes `go run ./cmd/burrow-manpages` to $@. Existing build/test/coverage/install targets preserved verbatim.
- `.gitignore` (MODIFIED) — Added `/man/` to keep the generated manpage out of source control (it's a build artifact regenerated by `make manpages` and bundled into release archives by goreleaser).

## Decisions Made

- **Used mango with a fixedTimeBuilder wrapper instead of hand-rolling roff.** mango's `ManPage.Build()` calls `time.Now()` at line 216 of mango.go, which would break idempotency (different timestamp every run = different roff output = dirty git diff for goreleaser pre-build hook). Wrapping `*roff.Document` with a struct that overrides `Heading(section, title, description, _ time.Time)` and substitutes a pinned timestamp keeps the rendering inside mango's structured output (proper SH/SS/TP nesting, automatic bold/italic typography) while making output byte-deterministic. The wrapper is 4 lines plus a 1-line struct.
- **Refactored command-tree construction in app.go rather than declaring the command list literally in main.go.** Plan offered both options; the refactor is 8 lines (extract function + add public accessor) and keeps the manpage in lock-step with the actual CLI. Declaring the list literally would require a sync invariant ("update both files when adding a command") which is exactly the kind of footgun a manpage is supposed to prevent.
- **Pinned fixedDate=2026-05-05 and fixedVersion=1.0.0 as compile-time constants in main.go.** The roff title heading's timestamp is the *manpage author date*, not the build date — pinning a literal beats reading `$(shell date)` which would re-break idempotency. Stale dates are harmless; bumped manually at v1 tag time.
- **Filtered Hidden cli.Commands from the manpage.** `__complete` (the shell-completion callback added in Plan 04-01) is routable but Hidden=true and must not appear in user-facing docs — same predicate the existing root help renderer in cli.go uses (placed[n] && c.Hidden filter).
- **Gitignored /man/ rather than committing burrow.1.** The file is a build artifact regenerated by `make manpages` and bundled into release archives by goreleaser. Committing would create dirty git diffs whenever a maintainer regenerates locally; goreleaser's pre-build hook will run `make manpages` on every release tag.

## Deviations from Plan

None - plan executed substantively as written. The plan's body sketched two implementation paths (mango-first vs hand-rolled roff) and explicitly delegated the choice to the executor based on whether mango handles two-level subcommands cleanly. mango's `Command.AddCommand` API made the mango-first path the obvious win.

The plan also flagged uncertainty about whether `app.Commands()` could be exposed without restructuring — the refactor turned out to be 8 lines (extract function + add public method) with zero runtime-behavior change, which is well below the "minimal change" bar the plan set.

The only meaningful design choice the plan didn't specify was the `fixedTimeBuilder` wrapper (mango's internal `time.Now()` call would have broken idempotency). The wrapper is 4 lines and self-documents via a doc comment pointing at mango.go:216.

## Issues Encountered

None — both tasks completed cleanly on the first attempt. Single iteration loop:
1. Wrote main.go importing mango + roff + internal/burrow.
2. `go build ./cmd/burrow-manpages` → exit 0.
3. `go run ./cmd/burrow-manpages` → roff emitted to stdout.
4. Idempotency check: ran twice, diffed → identical.
5. Wrote Makefile target.
6. `make manpages` → file rule fired, $(MAN_FILE) created.
7. `make build && make test` → still pass (regression check).

## Deferred Issues

None. The plan's verification section flagged a manual `man -l man/man1/burrow.1` smoke test as "if `man` is available" — neither `man` nor `mandoc` is installed on this development host, so the smoke test was skipped (per plan's contingency wording). The roff is structurally correct: starts with `.TH BURROW 1 "2026-05-05" "burrow" "Bunny.net CLI"`, contains `.SH NAME`/`.SH SYNOPSIS`/`.SH DESCRIPTION`/`.SH COMMANDS`/`.SH ENVIRONMENT VARIABLES`/`.SH FILES`/`.SH REPORTING BUGS`/`.SH SEE ALSO`/`.SH AUTHOR`/`.SH COPYRIGHT` sections, and renders proper `.TP` tagged paragraphs for each command. Plan 09's release workflow will smoke-test on actual macOS/Linux runners that have `man` installed.

## User Setup Required

None — no external service configuration required for build-time manpage generation.

## Next Phase Readiness

- **05-09 unblocked:** Plan 05-09 (`.goreleaser.yaml`) can wire `make manpages` into a goreleaser pre-build hook (`hooks.before` block) so every release archive ships with `man/man1/burrow.1`. The output is byte-deterministic, so the hook never produces a "manpage drifted" workflow failure.
- **05-10 unblocked:** Plan 05-10 (release workflow / TEST-10) is independent of manpage state; its drift-detection guard fires on tagged releases.
- **Runtime closure invariant preserved:** `go list -deps ./cmd/burrow | grep -c muesli` returns 0; v1 binaries remain stdlib + golang.org/x/net only. The new cmd/burrow-manpages binary is a build-time tool and intentionally lives outside the production closure.

## Self-Check: PASSED

Verified before SUMMARY commit:

- `[ -f cmd/burrow-manpages/main.go ]` → FOUND
- `git log --oneline 79d7e10` → FOUND (feat(05-08): add cmd/burrow-manpages generator binary)
- `git log --oneline c6a123b` → FOUND (feat(05-08): add make manpages target)
- `grep -q "github.com/muesli/mango" cmd/burrow-manpages/main.go` → PASS
- `grep -q "github.com/sandwich/burrow/internal/burrow" cmd/burrow-manpages/main.go` → PASS
- `grep -q "BUNNY_API_KEY" cmd/burrow-manpages/main.go` → PASS (env vars section populated)
- `go build ./...` → exit 0
- `go vet ./...` → exit 0
- `go test -count=1 ./...` → exit 0 (12 packages, 0 failures)
- `gofmt -l cmd/burrow-manpages/main.go internal/burrow/app.go` → empty
- `make manpages && test -f man/man1/burrow.1` → exit 0
- `head -1 man/man1/burrow.1 | grep -q "^\.TH"` → PASS
- Idempotency check: `make manpages; cp burrow.1 prev; rm burrow.1; make manpages; diff prev burrow.1` → identical
- `go list -deps ./cmd/burrow | grep -c muesli` → 0 (runtime closure invariant intact)

---

*Phase: 05-oss-hygiene-release-cicd*
*Completed: 2026-05-05*
