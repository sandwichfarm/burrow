---
phase: 05-oss-hygiene-release-cicd
plan: 03
subsystem: docs
tags: [changelog, keep-a-changelog, semver, release, oss-hygiene]

requires:
  - phase: 01-http-stability-credential-hardening
    provides: User-visible Phase 1 deliverables credited in [1.0.0] (BoundedRead, RateLimitedTransport, RetryTransport, x/net/html walker, plaintext-fallback warnings)
  - phase: 02-contract-bundling-key-scope
    provides: User-visible Phase 2 deliverables credited in [1.0.0] (//go:embed contract, layered Resolve chain, Merge sync semantics, key_scope warnings, per-service base URLs, doctor expansion)
  - phase: 03-output-formatter-ux-polish
    provides: User-visible Phase 3 deliverables credited in [1.0.0] (Formatter interface, --output json|yaml|table|tsv, version --json, --debug, NO_COLOR, --help examples)
  - phase: 04-shell-completions
    provides: User-visible Phase 4 deliverables credited in [1.0.0] (completion bash|zsh|fish|powershell, contract-aware paths, offline-by-construction)
provides:
  - CHANGELOG.md at repo root in Keep a Changelog 1.1.0 format
  - [Unreleased] forward-section for ongoing PRs to amend
  - [1.0.0] hand-written entry summarizing Phase 1-5 user-visible outcomes
  - Compare/release link references at file footer
affects: [05-09 .goreleaser.yaml (release_notes can reference CHANGELOG), 05-04 README.md Install section, future PRs (PR template requires CHANGELOG update for user-visible changes)]

tech-stack:
  added: [Keep a Changelog 1.1.0 format]
  patterns: [hand-written v1 entry; future versions append on top of [Unreleased]]

key-files:
  created: [CHANGELOG.md]
  modified: []

key-decisions:
  - "Used CONTEXT.md / plan-body verbatim Markdown for the [1.0.0] entry — every Phase 1-5 user-visible bullet pinned in CONTEXT 'specifics' is reproduced 1:1 to keep traceability with phase SUMMARY frontmatter"
  - "YYYY-MM-DD placeholder retained on the [1.0.0] heading; maintainer fills the actual date when tagging v1.0.0"
  - "Compare-link / release-link footer references kept even though v1.0.0 tag does not yet exist — they resolve correctly the moment the tag lands"

patterns-established:
  - "CHANGELOG amendment workflow: PRs add bullets under [Unreleased]; tag-time moves them under a new ## [version] heading"
  - "Categorical structure (Added/Changed/Deprecated/Removed/Fixed/Security) declared in HTML comment under [Unreleased] for contributor self-service"

requirements-completed: [HYG-06]

duration: 1m 22s
completed: 2026-05-05
---

# Phase 5 Plan 3: CHANGELOG.md with hand-written [1.0.0] Summary

**Keep a Changelog 1.1.0 file at repo root with [Unreleased] forward-section and a curated [1.0.0] entry crediting every Phase 1-5 user-visible deliverable.**

## Performance

- **Duration:** 1m 22s
- **Started:** 2026-05-05T09:51:51Z
- **Completed:** 2026-05-05T09:53:13Z
- **Tasks:** 1 / 1
- **Files modified:** 1 (created CHANGELOG.md)

## Accomplishments

- `CHANGELOG.md` at repo root following Keep a Changelog 1.1.0 format
- `[Unreleased]` forward-section with category cheat-sheet (Added / Changed / Deprecated / Removed / Fixed / Security) for future PRs
- `[1.0.0] - YYYY-MM-DD` entry summarizing Phase 1-5 user-visible outcomes:
  - **Phase 1:** BoundedRead, RateLimitedTransport, RetryTransport (method-gated, full-jitter), Retry-After parsing, x/net/html walker + ShapeHash, plaintext-fallback warnings (STAB-05), CI Keychain auto-skip (STAB-06)
  - **Phase 2:** //go:embed bundled contract (202 endpoints), layered Resolve chain, Merge sync, key_scope annotations, per-service base URL env vars, doctor expansion
  - **Phase 3:** Formatter interface, --output across all read commands, version --json wire shape, --debug with header redaction, NO_COLOR + --no-color, --help examples + grouped root help, stdout-purity invariant
  - **Phase 4:** completion bash|zsh|fish|powershell, contract-aware path completion, unshare -rn offline 200ms test
  - **Phase 5:** OSS hygiene files, multi-platform binaries, cosign keyless signing, syft SBOM, Homebrew/AUR/Scoop distribution, mango manpages, CI matrix (Go 1.21 + 1.22 × 3 OS), version-drift release assertion
- Footer compare/release link references for `[Unreleased]` and `[1.0.0]` (resolve once `v1.0.0` tag lands)

## Task Commits

1. **Task 1: Write CHANGELOG.md with [1.0.0] entry** — `55e5d5c` (docs)

**Plan metadata commit:** appended after this SUMMARY (state + roadmap update).

## Files Created/Modified

- `CHANGELOG.md` (NEW, 67 lines) — Keep a Changelog 1.1.0 file at repo root; [Unreleased] + [1.0.0] sections + footer link references

## Decisions Made

- Reproduced the plan-body Markdown verbatim — CONTEXT.md "specifics" block (Phase 1-5 deliverables) is the single source of truth for v1.0.0 highlights, and pinning bullet wording 1:1 keeps SUMMARY traceability tight.
- `YYYY-MM-DD` placeholder kept on the `[1.0.0]` heading — the maintainer substitutes the actual release date at tag time; this avoids drift between SUMMARY mtime and the tagged release date.
- Footer link refs (`[Unreleased]:` compare URL, `[1.0.0]:` releases URL) included pre-tag — they're inert today and resolve correctly the moment `v1.0.0` is tagged.

## Deviations from Plan

None - plan executed exactly as written. The plan supplied the full CHANGELOG content; Task 1 wrote it verbatim and verified it against the automated grep chain plus all acceptance bullet points.

## Issues Encountered

None.

## Verification

Plan-supplied automated check passes (11/11 tokens):

```
test -f CHANGELOG.md && \
  grep -q "Keep a Changelog" CHANGELOG.md && \
  grep -q "## \[Unreleased\]" CHANGELOG.md && \
  grep -q "## \[1.0.0\]" CHANGELOG.md && \
  grep -q "BoundedRead" CHANGELOG.md && \
  grep -q "go:embed" CHANGELOG.md && \
  grep -q "Formatter" CHANGELOG.md && \
  grep -q "completion bash" CHANGELOG.md && \
  grep -q "cosign" CHANGELOG.md && \
  grep -q "muesli/mango" CHANGELOG.md && \
  grep -q "Semantic Versioning" CHANGELOG.md
```

Acceptance criteria (all PASS):

- [x] `test -f CHANGELOG.md` — exit 0
- [x] Phase 1 highlights present: BoundedRead, RateLimitedTransport, Retry-After, STAB-05, plaintext, CI Keychain auto-skip
- [x] Phase 2 highlights present: go:embed, Merge, key_scope, BURROW_STREAM_BASE_URL
- [x] Phase 3 highlights present: Formatter, --output json|yaml|table|tsv, version --json, --debug, NO_COLOR
- [x] Phase 4 highlights present: completion bash, unshare, 200ms
- [x] Phase 5 highlights present: cosign, syft, muesli/mango, Homebrew, AUR, Scoop, 1.21 AND 1.22
- [x] Footer link references: `[Unreleased]:` and `[1.0.0]:`
- [x] `wc -l CHANGELOG.md` returns 67 lines (≥60 required)
- [x] `grep -c "^## " CHANGELOG.md` returns 2 (≥2 required: Unreleased + 1.0.0)

## User Setup Required

None - no external service configuration required. The CHANGELOG is a static repository document.

## Next Phase Readiness

- HYG-06 closed. Phase 5 Wave 0 progresses: 05-00 (LICENSE) ✓, 05-01 (CONTRIBUTING/CoC/SECURITY) ✓, 05-02 (issue/PR templates) ✓, 05-03 (CHANGELOG) ✓.
- Remaining Wave 0: 05-04 (README.md Install section update — will reference CHANGELOG indirectly via the install snippet).
- Wave 1+ unblocked for `.golangci.yml`, `tools.go` (mango), CI matrix, manpages, `.goreleaser.yaml`, release workflow.
- The PR template from 05-02 already requires "CHANGELOG updated for user-visible changes" — that contract now has its target document on disk.

## Self-Check: PASSED

- [x] CHANGELOG.md exists at /home/sandwich/Develop/burrow/CHANGELOG.md
- [x] Task commit 55e5d5c exists in git log

---
*Phase: 05-oss-hygiene-release-cicd*
*Completed: 2026-05-05*
