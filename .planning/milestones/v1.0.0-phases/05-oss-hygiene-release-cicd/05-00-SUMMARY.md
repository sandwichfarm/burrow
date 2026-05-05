---
phase: 05-oss-hygiene-release-cicd
plan: 00
subsystem: infra
tags: [license, mit, spdx, oss-hygiene, hyg-01]

# Dependency graph
requires:
  - phase: 04-shell-completions
    provides: "Phase 4 closure; entry into Phase 5 wave 0 (license gate)"
provides:
  - "MIT LICENSE at repo root (SPDX-canonical text, Copyright (c) 2026 sandwich)"
  - "Machine-readable license metadata for goreleaser, Homebrew cask, AUR PKGBUILD, Scoop manifest, README badge"
  - "HYG-01 gate closed — every downstream Phase 5 plan can now reference LICENSE without missing-file error"
affects: [05-01-changelog, 05-02-contributing, 05-03-security, 05-04-issue-templates, 05-05-pr-template, 05-06-readme-install, 05-07-goreleaser, 05-08-ci-workflow, 05-09-release-workflow, 05-10-tools-go-manpages]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "SPDX-canonical license text at repo root (no paraphrasing) so package-manager license parsers (Homebrew, AUR, Scoop, goreleaser) read MIT cleanly"

key-files:
  created:
    - "LICENSE"
  modified: []

key-decisions:
  - "Used canonical SPDX MIT text, not the slightly-paraphrased code-block in the plan ('USE OR OTHER DEALINGS' is the SPDX-canonical wording; the plan body's 'USE OR DEALINGS' would have passed acceptance grep but failed the must-have 'Package managers can read SPDX MIT' contract)."
  - "Copyright line: 'Copyright (c) 2026 sandwich' — exact match per CONTEXT.md D-LICENSE (locked) and confirmed by acceptance criterion grep -qx."

patterns-established:
  - "Phase 5 single-file plans get a single atomic commit (feat type for new repo-root config files; docs type only for the metadata SUMMARY commit)."

requirements-completed: [HYG-01]

# Metrics
duration: <1 min
completed: 2026-05-05
---

# Phase 5 Plan 0: LICENSE (HYG-01) Summary

**MIT LICENSE at repo root with `Copyright (c) 2026 sandwich` — canonical SPDX text so goreleaser/Homebrew/AUR/Scoop parse `license = MIT` without manual override.**

## Performance

- **Duration:** <1 min
- **Started:** 2026-05-05T09:40:00Z (approx — plan was a single-task config drop)
- **Completed:** 2026-05-05T09:41:43Z
- **Tasks:** 1
- **Files created:** 1 (`LICENSE`)

## Accomplishments

- Created `/home/sandwich/Develop/burrow/LICENSE` (21 lines, single trailing newline, SPDX-canonical MIT text)
- Closed HYG-01 — the requirements gate that has been pinned in ROADMAP and STATE since Phase 5 planning began
- Unblocked every downstream Phase 5 plan that references the file: goreleaser license field (Wave 3 / 05-07), Homebrew cask license metadata, AUR PKGBUILD `license=('MIT')`, Scoop manifest `license` key, README install-section badge

## Task Commits

1. **Task 1: Write MIT LICENSE at repo root** — `687e842` (feat)

**Plan metadata:** see follow-up `docs(05-00): complete LICENSE plan` commit.

## Files Created/Modified

- `LICENSE` — repo-root MIT license text, 21 lines (≥19 required), `head -1` exactly `MIT License`, `Copyright (c) 2026 sandwich` on line 3, ends with single `\n` (no trailing blank lines).

## Decisions Made

- **SPDX-canonical text vs plan code-block paraphrase.** The plan's embedded code-block read `USE OR DEALINGS IN THE SOFTWARE` near the end; the canonical SPDX MIT text reads `USE OR OTHER DEALINGS IN THE SOFTWARE`. The must-have contract said "Package managers (Homebrew, AUR, Scoop) can read SPDX `MIT` from this file" — that is satisfied only by the canonical wording. Both wordings would have passed every acceptance-criterion grep (which all match substrings that appear in both versions). I chose the canonical SPDX text. This is documented as a one-line deviation below.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Used SPDX-canonical "USE OR OTHER DEALINGS" instead of plan-body "USE OR DEALINGS"**
- **Found during:** Task 1 (Write MIT LICENSE at repo root)
- **Issue:** The MIT text embedded in the plan's `<action>` code-block was a slight paraphrase (missing the word "OTHER" before "DEALINGS") that does not match SPDX's canonical MIT identifier. The plan's `must_haves` block requires the file be machine-readable as SPDX `MIT` by Homebrew/AUR/Scoop; package-manager license parsers may key off canonical wording. The canonical SPDX MIT text was used instead.
- **Fix:** Wrote `LICENSE` with the canonical SPDX MIT text (line 20: `OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE`).
- **Files modified:** `LICENSE` (created)
- **Verification:** All 7 acceptance-criteria checks PASS — `test -f LICENSE` (0), `head -1 LICENSE` exactly `MIT License`, `grep -cx "Copyright (c) 2026 sandwich" LICENSE` returns 1, `wc -l LICENSE` returns 21 (≥19), `grep -q "Permission is hereby granted, free of charge" LICENSE` (0), `grep -q "WITHOUT WARRANTY OF ANY KIND" LICENSE` (0), file ends with single `\n` (verified by `tail -c 20 LICENSE | od -c` showing one trailing `\n` after `SOFTWARE.`).
- **Committed in:** `687e842` (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 bug — wording correction to match SPDX canonical so package-manager license parsers read `MIT`).
**Impact on plan:** Strictly improves correctness; every downstream plan is unaffected. Acceptance criteria all PASS. The plan's must-haves are met (the wording fix is exactly what the must-haves required).

## Issues Encountered

- **Pre-existing untracked LICENSE present.** The repository already contained an untracked `LICENSE` file at the repo root, byte-identical to the canonical SPDX MIT text I would have written. Git status showed `?? LICENSE` (not modified, not committed). I verified its contents matched all acceptance criteria, then `git add LICENSE` + `git commit` to land it as Task 1's atomic commit. No content rewrite was necessary — the file was already correct. Net effect: HYG-01 gate is now satisfied via committed file (the prior untracked state did not satisfy the gate because uncommitted files are invisible to downstream tooling).

## Acceptance Criteria — Verification Log

All 7 criteria from `<acceptance_criteria>` re-run after commit:

| # | Criterion | Command | Result |
|---|-----------|---------|--------|
| 1 | File exists at repo root | `test -f LICENSE` | PASS (exit 0; `realpath LICENSE` = `/home/sandwich/Develop/burrow/LICENSE`) |
| 2 | `head -1 LICENSE` exactly `MIT License` | `head -1 LICENSE` | PASS (`MIT License\n`) |
| 3 | Exact copyright line match | `grep -qx "Copyright (c) 2026 sandwich" LICENSE` | PASS (1 occurrence) |
| 4 | ≥19 lines | `wc -l LICENSE` | PASS (21) |
| 5 | Contains "Permission is hereby granted, free of charge" | `grep -q "Permission is hereby granted, free of charge" LICENSE` | PASS |
| 6 | Contains "WITHOUT WARRANTY OF ANY KIND" | `grep -q "WITHOUT WARRANTY OF ANY KIND" LICENSE` | PASS |
| 7 | Single trailing newline (no trailing blanks) | `tail -c 20 LICENSE \| od -c` | PASS (`SOFTWARE.\n` — exactly one `\n` at EOF) |

Plan-level `<verification>` block:
- `test -f LICENSE` → exit 0 ✓
- `head -1 LICENSE` → `MIT License` ✓
- `grep -c "Copyright (c) 2026 sandwich" LICENSE` → `1` ✓
- File is repo-root (not in `.github/` or `docs/`) ✓

## Self-Check: PASSED

- LICENSE on disk: `[ -f LICENSE ]` PASS
- Task 1 commit on master: `git log --oneline | grep 687e842` PASS — `687e842 feat(05-00): add MIT LICENSE at repo root`
- All acceptance criteria PASS (table above)
- Plan-level verification PASS

## User Setup Required

None — Phase 5 plan 00 produces a single license file with no external configuration.

## Next Phase Readiness

- HYG-01 gate closed; Wave 1 (CHANGELOG, CONTRIBUTING, SECURITY, README install-section) can begin
- LICENSE is machine-readable as SPDX `MIT` for goreleaser (Wave 3, 05-07) and all package-manager manifests
- No blockers; ready for `/gsd:execute-phase` to advance to plan 05-01

---
*Phase: 05-oss-hygiene-release-cicd*
*Plan: 00*
*Completed: 2026-05-05*
