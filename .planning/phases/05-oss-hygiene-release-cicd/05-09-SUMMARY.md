---
phase: 05-oss-hygiene-release-cicd
plan: 09
subsystem: infra
tags: [goreleaser, cosign, sigstore, syft, sbom, homebrew, aur, scoop, release, cicd]

# Dependency graph
requires:
  - phase: 05-oss-hygiene-release-cicd
    provides: "LICENSE (Plan 00), CHANGELOG.md (Plan 03), Makefile manpages target (Plan 08), cmd/burrow/main.go version ldflags (existing), shell completion scripts (Phase 4)"
provides:
  - ".goreleaser.yaml: complete v2.15+ release pipeline (build + archive + checksum + sign + sbom + brews + aurs + scoops)"
  - "6-binary cross-compile matrix (linux/darwin/windows × amd64/arm64)"
  - "cosign keyless signing block (Sigstore Fulcio CA via GitHub OIDC) — .sig + .crt per artifact"
  - "syft SPDX JSON SBOM per archive (*.sbom.json)"
  - "Three distribution channels: Homebrew tap (sandwich/homebrew-tap), AUR (burrow-bin), Scoop bucket (sandwich/scoop-bucket)"
  - "Pre-build hooks: go mod tidy + go mod download + make manpages (so man/man1/burrow.1 is archived)"
  - "Archive bundling: LICENSE + README.md + CHANGELOG.md + man/man1/burrow.1 alongside binary"
  - "tar.gz on unix, zip on windows via format_overrides; checksums.txt SHA-256"
  - "skip_upload: auto on all 3 distribution channels (snapshot builds skip cross-repo push)"
affects: [05-10-release-workflow]

# Tech tracking
tech-stack:
  added:
    - goreleaser v2.15+ (release-time only, not a runtime dep — invoked by Plan 10's release.yml workflow)
    - cosign (sign-blob, keyless) — invoked by goreleaser at release time
    - syft (SPDX JSON SBOM) — invoked by goreleaser at release time
  patterns:
    - "Single config file drives the entire release pipeline (build + archive + checksum + sign + sbom + brews + aurs + scoops)"
    - "skip_upload: auto on cross-repo publication channels — keeps snapshot/dry-run builds from polluting tap/bucket"
    - "ldflags inject -X main.version/.commit/.date using goreleaser's deterministic .Version / .ShortCommit / .CommitDate template fields"
    - "format_overrides switches archive format per-OS (tar.gz default → zip on windows) without duplicating the archive entry"
    - "Pre-build hook chain runs `make manpages` so generated artifacts are present at archive time"

key-files:
  created:
    - .goreleaser.yaml
  modified: []

key-decisions:
  - "Used homebrew_casks (not homebrew_formulas) per CONTEXT.md decision — Casks repository tracks formula via the existing sandwich/homebrew-tap and supports manpages: + completions: blocks natively"
  - "Pinned -s -w in ldflags as standard goreleaser convention even though CONTEXT defers binary-size optimization — the strip flags are universal Go release defaults; keeping them off would be the unusual choice"
  - "skip_upload: auto on every distribution channel — `goreleaser release --snapshot` (Plan 10's first dry-run) won't push to homebrew-tap/AUR/scoop-bucket; only real `v*` tag releases publish"
  - "AUR package name is burrow-bin (binary package convention for Go projects); maintainer email sandwich.farm@protonmail.com per CONTEXT"
  - "Pre-build hook runs `make manpages` (not `go run ./cmd/burrow-manpages > man/man1/burrow.1` directly) — keeps the source of truth in the Makefile and avoids drift between `make manpages` (Plan 08) and goreleaser's hook"
  - "Used `formats: [tar.gz]` + `format_overrides` (plural-formats v2 schema) — not the deprecated singular `format:` field"
  - "private_key references `{{ .Env.AUR_KEY }}` env var — Plan 10's release.yml will inject from a GitHub Actions secret; never committed to repo"

patterns-established:
  - "Goreleaser v2 schema: top-level `version: 2` is mandatory; `formats:` (plural) replaces `format:` (deprecated singular)"
  - "Reproducible builds: -trimpath flag + mod_timestamp from CommitTimestamp + CGO_ENABLED=0 → fully-static, build-host-independent binaries"
  - "Cosign keyless via Sigstore Fulcio: --yes flag skips interactive Y/N prompt; COSIGN_EXPERIMENTAL=1 enables keyless mode; --output-certificate + --output-signature emit .crt + .sig sibling files"
  - "Release verification recipe inlined into the GitHub release header: users see the cosign verify-blob command directly on the release page"
  - "Distribution channels declared in goreleaser config — no separate manifest files for Homebrew/AUR/Scoop; goreleaser auto-generates per-release"

requirements-completed: [REL-01, REL-02, REL-03, REL-04, REL-05, REL-06, REL-07]

# Metrics
duration: 1 min
completed: 2026-05-05
---

# Phase 5 Plan 9: Goreleaser Pipeline Summary

**Single `.goreleaser.yaml` file (188 lines) drives the entire v1 release pipeline: 6-binary cross-compile, archives with bundled docs/manpage, SHA-256 checksums, cosign keyless signatures, syft SBOMs, and three auto-managed package-manager channels (Homebrew tap, AUR, Scoop bucket).**

## Performance

- **Duration:** 1 min
- **Started:** 2026-05-05T10:17:05Z
- **Completed:** 2026-05-05T10:18:10Z
- **Tasks:** 1
- **Files modified:** 1 (created)

## Accomplishments

- `.goreleaser.yaml` v2.15+ schema landed at repo root (188 lines, parses cleanly via `python3 -c 'import yaml; yaml.safe_load(...)'`)
- Build matrix: 6 binaries from a single `v*` tag — `linux/{amd64,arm64}`, `darwin/{amd64,arm64}`, `windows/{amd64,arm64}`, all `CGO_ENABLED=0` static + `-trimpath` reproducible
- Archive shape: `burrow_<version>_<os>_<arch>.<ext>` with tar.gz default and `format_overrides` to zip on windows; LICENSE, README.md, CHANGELOG.md, man/man1/burrow.1 bundled alongside the binary
- Supply-chain hooks wired: SHA-256 `checksums.txt`, cosign `.sig`+`.crt` per artifact (Sigstore Fulcio + GitHub OIDC), syft SPDX JSON SBOM per archive
- Distribution channels declared: `homebrew_casks` → `sandwich/homebrew-tap`, `aurs` → `aur.archlinux.org/burrow-bin.git` (maintainer `sandwich.farm@protonmail.com`), `scoops` → `sandwich/scoop-bucket`; all three carry `skip_upload: auto` so snapshot builds don't pollute external repos
- Pre-build hook chain runs `go mod tidy && go mod download && make manpages` so `man/man1/burrow.1` is generated and present when the archive step runs
- ldflags inject `-X main.version={{.Version}}` `-X main.commit={{.ShortCommit}}` `-X main.date={{.CommitDate}}` matching the variable names in `cmd/burrow/main.go` (verified: lines 11–13 of main.go declare `version`, `commit`, `date`)
- Release header pre-renders the `cosign verify-blob` recipe with `--certificate-identity-regexp` so every GitHub release page documents verification inline

## Task Commits

1. **Task 1: Write `.goreleaser.yaml` — full v2.15+ pipeline** — `38b25a7` (feat)

**Plan metadata:** _will be appended after this SUMMARY commits_

## Files Created/Modified

- `.goreleaser.yaml` — Full goreleaser v2 release config (188 lines): version + project_name + before.hooks + builds + archives + checksum + snapshot + sboms + signs + changelog + release + homebrew_casks + aurs + scoops

## Decisions Made

- **homebrew_casks over homebrew_formulas** — CONTEXT.md selected Casks; matches the existing `sandwich/homebrew-tap` repo and supports `manpages:` and `completions:` blocks natively without extra Brewfile shipping.
- **`-s -w` in ldflags** — Standard Go release default; CONTEXT defers binary-size optimization but the strip flags are universal and harmless.
- **`skip_upload: auto`** — Each of homebrew/aurs/scoops carries this, so `goreleaser release --snapshot` (Plan 10's first dry-run) does NOT push to the cross-repo tap/AUR/bucket; only real `v*` tag releases publish.
- **AUR package name `burrow-bin`** — Standard Arch convention for binary package distribution from Go upstream.
- **`make manpages` (not direct `go run`)** — Keeps the manpage generator path in the Makefile (Plan 08's source of truth); goreleaser's pre-build hook delegates rather than duplicating the generator invocation.
- **`formats: [tar.gz]` + `format_overrides`** — V2 schema (plural); the singular `format:` field is deprecated.
- **`private_key: "{{ .Env.AUR_KEY }}"`** — Reads from environment at release time; Plan 10's release.yml will inject from a GitHub Actions secret. Never committed to the repo.

## Deviations from Plan

None - plan executed exactly as written. The plan's `<action>` block specified the exact YAML content; the file was written verbatim, all 27 acceptance-criteria grep checks passed, Python's `yaml.safe_load` confirmed schema validity, and `goreleaser` is not installed locally (the plan explicitly notes the release workflow in Plan 10 catches schema errors authoritatively).

## Issues Encountered

None. The plan's read_first context (Plan 04-02 SUMMARY hand-off, Makefile, LICENSE) plus the pre-extracted `<interfaces>` block were sufficient to write the file in one pass without exploration.

**Note on Phase 4 risk:** the open question of `generate_completions_from_executable: true` compatibility with burrow's hand-rolled (non-Cobra) completion subcommand is preserved as a Plan 10 first-snapshot test concern — the current `homebrew_casks.completions:` block points at script paths (`completions/burrow.bash`, `completions/_burrow`, `completions/burrow.fish`) which goreleaser will populate by invoking `./burrow completion <shell> > <path>` during release. If that invocation fails on the non-Cobra CLI, fallback is `extra_files:` referencing pre-generated scripts shipped via the Phase 4 templates. This will be verified during Plan 10's `goreleaser release --snapshot --clean --skip=publish,sign` smoke run.

## User Setup Required

None - no external service configuration required at this plan's level. Plan 10's release workflow will require GitHub repository secrets (`AUR_KEY` SSH private key for `aur.archlinux.org/burrow-bin.git` push); those are configured in the GitHub repository Settings → Secrets when the maintainer first cuts a `v*` tag.

## Next Phase Readiness

- **Plan 05-10 (release.yml workflow)** is unblocked. The thin GitHub Actions wrapper need only:
  - Trigger on `push: tags: ['v*']`
  - Set `permissions: { id-token: write, contents: write }` (id-token for cosign keyless OIDC; contents for the GitHub release upload)
  - Install Go, syft, cosign
  - Run `goreleaser release --clean`
  - Inject `AUR_KEY` from secrets, `GITHUB_TOKEN` from runner default
  - Add the TEST-10 version-drift assertion (`./burrow version | head -1 | grep -q "${GITHUB_REF_NAME#v}"`)
- **REL-01 through REL-07 are config-level closed.** All seven release requirements are satisfied by the .goreleaser.yaml content; the workflow file is the trigger, not the recipe.
- **No blockers.** Plan 10 is the final plan in Phase 5; once it lands, Phase 5 closes and milestone v1.0.0 is one tag away.

## Self-Check: PASSED

**File existence:**
- `[ -f .goreleaser.yaml ]` → FOUND (188 lines)

**Commit existence:**
- `git log --oneline | grep 38b25a7` → FOUND: `38b25a7 feat(05-09): add .goreleaser.yaml v2 release pipeline`

**Acceptance criteria (27 grep checks + 1 Python YAML parse) — all PASS:**
- `version: 2` ✓
- `linux`, `darwin`, `windows` ✓
- `amd64`, `arm64` ✓
- `checksums.txt` + `algorithm: sha256` ✓
- `cosign` + `COSIGN_EXPERIMENTAL=1` ✓
- `syft` + `spdx-json` ✓
- `homebrew_casks:` + `homebrew-tap` + `license: MIT` ✓
- `aurs:` + `sandwich.farm@protonmail.com` + `aur.archlinux.org` ✓
- `scoops:` + `scoop-bucket` ✓
- `make manpages` (pre-build hook) ✓
- `main.version`, `main.commit`, `main.date` (ldflags match cmd/burrow/main.go) ✓
- `format_overrides:` + `zip` (windows) ✓
- `LICENSE`, `README.md`, `CHANGELOG.md`, `man/man1/burrow.1` in archive files block ✓
- `python3 -c 'import yaml; yaml.safe_load(open(".goreleaser.yaml"))'` → exit 0 ✓
- `goreleaser check` not run — `goreleaser` binary not installed locally; Plan 10's release workflow will catch any schema errors authoritatively (plan acknowledges this best-effort fallback)

**Plan-level verification:**
- All 6 OS/arch combos present ✓
- All 3 distribution channels (brews, aurs, scoops) declared ✓
- cosign + syft blocks present ✓
- `make manpages` pre-build hook present ✓
- `license: MIT` set in homebrew_casks ✓
- File line count (188) exceeds plan's `min_lines: 130` artifact constraint ✓

---
*Phase: 05-oss-hygiene-release-cicd*
*Completed: 2026-05-05*
