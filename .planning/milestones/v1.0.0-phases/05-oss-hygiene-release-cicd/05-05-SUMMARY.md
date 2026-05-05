---
phase: 05-oss-hygiene-release-cicd
plan: 05
subsystem: infra
tags: [golangci-lint, lint, ci, tooling, yaml-config]

# Dependency graph
requires:
  - phase: 05-oss-hygiene-release-cicd
    provides: "CONTEXT.md lock on the 7-linter set (gofmt, govet, staticcheck, errcheck, unused, ineffassign, goimports)"
provides:
  - ".golangci.yml at repo root: golangci-lint v2 schema, 7 linters enabled, no exotic rules"
  - "Module-aware goimports config (local-prefixes: github.com/sandwich/burrow)"
  - "Single source of truth for plan 07 (CI workflow) and plan 09 (goreleaser pre-release lint hook)"
affects: [05-07-ci-workflow, 05-09-goreleaser-config]

# Tech tracking
tech-stack:
  added: [".golangci.yml (config-only — no Go runtime deps; golangci-lint is build/CI tooling)"]
  patterns: ["golangci-lint v2 split: formatters block (gofmt, goimports) separate from linters block; default: none + explicit enable list"]

key-files:
  created: [".golangci.yml"]
  modified: []

key-decisions:
  - "Authored exact-content from PLAN.md verbatim — no schema deviation; planner already settled v2 split + local-prefixes pin"
  - "max-issues-per-linter: 0 and max-same-issues: 0 disable golangci-lint's default 3-same-issue cap so CI surfaces every violation rather than first-3 (CONTEXT.md spec)"

patterns-established:
  - "golangci-lint v2 schema usage: linters{default:none, enable:[...]} + formatters{enable:[...]} as two separate blocks (v1 conflated them; v2 splits formatters out)"
  - "goimports local-prefixes pinned to module path so internal-import grouping is enforced at lint time (codifies existing CONVENTIONS.md import-org rule)"

requirements-completed: [CICD-01]

# Metrics
duration: 34s
completed: 2026-05-05
---

# Phase 5 Plan 05: golangci-lint config Summary

**`.golangci.yml` v2 schema landed at repo root — 7 locked linters (errcheck/govet/ineffassign/staticcheck/unused + gofmt/goimports), default: none, module-aware goimports, no exotic rules.**

## Performance

- **Duration:** 34s
- **Started:** 2026-05-05T09:58:24Z
- **Completed:** 2026-05-05T09:58:58Z
- **Tasks:** 1
- **Files modified:** 1

## Accomplishments
- `.golangci.yml` (32 lines) committed at repo root with golangci-lint v2 schema and the exact 7-linter set locked by CONTEXT.md
- Module-local import grouping wired via `formatters.goimports.local-prefixes: github.com/sandwich/burrow`
- Default issue caps removed (`max-issues-per-linter: 0`, `max-same-issues: 0`) so CI surfaces every violation, not just the first three of a kind
- Wave 1 dependency for plan 07 (CI workflow) and plan 09 (goreleaser pre-release lint hook) cleared — both can now reference `golangci-lint run` without needing to ship config inline

## Task Commits

1. **Task 1: Write .golangci.yml v2 config enabling the 7 locked linters** — `d824c80` (feat)

_Plan metadata commit will follow this SUMMARY._

## Files Created/Modified
- `.golangci.yml` — golangci-lint v2 config: 5 linters in `linters.enable` (errcheck, govet, ineffassign, staticcheck, unused) + 2 formatters in `formatters.enable` (gofmt, goimports), `default: none`, `staticcheck.checks: [all]`, goimports `local-prefixes: github.com/sandwich/burrow`, `run.go: "1.21"`, `timeout: 5m`, `tests: true`, no max-issue caps

## Decisions Made
- **No schema deviation from PLAN.md** — content authored verbatim. Planner already settled the v1→v2 schema split (formatters as a peer block, not nested under linters) and the `local-prefixes` pin; no judgment calls remained at execution time.
- **`max-issues-per-linter: 0` + `max-same-issues: 0`** — explicit zero (per plan spec) overrides golangci-lint's default cap of 3 same-issue surfaces; matches CONTEXT.md intent that CI surface every violation.

## Deviations from Plan

None — plan executed exactly as written. The `<action>` block in PLAN.md included the literal YAML body; that body was written byte-for-byte to `.golangci.yml` (modulo file-end newline normalization). No deviation rules triggered.

## Issues Encountered

None.

## Verification Results

All 13 acceptance criteria from `<verify>` and `<acceptance_criteria>` blocks passed:

| Check                                          | Result |
| ---------------------------------------------- | ------ |
| `test -f .golangci.yml`                        | PASS   |
| `version: "2"` present                         | PASS   |
| `go: "1.21"` matches go.mod                    | PASS   |
| `errcheck` present                             | PASS   |
| `govet` present                                | PASS   |
| `staticcheck` present                          | PASS   |
| `unused` present                               | PASS   |
| `ineffassign` present                          | PASS   |
| `gofmt` present                                | PASS   |
| `goimports` present                            | PASS   |
| `github.com/sandwich/burrow` (local-prefixes)  | PASS   |
| `default: none` present                        | PASS   |
| `python3 -c "import yaml; yaml.safe_load(...)` | PASS   |

File length: 32 lines (artifact frontmatter required `min_lines: 20` — exceeded).

## User Setup Required

None — no external service configuration required. The config file is consumed at lint time by the `golangci-lint` binary; CI installs and invokes it in plan 07.

## Next Phase Readiness

- Plan 05-06 (next in Wave 1, per ROADMAP.md): ready to execute
- Plan 05-07 (CI workflow, Wave 2): can now reference `.golangci.yml` as the canonical lint config
- Plan 05-09 (goreleaser, Wave 3): pre-release lint hook can run `golangci-lint run` against this file
- No blockers introduced; the 4 dirty `.gocache/*` deletions in the working tree are pre-existing (not touched by this plan)

## Self-Check: PASSED

- [x] `.golangci.yml` exists at `/home/sandwich/Develop/burrow/.golangci.yml`
- [x] Commit `d824c80` exists in `git log --oneline` with message `feat(05-05): add .golangci.yml v2 config with 7 locked linters`
- [x] All 13 acceptance criteria from PLAN.md verified PASS (table above)
- [x] Plan-level `<verification>` block re-run: file at repo root (not in .github/ or internal/), all 7 linters present in correct v2 blocks (5 + 2 split)
- [x] CICD-01 (lint config half) closed per `<success_criteria>`

---
*Phase: 05-oss-hygiene-release-cicd*
*Completed: 2026-05-05*
