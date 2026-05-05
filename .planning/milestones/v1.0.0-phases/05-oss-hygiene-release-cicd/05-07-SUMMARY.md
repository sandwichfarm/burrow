---
phase: 05-oss-hygiene-release-cicd
plan: 07
subsystem: cicd
tags: [github-actions, ci, matrix, golangci-lint, govulncheck, gofmt, race-detector]

# Dependency graph
requires:
  - phase: 05-oss-hygiene-release-cicd
    provides: ".golangci.yml v2 lint config (Plan 05-05); tools.go //go:build tools constraint (Plan 05-06)"
provides:
  - "GitHub Actions CI workflow (test matrix + lint + vuln) gating merges to main"
  - "6-cell test matrix: Go {1.21, 1.22} x OS {ubuntu, macos, windows}"
  - "Race detector enforcement on Linux cells only"
  - "go.mod tidy drift check on every cell"
  - "golangci-lint v2.0 enforcement (Linux only)"
  - "govulncheck reachable-vuln scan (Linux only)"
affects: [05-08-release-workflow, 05-09-readme-install, 05-10-phase-verifier]

# Tech tracking
tech-stack:
  added:
    - "actions/checkout@v4"
    - "actions/setup-go@v5"
    - "golangci/golangci-lint-action@v6"
    - "govulncheck (golang.org/x/vuln/cmd/govulncheck@latest)"
  patterns:
    - "Single workflow, three jobs (test/lint/vuln) — lint+vuln Linux-only to save runner minutes"
    - "Race detector gated by `if: matrix.os == 'ubuntu-latest'` (avoids macOS flakiness, Windows overhead)"
    - "concurrency.cancel-in-progress: true — superseded PR pushes don't burn runner time"
    - "permissions: contents: read at workflow level (least-privilege; release workflow escalates separately)"
    - "go.mod tidy drift check via git diff --exit-code on go.mod/go.sum"
    - "shell: bash explicit on multi-line scripts so $(…) works on Windows runners"

key-files:
  created: []
  modified:
    - ".github/workflows/ci.yml"

key-decisions:
  - "Replaced minimal placeholder ci.yml (3-cell, Go 1.21.x only) with full CONTEXT-locked 6-cell matrix + lint + vuln jobs in a single edit"
  - "Race detector kept Linux-only (CONTEXT lock) — non-Linux cells run plain `go test -count=1 ./...`"
  - "golangci-lint pinned to action v6 + version v2.0 to match the v2 schema established in Plan 05-05"
  - "govulncheck installed via `go install …@latest` (vuln DB is OS-agnostic; one Linux cell sufficient)"
  - "Triggers narrowed to push.branches=[main] + pull_request.branches=[main] (was push: + pull_request: bare in placeholder) — gates merge to main without firing on every branch push"
  - "concurrency block added (was absent in placeholder) — cancels in-progress runs on the same ref to save runner minutes"
  - "permissions: contents: read added (was absent in placeholder) — least-privilege; release workflow escalates id-token separately in Plan 05-08"

patterns-established:
  - "Lint + vuln jobs sit alongside test matrix as siblings — not chained — so a single test cell flake doesn't block the lint/vuln signal (and vice versa)"
  - "go.mod tidy drift check on every matrix cell — catches platform-specific go.sum drift early"

requirements-completed: [CICD-01, CICD-02]

# Metrics
duration: <1 min
completed: 2026-05-05
---

# Phase 5 Plan 7: CI Workflow Summary

**GitHub Actions `ci.yml` with 6-cell test matrix (Go 1.21+1.22 × ubuntu/macos/windows), Linux-only golangci-lint v2.0, and Linux-only govulncheck — gates merges to `main` once branch protection is enabled.**

## Performance

- **Duration:** <1 min (40s)
- **Started:** 2026-05-05T10:06:46Z
- **Completed:** 2026-05-05T10:07:26Z
- **Tasks:** 1
- **Files modified:** 1

## Accomplishments

- Replaced minimal 3-cell placeholder CI with the full CONTEXT-locked workflow (CICD-01 + CICD-02).
- Test matrix expanded from 3 cells (ubuntu/macos/windows × Go 1.21.x) to 6 cells (× Go 1.21 + 1.22).
- Added go.mod tidy drift check (`git diff --exit-code -- go.mod go.sum`) on every cell.
- Added `go vet ./...` and `go build ./...` steps on every cell.
- Race detector now runs only on `ubuntu-latest` (per CONTEXT lock) — non-Linux cells run plain `go test -count=1 ./...`.
- New `lint` job: golangci-lint v2.0 via `golangci/golangci-lint-action@v6` on Linux only, automatically picking up `.golangci.yml` from Plan 05-05.
- New `vuln` job: `govulncheck ./...` on Linux only (blocks on any reachable vulnerable symbol — strictest possible filter).
- Hardened workflow metadata: triggers scoped to `main`, `permissions: contents: read` (least-privilege), `concurrency.cancel-in-progress: true`.

## Task Commits

1. **Task 1: Write `.github/workflows/ci.yml` — matrix test + lint + vuln** — `b632bfa` (feat)

_Plan metadata commit follows in the docs commit._

## Files Created/Modified

- `.github/workflows/ci.yml` — Full CI workflow with three jobs (test matrix / lint / vuln). 99 lines.

## Decisions Made

- **Replace, not augment:** The pre-existing placeholder workflow was 32 lines, missing 5 of 6 matrix cells (no Go 1.22), no lint job, no vuln job, no concurrency control, no permission scoping. A surgical edit would have been 90% of a rewrite — wrote the full file from the plan's locked YAML body in one shot.
- **Race detector Linux-only:** Plan + CONTEXT both lock this — macOS race detector is flaky, Windows race overhead is severe; Linux cell is sufficient because the race detector finds OS-agnostic concurrency bugs.
- **Lint version pin: `v2.0`:** Matches the `version: "2"` schema in `.golangci.yml` (Plan 05-05). Bare `v2` (no minor) would resolve to whatever is latest; `v2.0` gives reproducibility without churning.
- **govulncheck `@latest`:** Acceptable for a vuln scanner (DB updates daily; tool itself rarely breaks); pinning would be a maintenance tax for no security benefit.
- **Triggers narrowed:** `push.branches: [main]` + `pull_request.branches: [main]` (was bare `push:`/`pull_request:` in placeholder). Avoids running CI on every branch push and on PRs targeting non-main branches — preserves the merge-gate behavior the plan calls for.
- **Permissions hardening:** `permissions: contents: read` at workflow level. CI doesn't need write; the release workflow (Plan 05-08) escalates `id-token: write` in its own scope.

## Deviations from Plan

None — plan executed exactly as written. The pre-existing placeholder ci.yml was overwritten cleanly per the plan body's verbatim YAML.

## Issues Encountered

None.

## User Setup Required

None — no external service configuration required for this plan. Branch-protection rules that activate the CI gate are documented in `CONTRIBUTING.md` (Plan 05-01) and configured by the maintainer via the GitHub UI (no API admin token available in CI scope).

## Next Phase Readiness

- CICD-01 (lint config + lint job) and CICD-02 (matrix test job) closed.
- CICD-03 (release workflow) ready to land in Plan 05-08 — will add a sibling `release.yml` with `id-token: write` permissions on a `v*` tag trigger.
- TEST-10 (release version drift assertion) is also Plan 05-08's responsibility.
- The govulncheck job will start exercising the live module graph once Plan 05-08 publishes a v1 — today it scans the Phase 1-4 codebase plus mango (build-time only, excluded by `//go:build tools`).
- Phase 5 progress: 7 of 11 plans complete (≈64% of phase).

## Self-Check: PASSED

Verified all 14 acceptance criteria from the plan:

- `test -f .github/workflows/ci.yml` → exit 0 ✓
- File contains `name: ci` ✓
- File contains both `1.21` AND `1.22` ✓
- File contains `ubuntu-latest`, `macos-latest`, `windows-latest` ✓
- File contains `go test -count=1 -race` (Linux-gated) ✓
- File contains `golangci-lint-action` ✓
- File contains `govulncheck` ✓
- File contains `gofmt -l` ✓
- File contains `actions/setup-go@v5` ✓
- File contains `actions/checkout@v4` ✓
- File contains `permissions: contents: read` ✓
- File contains `concurrency:` with `cancel-in-progress: true` ✓
- YAML parses cleanly via `python3 -c "import yaml; yaml.safe_load(...)"` ✓
- Task commit `b632bfa` exists in `git log` ✓

---
*Phase: 05-oss-hygiene-release-cicd*
*Completed: 2026-05-05*
