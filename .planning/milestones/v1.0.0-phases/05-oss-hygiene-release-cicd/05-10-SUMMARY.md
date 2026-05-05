---
phase: 05-oss-hygiene-release-cicd
plan: 10
subsystem: infra
tags: [github-actions, release, cosign, sigstore, syft, goreleaser, oidc, ci-cd, supply-chain]

# Dependency graph
requires:
  - phase: 05-oss-hygiene-release-cicd
    provides: ".goreleaser.yaml (Plan 09 — full goreleaser v2 config: builds, archives, checksums, SBOMs, cosign signs, homebrew/aurs/scoops); make manpages target (Plan 08); cmd/burrow/main.go ldflags surface (existing); internal/burrow/version_cmd.go single-line output (existing)"
provides:
  - "Tag-triggered release workflow at .github/workflows/release.yml"
  - "TEST-10 version-drift assertion runtime — ./burrow version | head -1 must contain ${GITHUB_REF_NAME#v} BEFORE goreleaser runs"
  - "cosign keyless OIDC pipeline wired (id-token: write → Sigstore Fulcio CA via GitHub OIDC issuer)"
  - "syft SBOM generation pipeline wired (download-syft@v0 + goreleaser sboms block from Plan 09)"
  - "goreleaser distribution channel publication (Homebrew tap, AUR PKGBUILD, Scoop bucket) gated by maintainer-managed secrets"
  - "REL-08, CICD-03, TEST-10 closed at workflow level — Phase 5 mechanically complete"
affects: [v1-tag, distribution, supply-chain-verification, post-merge-release-pipeline]

# Tech tracking
tech-stack:
  added:
    - "actions/checkout@v4 (fetch-depth: 0 for changelog history)"
    - "actions/setup-go@v5 (Go 1.22, cache: true)"
    - "sigstore/cosign-installer@v3 (cosign v2.4.1 pinned)"
    - "anchore/sbom-action/download-syft@v0 (syft v1.18.1 pinned)"
    - "goreleaser/goreleaser-action@v6 (distribution: goreleaser, version: ~> v2)"
  patterns:
    - "Workflow-level permissions block (not job-level) for OIDC + release publishing"
    - "Version-drift assertion BEFORE goreleaser to fail-fast on tag/binary mismatch"
    - "Pinned third-party action versions (cosign, syft) for reproducibility — bump deliberately"
    - "Pre-flight make manpages step (redundant with goreleaser before-hook) for clearer failure surface"
    - "Maintainer-managed secret documentation in workflow comments (HOMEBREW_TAP_GITHUB_TOKEN, AUR_KEY, SCOOP_GITHUB_TOKEN)"

key-files:
  created:
    - ".github/workflows/release.yml"
  modified: []

key-decisions:
  - "Workflow-level permissions block (id-token: write + contents: write) — not job-level — to keep OIDC scoping declarative and grep-friendly"
  - "TEST-10 assertion placed BEFORE goreleaser (separate step) — failing the workflow there guarantees no archives are uploaded and no Homebrew/AUR/Scoop pushes happen on a version-drifted tag"
  - "Pinned cosign v2.4.1 + syft v1.18.1 explicitly (not @latest) for reproducibility; future bumps are deliberate version-drift events themselves"
  - "Pre-flight make manpages step kept BEFORE goreleaser despite goreleaser running it via before-hook — surfaces manpage-generator failures as their own step in the run UI rather than buried in goreleaser stdout"
  - "fetch-depth: 0 on checkout — required for goreleaser's changelog.use=github mode (Plan 09) to enumerate commits since the previous tag"
  - "No matrix in release job — cross-compilation happens INSIDE goreleaser (Go native cross-compile) on the single ubuntu runner; matrix would multiply work without value"
  - "No `if: startsWith(github.ref, 'refs/tags/v')` guard — `on.push.tags: v*` filter already enforces this; redundant guards are noise"
  - "GITHUB_TOKEN auto-provided by runner; only HOMEBREW_TAP_GITHUB_TOKEN, AUR_KEY, SCOOP_GITHUB_TOKEN need maintainer config — documented inline in workflow comments"

patterns-established:
  - "Tag-triggered release workflow shape: checkout (full history) → setup-go → install signing/SBOM tools → version-drift assertion → pre-flight generators → goreleaser release --clean"
  - "Cosign keyless OIDC: workflow-level `permissions: id-token: write` + COSIGN_EXPERIMENTAL=1 in goreleaser env block — no GPG keys to manage, no rotation"
  - "TEST-10 implementation contract: build with same -X main.version pattern goreleaser uses, then `head -1 | grep -q ${TAG#v}` — fails workflow on mismatch"

requirements-completed: [REL-08, CICD-03, TEST-10]

# Metrics
duration: 55s
completed: 2026-05-05
---

# Phase 5 Plan 10: Release Workflow Summary

**Tag-triggered cosign-keyless + syft-SBOM + goreleaser release pipeline with TEST-10 version-drift assertion blocking distribution channel pushes on mismatch.**

## Performance

- **Duration:** 55s
- **Started:** 2026-05-05T10:20:58Z
- **Completed:** 2026-05-05T10:21:53Z
- **Tasks:** 1
- **Files modified:** 1

## Accomplishments

- `.github/workflows/release.yml` lands the final wave 4 plan — pushing `v1.0.0` now triggers a complete signed multi-platform release with Homebrew/AUR/Scoop publication.
- TEST-10 version-drift assertion implemented as a dedicated workflow step that builds the binary with the same ldflags goreleaser uses and asserts `./bin/burrow version | head -1` contains the tag (without leading `v`); failure exits the step with `::error::` annotation BEFORE goreleaser runs, so no archives upload and no distribution channels are touched on a drifted tag.
- Cosign keyless OIDC wired end-to-end: workflow-level `permissions: id-token: write` lets the cosign CLI request a Sigstore Fulcio token via GitHub OIDC; `COSIGN_EXPERIMENTAL=1` in the goreleaser env block enables the keyless mode that Plan 09's `signs:` block expects.
- syft SBOM toolchain installed via `anchore/sbom-action/download-syft@v0` (pinned v1.18.1) so Plan 09's `sboms:` block can find `syft` on PATH and emit one SPDX SBOM per archive.
- Maintainer secret surface fully documented inline: `HOMEBREW_TAP_GITHUB_TOKEN`, `AUR_KEY`, `SCOOP_GITHUB_TOKEN` are referenced in the env block and called out in the file header so the maintainer knows exactly what to configure in repo Settings → Secrets before tagging v1.0.0.
- Phase 5 is mechanically complete: every requirement in `{HYG-01..06, REL-01..08, CICD-01..04, TEST-10}` now has a plan that produces an artifact satisfying it.

## Task Commits

1. **Task 1: Write `.github/workflows/release.yml`** — `05975f7` (feat)

_Plan metadata commit follows this SUMMARY._

## Files Created/Modified

- `.github/workflows/release.yml` (created, 97 lines) — Tag-triggered release workflow: `on.push.tags: v*`, workflow-level `permissions: id-token: write + contents: write`, pinned cosign v2.4.1 + syft v1.18.1, TEST-10 version-drift assertion step, pre-flight `make manpages`, `goreleaser release --clean` via `goreleaser/goreleaser-action@v6`, env block wiring all 4 secrets (GITHUB_TOKEN auto + 3 maintainer-managed) plus `COSIGN_EXPERIMENTAL=1`.

## Decisions Made

- **Workflow-level permissions block** (not job-level): keeps the OIDC scope declarative at the top of the file; matches CONTEXT.md lock `permissions: { id-token: write, contents: write }`.
- **TEST-10 BEFORE goreleaser**: Per CONTEXT.md lock — "Failing assertion fails the release." Placing the assertion as a dedicated step before goreleaser guarantees the workflow exits non-zero on version-drift before any archives upload or distribution channels mutate. Uses `::error::` annotations for run-UI visibility.
- **Pinned cosign + syft versions** (not `@latest`): reproducibility wins; future version bumps are deliberate diff-able events.
- **Pre-flight `make manpages` step despite goreleaser before-hook**: redundant but cheap; surfaces manpage-generator failures as their own step rather than buried in goreleaser stdout.
- **`fetch-depth: 0`**: required for goreleaser's `changelog.use: github` mode (Plan 09) to enumerate commits since the previous tag.
- **No matrix in release job**: cross-compilation happens inside goreleaser via Go's native cross-compile on the single ubuntu runner; matrix would multiply runner time without value.
- **No redundant tag-prefix guard**: `on.push.tags: v*` already filters; an `if: startsWith(github.ref, 'refs/tags/v')` job-level guard would be noise.

## Deviations from Plan

None - plan executed exactly as written.

The plan provided the complete workflow YAML verbatim and a 16-grep verification chain plus YAML safe-load validation. The file was created with the exact content specified and all 16 grep checks plus the YAML parse passed on the first run.

---

**Total deviations:** 0
**Impact on plan:** None — plan was prescriptive (full file body provided), execution was a single Write + commit.

## Issues Encountered

None.

## User Setup Required

No external service configuration changed at file level by this plan. However, **the workflow's runtime invocation requires three maintainer-managed GitHub secrets** that this PR cannot provision:

- `HOMEBREW_TAP_GITHUB_TOKEN` — PAT (classic, repo scope) authorized to push to `sandwich/homebrew-tap`
- `AUR_KEY` — SSH private key (RSA or ED25519) authorized to push to AUR
- `SCOOP_GITHUB_TOKEN` — PAT (classic, repo scope) authorized to push to `sandwich/scoop-bucket`

These are documented in the workflow file's header comments. They are NOT a Phase 5 deliverable; they are a manual maintainer step required before tagging the first `v1.0.0` release.

Additionally, per Plan 09's deliverables and the original phase scope, the following maintainer steps remain before tagging `v1.0.0`:

1. Configure branch protection rules in GitHub UI (per `CONTRIBUTING.md`, Plan 01).
2. Configure the 3 GitHub secrets listed above in repo Settings → Secrets.
3. Create the `sandwich/homebrew-tap` repo (Scoop bucket auto-creates on first push).
4. Run the manual goreleaser smoke-test from Phase 4's `04-02-SUMMARY.md` "Manual maintainer smoke-test" section.
5. Tag `v1.0.0` and push.

## Next Phase Readiness

- **Phase 5 mechanically complete.** Every requirement in `{HYG-01..06, REL-01..08, CICD-01..04, TEST-10}` has a plan that produces an artifact satisfying it.
- **End-to-end release pipeline ready:** tag → version-drift check → goreleaser → signed multi-platform archives → Homebrew/AUR/Scoop publication.
- **Final phase plan in this milestone.** After this plan's metadata commit, Phase 5 is the last phase in the v1.0.0 milestone — the natural next step is `/gsd:complete-milestone` followed by the maintainer's external setup checklist (above) before tagging `v1.0.0`.

## Self-Check: PASSED

Verified via 16-check verification chain from the plan's `<verify>` block plus the explicit `<acceptance_criteria>` checks:

- `[x] test -f .github/workflows/release.yml` → present
- `[x] python3 -c "import yaml; yaml.safe_load(open(...))"` → exits 0
- `[x] grep "name: release"` → match
- `[x] grep "tags:"` → match
- `[x] grep '"v\*"'` → match
- `[x] grep "id-token: write"` → match
- `[x] grep "contents: write"` → match
- `[x] grep "cosign-installer"` → match
- `[x] grep "download-syft"` → match
- `[x] grep "goreleaser-action"` → match (`@v6`)
- `[x] grep "TEST-10"` → match
- `[x] grep "GITHUB_REF_NAME"` → match
- `[x] grep "main.version"` → match in TEST-10 ldflags
- `[x] grep "COSIGN_EXPERIMENTAL"` → match in env block
- `[x] grep "HOMEBREW_TAP_GITHUB_TOKEN"` → match
- `[x] grep "SCOOP_GITHUB_TOKEN"` → match
- `[x] grep "AUR_KEY"` → match
- `[x] grep "actions/checkout@v4"` → match
- `[x] grep "fetch-depth: 0"` → match
- `[x] grep "actions/setup-go@v5"` → match
- `[x] grep 'go-version: "1.22"'` → match
- `[x] grep "head -1"` → match in TEST-10 step
- `[x] grep "exit 1"` → match (TEST-10 fails workflow on mismatch)
- `[x] File line count: 97` (≥ min_lines: 60)

Commit verification:

- `[x] git log --oneline | grep "05975f7"` → `feat(05-10): add tag-triggered release workflow with cosign + syft + goreleaser`

---
*Phase: 05-oss-hygiene-release-cicd*
*Completed: 2026-05-05*
