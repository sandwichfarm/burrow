---
phase: 05-oss-hygiene-release-cicd
plan: 02
subsystem: oss-hygiene
tags: [github, issue-templates, pr-template, oss-hygiene, contributor-onboarding]

# Dependency graph
requires:
  - phase: 05-oss-hygiene-release-cicd (plan 01)
    provides: CONTRIBUTING.md (referenced from PR template footer)
  - phase: 05-oss-hygiene-release-cicd (plan 00)
    provides: SECURITY.md placeholder (issue config.yml advisory link assumes its presence; concrete file lands later in Wave 0)
provides:
  - .github/ISSUE_TEMPLATE/bug_report.yml (GitHub issue form for bugs)
  - .github/ISSUE_TEMPLATE/feature_request.yml (GitHub issue form for features)
  - .github/ISSUE_TEMPLATE/config.yml (blank-issue blocker + contact links)
  - .github/PULL_REQUEST_TEMPLATE.md (PR scaffold + checklist gates)
affects: [05-03-changelog, 05-04-security, 05-05-code-of-conduct, 05-06-ci-workflow, 05-08-release-workflow]

# Tech tracking
tech-stack:
  added: [GitHub Issue Forms YAML schema, GitHub PR template markdown]
  patterns:
    - "GitHub Issue Forms (YAML) over legacy markdown templates — structured input, dropdown OS field, required-field gates"
    - "blank_issues_enabled=false to force form usage"
    - "contact_links route security disclosures off public Issues into Security Advisories"
    - "PR template checklist references CHANGELOG/gofmt/go vet/Conventional Commits/no-new-runtime-deps"

key-files:
  created:
    - .github/ISSUE_TEMPLATE/bug_report.yml
    - .github/ISSUE_TEMPLATE/feature_request.yml
    - .github/ISSUE_TEMPLATE/config.yml
    - .github/PULL_REQUEST_TEMPLATE.md
  modified: []

key-decisions:
  - "Issue Forms (YAML) chosen over legacy markdown templates: structured fields (version/OS/arch/install-method) eliminate the most common bug-report quality gap"
  - "config.yml contact_links route security disclosures to /security/advisories/new and questions to /discussions — keeps Issues focused on bugs/features"
  - "PR template links to CONTRIBUTING.md (just landed in plan 05-01) so new contributors can discover the dev loop from the PR they're opening"
  - "OS dropdown lists Linux/macOS/Windows/Other (no Free/Net/OpenBSD entries) — burrow's official platform matrix matches goreleaser's three-OS scope"

patterns-established:
  - "Plan_05-02_File_Layout: .github/ISSUE_TEMPLATE/ for issue forms, .github/ at root for PR template — matches GitHub's auto-render convention"
  - "PR_Checklist_Gates: make test / gofmt / go vet / CHANGELOG.md / Conventional Commits / no-new-runtime-deps — single source of truth for what reviewers will check"

requirements-completed: [HYG-05]

# Metrics
duration: 1m13s
completed: 2026-05-05
---

# Phase 5 Plan 02: GitHub Issue + PR Templates Summary

**Form-style GitHub issue templates (bug + feature) with blank-issue blocker, plus a PR template wiring CHANGELOG/gofmt/go vet/Conventional Commits/no-new-runtime-deps as merge-time checks.**

## Performance

- **Duration:** 1m13s
- **Started:** 2026-05-05T09:48:30Z
- **Completed:** 2026-05-05T09:49:43Z
- **Tasks:** 2
- **Files modified:** 4 (all new)

## Accomplishments
- GitHub New Issue UI now renders two structured forms — `Bug report` and `Feature request` — with required fields that capture version/OS/arch/install-method up front (no more "what's your version?" round-trips on triage)
- Blank issues blocked at the platform layer (`blank_issues_enabled: false`); security disclosures and usage questions routed off public Issues via `contact_links`
- New PRs auto-fill with a checklist that gates `make test`, `gofmt`, `go vet`, CHANGELOG updates, Conventional Commits, and the stdlib-only runtime invariant (with the `tools.go` build-time-deps escape hatch documented inline)

## Task Commits

Each task was committed atomically:

1. **Task 1: Issue templates (bug_report.yml + feature_request.yml + config.yml)** — `84b9171` (feat)
2. **Task 2: Pull request template** — `cb53ca8` (feat)

**Plan metadata:** committed in final atomic step (covers SUMMARY.md + STATE.md + ROADMAP.md + REQUIREMENTS.md)

## Files Created/Modified
- `.github/ISSUE_TEMPLATE/bug_report.yml` — Bug report form (69 lines): title prefix `[bug]`, labels `bug,needs-triage`, structured fields for version/OS dropdown/arch/install-method/repro/expected/actual/extra
- `.github/ISSUE_TEMPLATE/feature_request.yml` — Feature request form (33 lines): title prefix `[feature]`, labels `enhancement,needs-triage`, fields for use-case/proposal/alternatives/scope-check (with explicit pointer to PROJECT.md Out of Scope)
- `.github/ISSUE_TEMPLATE/config.yml` — `blank_issues_enabled: false`; `contact_links` to `/security/advisories/new` and `/discussions`
- `.github/PULL_REQUEST_TEMPLATE.md` — Summary/Changes/Test plan/Checklist/Notes-for-reviewers (28 lines); checklist gates user-visible-change CHANGELOG entry and stdlib-only runtime

## Decisions Made
- **Issue Forms (YAML) over legacy markdown templates:** the structured-input UI is what `cli/cli`, `kubernetes/kubernetes`, and other reference Go OSS projects already ship — and required-field gates (`validations: required: true`) are unavailable in the markdown variant.
- **Contact links into Security Advisories:** keeps CVE-class issues out of the public tracker and matches the SECURITY.md disclosure flow (Wave 0, plan 05-04).
- **CONTRIBUTING.md link in PR template (`../CONTRIBUTING.md`):** the file landed in plan 05-01 and is now discoverable from the PR-opening surface — no need for a separate "first PR?" doc.
- **OS dropdown = Linux/macOS/Windows/Other:** matches goreleaser's release matrix (linux/darwin/windows × amd64/arm64). BSD users get `Other` and can clarify in the textarea.

## Deviations from Plan

None — plan executed exactly as written. All four files match the spec verbatim (frontmatter, fields, labels, checklist text). Verification block (acceptance criteria + plan-level `find`/`grep`/YAML-parse) all green.

## Issues Encountered

None. The repo had a `.github/workflows/` directory but no `.github/ISSUE_TEMPLATE/`; created cleanly with `mkdir -p`.

## User Setup Required

None — these files render automatically via GitHub once pushed. No service configuration, no secrets, no env vars.

**One forward note:** the `config.yml` `contact_links` references `https://github.com/sandwich/burrow/security/advisories/new` and `/discussions`. Both URLs are valid by default for any public repo, but the Discussions feature must be enabled in repo settings (Settings → General → Features → Discussions) for the link to render a working page. Not blocking — failure mode is a 404, not a security issue.

## Next Phase Readiness
- HYG-05 closed; Wave 0 OSS hygiene continues with plans 05-03 (CHANGELOG.md), 05-04 (SECURITY.md), 05-05 (CODE_OF_CONDUCT.md)
- PR template's CHANGELOG checkbox is currently aspirational — it references a file that lands in plan 05-03; once 05-03 is in, the checkbox becomes actionable

## Self-Check: PASSED

- `.github/ISSUE_TEMPLATE/bug_report.yml`: FOUND
- `.github/ISSUE_TEMPLATE/feature_request.yml`: FOUND
- `.github/ISSUE_TEMPLATE/config.yml`: FOUND
- `.github/PULL_REQUEST_TEMPLATE.md`: FOUND
- Commit `84b9171`: FOUND in `git log`
- Commit `cb53ca8`: FOUND in `git log`
- All three YAML files parse cleanly via `python3 -c "import yaml; yaml.safe_load(...)"`
- `wc -l` confirms min_lines budgets met: bug_report.yml=69 (≥40), feature_request.yml=33 (≥30), PULL_REQUEST_TEMPLATE.md=28 (≥20)

---
*Phase: 05-oss-hygiene-release-cicd*
*Plan: 02*
*Completed: 2026-05-05*
