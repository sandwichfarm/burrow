---
phase: 05-oss-hygiene-release-cicd
plan: 04
subsystem: docs
tags: [readme, install, homebrew, aur, scoop, github-releases, cosign, sbom]

requires:
  - phase: 05-oss-hygiene-release-cicd
    provides: 05-03 CHANGELOG.md (referenced indirectly — release artifacts ship alongside changelog)
provides:
  - "README.md `## Install` H2 section listing all 4 user-facing channels (Homebrew, AUR, Scoop, GitHub Releases)"
  - "User-facing install commands hoisted above the source-build path (above the fold)"
  - "cosign verify-blob recipe + SBOM/checksum advertising for the GitHub Releases channel"
  - "`### From source` sub-section preserving every original Setup/Build/Test/Install/Optional analyzer step at H4"
affects: [05-09 (.goreleaser.yaml — install commands MUST resolve to homebrew_casks/aurs/scoops blocks), v1.0.0 first-time-user discovery, project Core Value (\"anyone can install in one command\")]

tech-stack:
  added: []
  patterns:
    - "User-facing install paths first; source-build preserved as a sub-section under the same H2"
    - "Per-channel H3 sub-sections (macOS / Linux / Windows / Pre-built / From source) so package-manager users skim past From source without scrolling"

key-files:
  created: []
  modified: [README.md]

key-decisions:
  - "Inserted plan-supplied content verbatim — install snippet wording matches CONTEXT.md \"specifics\" block 1:1 so any future rewording happens in CONTEXT first"
  - "Demoted former `## Install (from source)` to `### From source` (H3) and bumped its 6 sub-sections from H3 to H4 (Prerequisites/Clone/Build/Test/Install/Optional analyzer binary) — preserves the source-build path users without keeping it as the primary install story"
  - "cosign verify-blob recipe uses `--certificate-identity-regexp 'https://github\\.com/sandwich/burrow/'` (regexp, not exact match) — covers any subject path goreleaser emits per release artifact without requiring per-tag README updates"
  - "Tap reference written as `sandwich/tap/burrow` (Homebrew shorthand for `sandwich/homebrew-tap`) — matches the goreleaser convention 05-09 will publish to"

patterns-established:
  - "Install README pattern: H2 Install -> per-channel H3 (Homebrew, AUR, Scoop, Pre-built binary, From source) -> source-build path demoted to last H3 with H4 sub-sections"
  - "Pre-built binary section advertises supply-chain artifacts (checksums.txt, *.sig + *.crt, *.sbom.json) inline with the verify-blob recipe — discoverable without needing a separate SECURITY.md jump"

requirements-completed: [HYG-01]

duration: 54s
completed: 2026-05-05
---

# Phase 5 Plan 4: README Install Section Summary

**README.md now opens with `brew install sandwich/tap/burrow` plus AUR, Scoop, and signed GitHub Releases — source-build path preserved verbatim under a `### From source` sub-section.**

## Performance

- **Duration:** 54s
- **Started:** 2026-05-05T09:55:17Z
- **Completed:** 2026-05-05T09:56:11Z
- **Tasks:** 1 / 1
- **Files modified:** 1 (README.md, +49 lines / -7 lines net = 229 total lines, was 188)

## Accomplishments

- New top-level `## Install` H2 inserted directly after the `# burrow` H1 + one-line description
- Four user-facing install paths listed in priority order: Homebrew (macOS/Linux), AUR (Arch), Scoop (Windows), Pre-built binary (GitHub Releases) with cosign verification recipe
- Existing `## Install (from source)` content preserved verbatim — heading renamed to `### From source` (demoted to H3 under the new H2) and its 6 sub-sections (Prerequisites/Clone/Build/Test/Install/Optional analyzer binary) demoted from H3 to H4
- `## Setup`, `## Usage`, `## Contracts + Scraping` and the analyzer-protocol footer left UNTOUCHED (verified by automated grep chain)
- Pre-built binary section advertises the full supply-chain artifact set (`checksums.txt`, `*.sig` + `*.crt`, `*.sbom.json`) so verifiers find the cosign recipe inline

## Task Commits

1. **Task 1: Add `## Install` section listing all 4 channels; preserve existing source-build content** — `77f4260` (docs)

**Plan metadata commit:** appended after this SUMMARY (state + roadmap update).

## Files Created/Modified

- `README.md` (MODIFIED, 229 lines, was 188) — Added `## Install` H2 with 4 channel sub-sections (Homebrew/AUR/Scoop/Pre-built binary). Demoted former `## Install (from source)` heading to `### From source` and its 6 sub-sections from H3 to H4. No other section touched.

## Decisions Made

- **Plan-supplied content reproduced verbatim** — the install snippet, cosign recipe, and SBOM/checksum advertising matched the plan body exactly so CONTEXT.md "specifics" block (Phase 5) remains the single source of truth for install wording.
- **`### From source` instead of inlining or removing** — keeps the source-build path discoverable for contributors / Go developers / non-distro-channel users without making it the first thing a visitor sees. Demotion is purely structural (no content reflow).
- **cosign `--certificate-identity-regexp` rather than exact `--certificate-identity`** — verify recipe stays valid across release tags (the OIDC subject path includes the workflow ref, which changes per release). Regexp pinned to `https://github\.com/sandwich/burrow/` covers all valid issuers.
- **Tap reference `sandwich/tap/burrow`** — Homebrew shorthand for `sandwich/homebrew-tap`; matches the goreleaser convention 05-09 will publish to (locked in CONTEXT.md decisions block).

## Deviations from Plan

None - plan executed exactly as written. The plan supplied the full insert content and the H3->H4 demotion list; the Edit applied it verbatim and verified via the plan-supplied automated grep chain (11/11 tokens) plus all acceptance bullet points.

## Issues Encountered

None.

## Verification

Plan-supplied automated check passes (11/11 tokens):

```
grep -q "^## Install$" README.md && \
  grep -q "brew install sandwich/tap/burrow" README.md && \
  grep -q "yay -S burrow" README.md && \
  grep -q "scoop bucket add sandwich" README.md && \
  grep -q "GitHub Releases" README.md && \
  grep -q "cosign verify-blob" README.md && \
  grep -q "^### From source$" README.md && \
  grep -q "^## Setup$" README.md && \
  grep -q "^## Usage$" README.md && \
  grep -q "^## Contracts + Scraping$" README.md && \
  ! grep -q "^## Install (from source)$" README.md
```

Acceptance criteria (all PASS):

- [x] `grep -c "^## Install$" README.md` returns 1 (new top-level Install section exists)
- [x] `grep -c "^## Install (from source)$" README.md` returns 0 (old heading was renamed/demoted)
- [x] `grep -q "^### From source$" README.md` returns 0 (new H3 sub-section exists)
- [x] File contains literal install commands: `brew install sandwich/tap/burrow`, `yay -S burrow`, `scoop bucket add sandwich`, `scoop install burrow`
- [x] File contains GitHub Releases verification: `cosign verify-blob`, `checksums.txt`, `sbom.json`
- [x] Sections preserved (still present at original H2 level): `## Setup`, `## Usage`, `## Contracts + Scraping`
- [x] Sub-sections under new `### From source`: `#### Prerequisites`, `#### Clone`, `#### Build`, `#### Test`, `#### Install`, `#### Optional analyzer binary` (all demoted from H3 to H4)
- [x] File starts with `# burrow` (H1 unchanged); one-line description (`Bunny.net CLI written in Go`) preserved
- [x] `wc -l README.md` returns 229 lines (>=180 required)

Section ordering observed (`grep -n "^##\? "`):

```
1:# burrow
5:## Install
7:### macOS / Linux (Homebrew)
13:### Arch Linux (AUR)
21:### Windows (Scoop)
28:### Pre-built binary (GitHub Releases)
47:### From source
49:#### Prerequisites
56:#### Clone
63:#### Build
85:#### Test
92:#### Install
117:#### Optional analyzer binary
126:## Setup
151:## Usage
183:## Contracts + Scraping
```

## User Setup Required

None - no external service configuration required. The README is a static repository document; the install commands resolve once Phase 5 Wave 3 (05-09 .goreleaser.yaml) publishes the actual `sandwich/homebrew-tap`, AUR `burrow` package, and `sandwich/scoop-bucket` distribution targets.

## Next Phase Readiness

- HYG-01 closed at the README-discoverability layer (the LICENSE file landed in 05-00; the install discoverability lock landed here).
- Phase 5 Wave 0 complete: 05-00 (LICENSE) ✓, 05-01 (CONTRIBUTING/CoC/SECURITY) ✓, 05-02 (issue/PR templates) ✓, 05-03 (CHANGELOG) ✓, 05-04 (README Install) ✓.
- Wave 1+ unblocked: `.golangci.yml`, `tools.go` (mango), CI matrix, manpages, `.goreleaser.yaml`, release workflow.
- Phase 5 Wave 3 (05-09 `.goreleaser.yaml`) MUST publish `homebrew_casks` -> `sandwich/homebrew-tap`, `aurs` -> `burrow`, `scoops` -> `sandwich/scoop-bucket` exactly as advertised in the README — the README is now the contract for the distribution naming.
- The cosign verify-blob recipe assumes the release workflow uses keyless OIDC signing (locked in CONTEXT.md decisions). 05-10 release workflow MUST emit `*.sig` + `*.crt` per artifact and a `*.sbom.json` per archive — the README advertises both today.

## Self-Check: PASSED

- [x] README.md modified at /home/sandwich/Develop/burrow/README.md (229 lines, was 188)
- [x] Task commit 77f4260 exists in git log

---
*Phase: 05-oss-hygiene-release-cicd*
*Completed: 2026-05-05*
