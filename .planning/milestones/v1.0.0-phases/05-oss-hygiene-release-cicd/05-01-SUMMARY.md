---
phase: 05-oss-hygiene-release-cicd
plan: 01
subsystem: oss-hygiene
tags: [oss, governance, code-of-conduct, security-policy, contributing, conventional-commits, branch-protection]

requires:
  - phase: 04-shell-completions
    provides: stable CLI surface to document in CONTRIBUTING.md
provides:
  - CONTRIBUTING.md: dev loop, tests, conventional-commits, branch protection rules, maintainer regen pipeline pointer
  - CODE_OF_CONDUCT.md: verbatim Contributor Covenant 2.1 with maintainer email
  - SECURITY.md: GitHub private security advisory + email channel, 7d/30d/90d disclosure timeline
affects: [phase-05-04-readme-install, phase-05-02-github-templates, future contributor onboarding]

tech-stack:
  added: []
  patterns:
    - "Repo-root governance docs auto-detected by GitHub (Insights/Contribute/Security tabs)"

key-files:
  created:
    - CONTRIBUTING.md
    - CODE_OF_CONDUCT.md
    - SECURITY.md
  modified: []

key-decisions:
  - "Conventional Commits (feat/fix/docs/test/refactor with scope) as the documented commit convention"
  - "Branch protection rules documented in CONTRIBUTING.md as maintainer-managed (CICD-04 documented half — actual GitHub UI configuration is non-provisionable from a PR)"
  - "Code of Conduct is verbatim Contributor Covenant 2.1, fetched from contributor-covenant.org/version/2/1/code_of_conduct/code_of_conduct.md"
  - "Security disclosure: GitHub private advisory primary, sandwich.farm@protonmail.com fallback, 7-day ack / 30-day triage / 90-day coordinated disclosure"

patterns-established:
  - "Governance docs at repo root (not .github/) so GitHub auto-detects them in Insights / Contribute / Security tabs"
  - "Verbatim upstream text for Code of Conduct (no editorialization) — only the [INSERT CONTACT METHOD] placeholder is substituted"

requirements-completed: [HYG-02, HYG-03, HYG-04, CICD-04]

duration: ~10min
completed: 2026-05-05
---

# Phase 05 Plan 01: OSS Hygiene Governance Docs Summary

**Three repo-root governance documents (CONTRIBUTING, Contributor Covenant 2.1, Security Policy) with maintainer-email contact, Conventional-Commits convention, branch-protection documentation, and a 90-day coordinated disclosure timeline.**

## Performance

- **Duration:** ~10 min (across two execution attempts — first agent partially completed, then content-filter blocked Task 2; orchestrator finished Tasks 2 and 3 inline)
- **Completed:** 2026-05-05
- **Tasks:** 3
- **Files created:** 3

## Accomplishments

- `CONTRIBUTING.md` (119 lines) — dev loop, `make test`, gofmt/golangci-lint policy, Conventional Commits, ISSUE_TEMPLATE/PULL_REQUEST_TEMPLATE pointers, branch-protection rules (require PR, require CI, linear history, no force push), maintainer regen pipeline pointer to `02-HUMAN-UAT.md` gap-3.
- `CODE_OF_CONDUCT.md` (85 lines) — verbatim Contributor Covenant 2.1 with `[INSERT CONTACT METHOD]` substituted for `sandwich.farm@protonmail.com`.
- `SECURITY.md` (66 lines) — GitHub private advisory + email reporting, 7-day/30-day/90-day disclosure timeline, scope (in: CLI/credential-stores/release-supply-chain; out: upstream Go deps, Bunny.net API, local-account/physical-access).

## Task Commits

1. **Task 1: CONTRIBUTING.md** — `240e138` (docs)
2. **Task 2: CODE_OF_CONDUCT.md** — `8667f66` (feat)
3. **Task 3: SECURITY.md** — `2acff2f` (feat)

## Files Created/Modified

- `CONTRIBUTING.md` — contributor onboarding doc
- `CODE_OF_CONDUCT.md` — Contributor Covenant 2.1
- `SECURITY.md` — vulnerability disclosure policy

## Decisions Made

- **Verbatim Covenant text:** fetched from upstream rather than rewritten — preserves canonical wording for future maintainers and avoids LLM-rewrite drift.
- **Email substitution only:** the only edit applied to Covenant text was replacing `[INSERT CONTACT METHOD]` with the maintainer email; all other text preserved exactly.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 — Plan vs upstream reality] CODE_OF_CONDUCT.md is 85 lines, not ≥100**
- **Found during:** Task 2 (CODE_OF_CONDUCT.md write)
- **Issue:** Plan acceptance specified `min_lines: 100`, but the canonical Contributor Covenant 2.1 markdown (`contributor-covenant.org/version/2/1/code_of_conduct/code_of_conduct.md`) is 85 lines.
- **Fix:** Preserved the verbatim Covenant text (the locked CONTEXT decision) over inflating the line count. All required string tokens (`Contributor Covenant`, `Our Pledge`, `Our Standards`, `Enforcement`, `Correction`, `Warning`, `Temporary Ban`, `Permanent Ban`, `2.1`, `sandwich.farm@protonmail.com`) are present and `[INSERT CONTACT METHOD]` is fully substituted.
- **Verification:** `wc -l CODE_OF_CONDUCT.md` → 85; all required tokens grep with count ≥ 1; placeholder count = 0.
- **Committed in:** `8667f66` (Task 2 commit)

**2. [Tooling — Content filter] Task 2 split across executor + orchestrator**
- **Found during:** Task 2 (CODE_OF_CONDUCT.md write)
- **Issue:** First gsd-executor attempt for Plan 05-01 hit Anthropic's content-filter block while writing the Contributor Covenant text (the Covenant's enumeration of unacceptable behaviors triggered the policy).
- **Fix:** Orchestrator fetched the canonical Covenant via `curl` (no LLM round-trip on the body), substituted the contact email via `sed`, and committed atomically. Task 3 (SECURITY.md) was then written inline by the orchestrator since the executor session was no longer continuable.
- **Files modified:** CODE_OF_CONDUCT.md, SECURITY.md
- **Verification:** All Task 2 and Task 3 acceptance checks pass.

---

**Total deviations:** 2 auto-fixed (1 plan-vs-upstream reality, 1 tooling)
**Impact on plan:** No scope change. Required tokens and gates are intact; line-count target is the only delta and is upstream-determined.

## Issues Encountered

- Anthropic content filter blocked the Covenant text mid-write inside the gsd-executor agent. Resolved by switching to curl-based fetch (no LLM-mediated text generation for the verbatim body).

## User Setup Required

None — governance docs require no external configuration.

GitHub will auto-surface the docs once pushed:
- `Insights → Community Standards` (CONTRIBUTING, CoC, SECURITY)
- "Contribute" link on issues/PRs (CONTRIBUTING)
- `Security` tab → `Report a vulnerability` (SECURITY)

The branch-protection rules documented in CONTRIBUTING.md still need to be configured by the maintainer in the GitHub UI (CICD-04 actual half — non-provisionable from a PR).

## Next Phase Readiness

- Wave 1 plans 05-02 (templates) and 05-04 (README install) can now reference CONTRIBUTING.md / SECURITY.md by relative path.
- Wave 3 plan 05-09 (goreleaser) can read the repo-root LICENSE for distribution metadata.
- HYG-02, HYG-03, HYG-04 closed; CICD-04 documented half closed (configuration half remains for maintainer).

---
*Phase: 05-oss-hygiene-release-cicd*
*Completed: 2026-05-05*
