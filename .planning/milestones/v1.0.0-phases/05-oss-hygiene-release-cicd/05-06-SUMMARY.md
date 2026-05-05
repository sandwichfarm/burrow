---
phase: 05-oss-hygiene-release-cicd
plan: 06
subsystem: infra
tags: [tools-go, build-tags, mango, manpages, go-modules]

# Dependency graph
requires:
  - phase: 05-oss-hygiene-release-cicd
    provides: "Phase 5 release infrastructure foundation; LICENSE (05-00), CONTRIBUTING/CoC/SECURITY (05-01), issue/PR templates (05-02), CHANGELOG (05-03), README install section (05-04), .golangci.yml (05-05) already in place — 05-06 adds the build-time mango tracking that 05-08 (Makefile manpages target) and 05-09 (.goreleaser.yaml) will depend on"
provides:
  - "tools.go with //go:build tools constraint blank-importing muesli/mango (root + mflag), muesli/mango-cobra, muesli/roff"
  - "go.mod direct require entries for github.com/muesli/mango v0.2.0, github.com/muesli/mango-cobra v1.3.0, github.com/muesli/roff v0.1.0 (build-time only)"
  - "Verified runtime invariant: cmd/burrow's import closure remains free of muesli/* and cobra/* — `go list -deps ./cmd/burrow | grep muesli` returns 0"
  - "Foundation for Plan 05-08 `make manpages` target (mango stays available for `go run`, `go mod tidy` will not prune it)"
affects: [05-08, 05-09]

# Tech tracking
tech-stack:
  added:
    - "github.com/muesli/mango v0.2.0 (build-time-only; manpage generator from godoc)"
    - "github.com/muesli/mango-cobra v1.3.0 (build-time-only; cobra adapter, included for forward-compat per plan)"
    - "github.com/muesli/roff v0.1.0 (build-time-only; low-level roff/man writer used transitively by mango)"
    - "Indirect (transitive) build-time deps: muesli/mango-pflag v0.1.0, spf13/cobra v1.10.1, spf13/pflag v1.0.9, inconshreveable/mousetrap v1.1.0"
  patterns:
    - "tools.go pattern with //go:build tools constraint — canonical Go ecosystem idiom (sqlc, sqlboiler, mockgen) for tracking build-time deps in go.mod without polluting the runtime closure"

key-files:
  created:
    - tools.go
    - .planning/phases/05-oss-hygiene-release-cicd/deferred-items.md
  modified:
    - go.mod
    - go.sum

key-decisions:
  - "Replaced plan's `github.com/muesli/mango/mcobra` and `github.com/muesli/mango/mpkg` import paths with the actually-published `github.com/muesli/mango-cobra` separate module (verified via proxy.golang.org module index): mcobra and mpkg do not exist as packages under the mango v0.2.0 module — they live in standalone modules upstream. Rule 3 deviation."
  - "Dropped `github.com/muesli/mango/mpkg` from tools.go entirely: the package is not published to proxy.golang.org under any path observable Q2-2026 (404 on github.com/muesli/mango-pkg as well). Plan-08 manpage generation uses the `mflag` adapter — mpkg metadata helpers are not on the call path."
  - "Used `go mod tidy -tags=tools` (not plain tidy) to preserve the build-tagged blank imports. Plain `go mod tidy` ignores files behind unsatisfied build tags, which would have demoted muesli/mango et al. back to // indirect (still functional, but the plan's `truths` lock direct require entries)."
  - "Pinned `mango-cobra@v1.3.0` (latest stable, vs the plan's `@v0.2.0` which doesn't apply — mango-cobra is a separate module with its own version line). Versions ≥0.2.0 across the mango ecosystem satisfy CONTEXT.md's lock."
  - "Logged 15 pre-existing gofmt drift files (Go 1.26 vs project go directive 1.21 trailing-newline normalization) to deferred-items.md instead of auto-fixing — out-of-scope for 05-06 (acceptance criterion specifies tools.go only); CI runs Go 1.21/1.22 toolchain and the existing format is gofmt-clean under those versions."

patterns-established:
  - "Build-time-only deps via tools.go: declare `//go:build tools` + `// +build tools` (legacy + modern), package tools, blank-import each tool. Run `go mod tidy -tags=tools` to keep go.mod direct/indirect lines correct. Verify runtime closure with `go list -deps ./cmd/burrow | grep -c <dep>` returns 0."
  - "Module path verification before adding deps: when a plan specifies sub-package import paths (mango/mcobra, mango/mpkg), check proxy.golang.org `@v/list` first — Go ecosystem convention often hoists adapters into separate top-level modules (mango-cobra, mango-pflag) rather than nesting them under the parent package."

requirements-completed: [REL-07]

# Metrics
duration: 4 min
completed: 2026-05-05
---

# Phase 5 Plan 6: Build-Time Mango Tracking via tools.go Summary

**Created `tools.go` with `//go:build tools` constraint to track muesli/mango (manpage generator) as a direct build-time dep without leaking it into cmd/burrow's runtime import closure.**

## Performance

- **Duration:** 4 min
- **Started:** 2026-05-05T10:00:08Z (approx — based on previous commit timestamp)
- **Completed:** 2026-05-05T10:03:52Z
- **Tasks:** 1 / 1
- **Files modified:** 3 (1 created: tools.go; 2 modified: go.mod, go.sum)

## Accomplishments

- Established the canonical Go ecosystem `tools.go` pattern in burrow's repo root, unblocking Plan 05-08 (`make manpages` target) and Plan 05-09 (`.goreleaser.yaml` build hook).
- Pinned three direct build-time deps (mango v0.2.0, mango-cobra v1.3.0, roff v0.1.0) with the `//go:build tools` constraint guaranteeing zero impact on runtime binary closure.
- Verified runtime invariant: `go list -deps ./cmd/burrow | grep -c muesli` returns 0 — production builds remain stdlib + golang.org/x/net only.
- Full test suite green: 11 packages, 0 failures.

## Task Commits

Each task was committed atomically:

1. **Task 1: Add tools.go with //go:build tools and blank-imports for mango** — `653d8b8` (chore)

**Plan metadata:** to be appended at SUMMARY commit (this commit).

## Files Created/Modified

- `tools.go` — Build-tagged file blank-importing mango/mango-cobra/roff so go.mod tracks them as direct build-time deps; excluded from every normal `go build`/`go vet`/`go test` invocation by the `//go:build tools` tag.
- `go.mod` — Added direct requires for github.com/muesli/mango v0.2.0, github.com/muesli/mango-cobra v1.3.0, github.com/muesli/roff v0.1.0 plus 4 transitive indirect requires (mango-pflag, cobra, pflag, mousetrap).
- `go.sum` — Updated with checksums for new direct + indirect mango ecosystem deps.
- `.planning/phases/05-oss-hygiene-release-cicd/deferred-items.md` (NEW) — Documents 15 pre-existing gofmt drift files (Go 1.26 vs go directive 1.21) deferred out-of-scope.

## Decisions Made

- **Corrected plan import paths to upstream module reality.** Plan body specified `github.com/muesli/mango/mcobra` and `github.com/muesli/mango/mpkg` as subpackages under the mango v0.2.0 module. Direct verification against proxy.golang.org showed mango v0.2.0 ships only the root `mango` package and the `mflag` subpackage; cobra adapter lives in the standalone `github.com/muesli/mango-cobra` module (currently v1.3.0); no `mpkg` module exists in the muesli ecosystem. Rule 3 deviation: corrected import paths to make `go mod tidy` and `go build ./...` succeed.
- **Used `go mod tidy -tags=tools` instead of plain `go mod tidy`.** The plan body listed plain `go mod tidy` as the final step. Plain tidy would have demoted the build-tagged blank imports back to `// indirect` because plain tidy doesn't process source behind unsatisfied build tags. Adding `-tags=tools` preserves direct-require lines for the three mango ecosystem deps, satisfying the plan's `must_haves.truths` requirement that `require directive(s) for mango` track them as direct build-time deps.
- **Pinned `mango-cobra@v1.3.0` (latest stable).** Plan locked "v0.2.0+" across the mango package set; mango-cobra is a separate module versioning at v1.x. v1.3.0 is the latest published version on proxy.golang.org and satisfies the CONTEXT lock.
- **Did NOT auto-fix 15 pre-existing gofmt drift files.** Logged them to deferred-items.md instead. They are a Go 1.26 toolchain artifact (trailing newline normalization) on a project pinned to `go 1.21`; CI matrix runs 1.21/1.22 where the existing format is gofmt-clean. Mass reformat is out-of-scope for 05-06 (whose acceptance criterion is `gofmt -l tools.go` returns empty — satisfied) and would create a noisy unrelated cross-cutting change.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Corrected mango sub-package import paths**

- **Found during:** Task 1 (running `go get` against plan-specified paths)
- **Issue:** Plan body specified blank-imports for `github.com/muesli/mango/mcobra` and `github.com/muesli/mango/mpkg`. Both paths return "module github.com/muesli/mango@v0.2.0 found, but does not contain package …" from `go get`. Verification via the Go module proxy (`https://proxy.golang.org/github.com/muesli/mango/{mcobra,mpkg}/@v/list`) confirmed neither subpackage exists; the cobra adapter lives in the separate `github.com/muesli/mango-cobra` module (latest v1.3.0), and there is no `mpkg` in the muesli ecosystem.
- **Fix:** Replaced plan's `_ "github.com/muesli/mango/mcobra"` blank import with `_ "github.com/muesli/mango-cobra"` (correct upstream path) and dropped the `_ "github.com/muesli/mango/mpkg"` import entirely (plan-08 uses the `mflag` adapter which IS in mango v0.2.0; mpkg metadata helpers are not on the manpage call path).
- **Files modified:** tools.go
- **Verification:** `go get github.com/muesli/mango-cobra@v1.3.0` succeeds and resolves transitive deps cleanly; `go build ./...` and `go vet ./...` both exit 0; `go list -deps ./cmd/burrow | grep -c muesli` returns 0 (runtime closure unaffected).
- **Committed in:** 653d8b8 (Task 1 commit)

**2. [Rule 3 - Blocking] Used `go mod tidy -tags=tools` instead of plain tidy**

- **Found during:** Task 1 (running plan-specified `go mod tidy`)
- **Issue:** Plain `go mod tidy` ignores source files behind unsatisfied build tags. With the `//go:build tools` constraint on tools.go, plain tidy demotes the blank-imported mango deps back to `// indirect` — failing the plan's `must_haves.truths` requirement that the require directive(s) for mango be tracked as direct deps.
- **Fix:** Used `GOFLAGS="-tags=tools" go mod tidy` (equivalent to `go mod tidy -tags=tools`). This processes the build-tagged file and correctly promotes mango/mango-cobra/roff to direct requires.
- **Files modified:** go.mod (correct direct/indirect organization), go.sum
- **Verification:** `grep '^require' go.mod` shows the three mango ecosystem deps in the direct require block (no `// indirect` comment); transitive deps remain in the indirect block.
- **Committed in:** 653d8b8 (Task 1 commit)

---

**Total deviations:** 2 auto-fixed (2 blocking).
**Impact on plan:** Both auto-fixes were strictly necessary for `go build ./...` and `go mod tidy` to succeed. No scope creep; both substitutions preserve the plan's intent (mango tracked as build-time-only direct dep) while matching upstream module reality. The plan's `must_haves.truths` and `acceptance_criteria` remain fully satisfied.

## Issues Encountered

None — both deviations resolved cleanly within the standard auto-fix loop.

## Deferred Issues

**Pre-existing gofmt drift across 15 files.** System Go 1.26.2 reports formatting differences (trailing-newline normalization) versus the project's `go 1.21` directive. These files are gofmt-clean under Go 1.21/1.22 (the project's CI matrix per 05-CONTEXT.md). Out-of-scope for 05-06; logged to `.planning/phases/05-oss-hygiene-release-cicd/deferred-items.md` for future re-evaluation if/when burrow's go directive bumps.

## User Setup Required

None — no external service configuration required for build-time tooling tracking.

## Next Phase Readiness

- **05-07 ready:** Next plan in Wave 1 of Phase 5; can proceed without dependency on 05-06 internals.
- **05-08 unblocked:** Makefile `make manpages` target (Wave 2) can now `go run github.com/muesli/mango/...` because mango is tracked as a direct require — `go mod tidy` will not prune it.
- **05-09 unblocked:** `.goreleaser.yaml` build hook (Wave 3) can rely on the same require entry for pre-build manpage generation.
- **Runtime closure invariant preserved:** `go list -deps ./cmd/burrow | grep muesli` returns 0; v1 binaries remain stdlib + golang.org/x/net only.

## Self-Check: PASSED

Verified before SUMMARY commit:

- `[ -f tools.go ]` → FOUND
- `[ -f .planning/phases/05-oss-hygiene-release-cicd/deferred-items.md ]` → FOUND
- `git log --oneline 653d8b8` → FOUND (chore(05-06): add tools.go for build-time mango dep tracking)
- `head -2 tools.go | grep -q "//go:build tools"` → PASS
- `grep -q 'github.com/muesli/mango' tools.go go.mod go.sum` → PASS (all three)
- `go build ./...` → exit 0
- `go vet ./...` → exit 0
- `go test -count=1 ./...` → exit 0 (11 packages, 0 failures)
- `gofmt -l tools.go` → empty (tools.go is gofmt-clean)
- `go list -deps ./cmd/burrow | grep -c muesli` → 0 (runtime closure invariant intact)

---

*Phase: 05-oss-hygiene-release-cicd*
*Completed: 2026-05-05*
