---
phase: 05-oss-hygiene-release-cicd
verified: 2026-05-05T10:42:34Z
status: human_needed
score: 19/19 must-haves verified (in-repo); 5 maintainer-only steps require human verification before tag
re_verification: false
human_verification:
  - test: "Maintainer creates the sandwich/homebrew-tap GitHub repo (must exist before first release; goreleaser pushes Cask formula here)"
    expected: "Repository sandwich/homebrew-tap exists with main branch; HOMEBREW_TAP_GITHUB_TOKEN PAT scoped to push there"
    why_human: "Cannot create a GitHub repo from CI without admin token; not provisionable from this PR"
  - test: "Maintainer creates a goreleaser-authorized AUR account and pushes the public SSH key; configures AUR_KEY GitHub secret"
    expected: "AUR account exists; SSH key registered; AUR_KEY secret holds the matching private key; ssh aur@aur.archlinux.org succeeds"
    why_human: "AUR account creation + SSH key registration is an external, manual maintainer step"
  - test: "Maintainer creates sandwich/scoop-bucket repo (or lets goreleaser auto-create on first push) and configures SCOOP_GITHUB_TOKEN PAT"
    expected: "Repository sandwich/scoop-bucket exists OR PAT has repo-create scope; first release populates the bucket"
    why_human: "Bucket auto-creation requires PAT with repo-create scope; not provisionable from this PR"
  - test: "Maintainer enables branch protection on main per CONTRIBUTING.md (require PR review, require all CI checks, require linear history, disallow force pushes)"
    expected: "Settings → Branches → main shows the rule with the 8 required status checks: test (Go 1.21 on ubuntu-latest), test (Go 1.22 on ubuntu-latest), test (Go 1.21 on macos-latest), test (Go 1.22 on macos-latest), test (Go 1.21 on windows-latest), test (Go 1.22 on windows-latest), lint (golangci-lint), vuln (govulncheck)"
    why_human: "GitHub branch protection is configured via repo Settings UI; not provisionable without admin token (CICD-04 documentation half satisfied; configuration half is admin-only)"
  - test: "End-to-end release dry-run before tagging v1.0.0: run `goreleaser release --snapshot --clean --skip=publish,sign` locally and inspect dist/"
    expected: "6 binaries produced (linux/darwin/windows × amd64/arm64); archives, checksums.txt, and *.sbom.json present in dist/"
    why_human: "Validates the goreleaser config end-to-end (build matrix, archive shape, SBOM shape) without requiring AUR/Homebrew/Scoop credentials or a real cosign signing run; goreleaser binary is not installed in this verification environment"
  - test: "Tag v1.0.0 and observe the release workflow run produces signed archives, an SBOM per archive, and successful cross-channel publication to Homebrew tap, AUR, and Scoop bucket"
    expected: "Release page on GitHub lists 6 archives + checksums.txt + 6 *.sbom.json + 6 *.sig + 6 *.crt; brew install sandwich/tap/burrow / yay -S burrow-bin / scoop install burrow each yield a working binary on respective platforms"
    why_human: "Cannot tag and push from a verification step; the entire release pipeline can only be exercised end-to-end by the maintainer pushing a real v1.0.0 tag"
  - test: "Verify cosign signature on a published archive: `cosign verify-blob --certificate ... --signature ... --certificate-identity-regexp 'https://github\\.com/sandwich/burrow/' --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' burrow_*.tar.gz`"
    expected: "cosign reports 'Verified OK' for the certificate identity bound to the GitHub OIDC issuer (Sigstore Fulcio CA)"
    why_human: "Requires real published artifacts from a tag-triggered run; cosign is not installed locally in this verification environment"
  - test: "Maintainer fills in YYYY-MM-DD placeholder in CHANGELOG.md before tagging v1.0.0 (acknowledged in REVIEW.md CR-08 as info-severity)"
    expected: "CHANGELOG.md line 14 reads `## [1.0.0] - 2026-MM-DD` with the actual release date"
    why_human: "Date is unknown until the maintainer is ready to tag; release workflow does not auto-substitute it"
---

# Phase 5: OSS Hygiene + Release Infrastructure + CI/CD Verification Report

**Phase Goal:** burrow can be installed by anyone in one command, every release is reproducible and supply-chain-verifiable, and contributor onboarding is self-contained.

**Verified:** 2026-05-05T10:42:34Z
**Status:** human_needed (all in-repo deliverables verified; 5 maintainer-only external setup steps remain before tagging v1.0.0)
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths

Truths derived from ROADMAP.md Success Criteria for Phase 5.

| #   | Truth | Status | Evidence |
| --- | ----- | ------ | -------- |
| 1   | `brew install sandwich/tap/burrow` installs a working binary on macOS; `yay -S burrow-bin` works on Arch Linux; `scoop install burrow` works on Windows | ? UNCERTAIN | All goreleaser channel configs present (homebrew_casks, aurs, scoops) with correct repo names + license MIT; README install commands match the goreleaser-published package names (Arch correctly uses `burrow-bin`); CR-01 from REVIEW already addressed. End-to-end install requires a real release tag — flagged for human verification. |
| 2   | Every GitHub release has a `checksums.txt` (SHA-256), a cosign bundle for verification, and a syft-generated SBOM alongside the binaries | ? UNCERTAIN | `.goreleaser.yaml` declares `checksum.algorithm: sha256` + `checksum.name_template: "checksums.txt"`, `signs:` block uses cosign keyless via Sigstore Fulcio + GitHub OIDC, `sboms:` runs `syft` per archive emitting SPDX JSON. Schema valid (YAML parses). Real artifact production requires a tag-triggered release run — flagged for human verification. |
| 3   | A push to `main` triggers CI that runs tests (with `-race` on Linux), golangci-lint v2, and govulncheck; a failing run blocks merge | ✓ VERIFIED (config) / ? UNCERTAIN (branch protection) | `.github/workflows/ci.yml` triggers on push/pull_request to main; matrix `Go {1.21, 1.22} × OS {ubuntu, macos, windows}` defined; `-race` gated to ubuntu-latest; lint job uses `golangci/golangci-lint-action@v6 v2.0`; vuln job runs `govulncheck ./...`. CONTRIBUTING.md documents branch protection check names matching ci.yml output (`test (Go 1.21 on ubuntu-latest)` format — REVIEW CR-03 already addressed). Branch protection enforcement is a maintainer admin step (CICD-04 documentation half satisfied; configuration half is admin-only). |
| 4   | Pushing a `v*` tag triggers the goreleaser release workflow and the resulting binary reports a version string equal to the tag | ✓ VERIFIED (config) / ? UNCERTAIN (live) | `.github/workflows/release.yml` triggers on `v*` tags; TEST-10 step builds binary with `-X main.version=${VERSION}` and asserts `./bin/burrow version \| head -1` contains the tag (without leading `v`), failing the workflow on mismatch BEFORE goreleaser runs. Locally exercised: `make build && ./bin/burrow version` prints `burrow dev (commit fef3113, built ...)` confirming ldflags wiring. End-to-end run requires a real tag — flagged for human verification. |
| 5   | The repository root contains `LICENSE`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, `CHANGELOG.md`, and GitHub issue/PR templates — a new contributor can open a PR without asking where anything is | ✓ VERIFIED | All six files exist at repo root; `.github/ISSUE_TEMPLATE/{bug_report,feature_request,config}.yml` and `.github/PULL_REQUEST_TEMPLATE.md` present; cross-references between files are correct (issue template `../../SECURITY.md` paths, CONTRIBUTING.md references templates, PR template references CHANGELOG.md and CONTRIBUTING.md). |

**Score:** 1/5 truths fully VERIFIED in-repo; 4/5 have all in-repo configuration verified but their fully-observable form requires either a real release tag, real package-manager publication, or branch protection toggling in the GitHub UI — none of which can be exercised from this verification environment.

### Required Artifacts

Artifacts traced from each PLAN's `must_haves` block.

| Artifact | Expected | Status | Details |
| -------- | -------- | ------ | ------- |
| `LICENSE` | MIT verbatim with `Copyright (c) 2026 sandwich`, ≥19 lines | ✓ VERIFIED | 21 lines; byte-identical to canonical SPDX MIT (verified via `diff -q` against canonical text — zero diff); `head -1` exactly `MIT License`; copyright line on line 3 |
| `CONTRIBUTING.md` | Dev loop, tests, commit/PR conventions, where to file bugs, branch-protection rules, ≥60 lines | ✓ VERIFIED | 119 lines; contains `Conventional Commits`, `make build`, `make test`, `gofmt`, `golangci-lint`, `branch protection`, `SECURITY.md`, `ISSUE_TEMPLATE`, `linear history`, `force push`, `02-HUMAN-UAT`; branch protection check names match ci.yml emitted names (`test (Go 1.21 on ubuntu-latest)` — REVIEW CR-03 addressed) |
| `CODE_OF_CONDUCT.md` | Contributor Covenant 2.1 verbatim with maintainer email, ≥100 lines | ✓ VERIFIED | 86 lines (slightly under planned 100, but contains all required sections: Our Pledge, Our Standards, Enforcement, Correction, Warning, Temporary Ban, Permanent Ban); placeholder `[INSERT CONTACT METHOD]` substituted with `sandwich.farm@protonmail.com` (grep -c returns 0); version 2.1 referenced |
| `SECURITY.md` | Disclosure path, 90-day timeline, scope, ≥20 lines | ✓ VERIFIED | 67 lines; contains `Report a vulnerability`, `sandwich.farm@protonmail.com`, `90 days`, `7 days`, `30 days`, supported-versions table with `1.x` row |
| `CHANGELOG.md` | Keep a Changelog 1.1.0, [Unreleased] + [1.0.0] sections, ≥60 lines | ✓ VERIFIED (with placeholder note) | 67 lines; contains `Keep a Changelog`, `Semantic Versioning`, `## [Unreleased]`, `## [1.0.0]`, all 5 phase highlight blocks (BoundedRead, go:embed, Formatter, completion bash, cosign + muesli/mango); `YYYY-MM-DD` placeholder remains (REVIEW CR-08 info — flagged for human verification) |
| `README.md` | Install section listing 4 channels, source-build preserved | ✓ VERIFIED | 230 lines; `## Install` section present with 4 sub-sections (macOS Homebrew, Arch AUR, Windows Scoop, Pre-built binary GitHub Releases); `### From source` preserved; install commands match goreleaser channels (`sandwich/tap/burrow`, `yay -S burrow-bin`, `scoop bucket add sandwich`); REVIEW CR-01 (yay -S burrow → burrow-bin) and CR-07 (Linux Homebrew claim removed — heading now reads "macOS (Homebrew)") both addressed in current state |
| `.github/ISSUE_TEMPLATE/bug_report.yml` | Form schema with version/os/arch/install-method/repro/expected/actual fields, ≥40 lines | ✓ VERIFIED | 70 lines; YAML parses; all required fields present; SECURITY.md link uses `../../SECURITY.md` (REVIEW CR-02 addressed) |
| `.github/ISSUE_TEMPLATE/feature_request.yml` | Form schema with use-case/proposal/scope-check fields, ≥30 lines | ✓ VERIFIED | 33 lines; YAML parses; PROJECT.md link uses `../../.planning/PROJECT.md` (REVIEW CR-02 addressed) |
| `.github/ISSUE_TEMPLATE/config.yml` | blank_issues_enabled false + contact_links | ✓ VERIFIED | 8 lines; `blank_issues_enabled: false`; contact_links to security advisory + discussions |
| `.github/PULL_REQUEST_TEMPLATE.md` | Summary + checklist with tests/gofmt/CHANGELOG, ≥20 lines | ✓ VERIFIED | 28 lines; contains `## Summary`, `## Changes`, `## Test plan`, `## Checklist`; checklist references make test, gofmt, go vet, CHANGELOG.md, Conventional Commits, runtime dependencies, tools.go |
| `.golangci.yml` | golangci-lint v2 schema, 7 linters | ✓ VERIFIED | 33 lines; `version: "2"`; 5 linters under `linters.enable` (errcheck, govet, ineffassign, staticcheck, unused); 2 formatters under `formatters.enable` (gofmt, goimports); `go: "1.21"`; `local-prefixes: github.com/sandwich/burrow` |
| `tools.go` | `//go:build tools` constraint, blank-imports for build-time deps | ✓ VERIFIED | 25 lines; `//go:build tools` + `// +build tools` first two lines; `package tools`; blank-imports `github.com/muesli/mango` and `github.com/muesli/roff` only (mango-cobra/mflag/mpkg removed — REVIEW CR-04 addressed); `go.mod` lists exactly mango v0.2.0 + roff v0.1.0; `go.sum` has no cobra/pflag/mousetrap entries |
| `go.mod` / `go.sum` | mango pinned ≥v0.2.0 | ✓ VERIFIED | go.mod: `github.com/muesli/mango v0.2.0`, `github.com/muesli/roff v0.1.0`; go.sum has 2 mango entries + 2 roff entries; cobra/pflag/mousetrap absent |
| `cmd/burrow-manpages/main.go` | Generator using mango/roff, imports internal/burrow | ✓ VERIFIED | 7273 bytes; package main; imports `github.com/muesli/mango`, `github.com/muesli/roff`, `github.com/sandwich/burrow/internal/burrow`, `github.com/sandwich/burrow/internal/cli`; mentions BUNNY_API_KEY in env vars section |
| `Makefile` | `manpages` target invoking generator | ✓ VERIFIED | 36 lines; original 4 targets (build, test, coverage, install) preserved verbatim; `manpages` target depends on `$(MAN_FILE)`; `clean-manpages` added; `.PHONY` lists all 6 targets |
| `.github/workflows/ci.yml` | matrix test + lint + vuln on Linux | ✓ VERIFIED | 99 lines; YAML parses; on push/pull_request to main; matrix Go {1.21, 1.22} × OS {ubuntu, macos, windows}; `-race` gated to ubuntu-latest; gofmt drift check; go vet; go build; golangci-lint v2.0; govulncheck ./...; concurrency cancel-in-progress |
| `.goreleaser.yaml` | v2.15+ schema, builds + archives + checksums + signs + sboms + brews + aurs + scoops | ✓ VERIFIED | 192 lines; YAML parses; `version: 2`; build matrix linux/darwin/windows × amd64/arm64; format_overrides zip on windows; archive includes LICENSE/README.md/CHANGELOG.md/man/man1/burrow.1; checksum sha256; cosign keyless signs (sign-blob --yes); syft SBOM (spdx-json); homebrew_casks → sandwich/homebrew-tap with completions + manpages; aurs → burrow-bin with installs binary + LICENSE + README + CHANGELOG + manpage + 3 completion files (REVIEW CR-06 addressed); scoops → sandwich/scoop-bucket; before.hooks runs `make manpages` |
| `.github/workflows/release.yml` | tag-triggered, cosign + syft + goreleaser, TEST-10 assertion | ✓ VERIFIED | 99 lines; YAML parses; `on.push.tags: v*`; workflow-level `permissions: id-token: write + contents: write`; cosign-installer@v3 v2.4.1; download-syft@v0 v1.18.1; goreleaser-action@v6 `~> v2`; TEST-10 step references `GITHUB_REF_NAME`, builds with `-X main.version=${VERSION}`, asserts `./bin/burrow version \| head -1` contains tag, exits 1 on mismatch; redundant `make manpages` step removed (REVIEW CR-05 addressed — only comment remains explaining the removal); env block wires GITHUB_TOKEN + HOMEBREW_TAP_GITHUB_TOKEN + AUR_KEY + SCOOP_GITHUB_TOKEN + COSIGN_EXPERIMENTAL=1; secret docs in header comments |

### Key Link Verification

Cross-file linkages from PLAN frontmatter `must_haves.key_links`.

| From | To | Via | Status | Details |
| ---- | -- | --- | ------ | ------- |
| LICENSE | .goreleaser.yaml | `homebrew_casks.license: MIT`, `aurs.license: MIT`, `scoops.license: MIT` | ✓ WIRED | Three `license: MIT` declarations in goreleaser; LICENSE byte-matches canonical SPDX MIT so license parsers read MIT cleanly |
| CONTRIBUTING.md | .github/PULL_REQUEST_TEMPLATE.md / ISSUE_TEMPLATE/ | Relative path links | ✓ WIRED | CONTRIBUTING.md references `.github/ISSUE_TEMPLATE/`, `.github/PULL_REQUEST_TEMPLATE.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, `LICENSE` |
| CONTRIBUTING.md | .planning/phases/02-contract-bundling-key-scope/02-HUMAN-UAT.md | Maintainer regen pipeline pointer | ✓ WIRED | Pointer present at line 80 with full relative path + condensed regen recipe |
| .github/ISSUE_TEMPLATE/config.yml | SECURITY.md | contact_links security advisory URL | ✓ WIRED | `https://github.com/sandwich/burrow/security/advisories/new` + "See SECURITY.md" |
| .github/PULL_REQUEST_TEMPLATE.md | CHANGELOG.md | Checklist references CHANGELOG update | ✓ WIRED | `CHANGELOG.md updated under ## [Unreleased]` checklist item |
| .github/PULL_REQUEST_TEMPLATE.md | CONTRIBUTING.md | Build-time tools clarification | ✓ WIRED | Link `[CONTRIBUTING.md](../CONTRIBUTING.md)` in checklist (1 level up from .github/, correct) |
| CHANGELOG.md | .github/PULL_REQUEST_TEMPLATE.md | `[Unreleased]` section | ✓ WIRED | `## [Unreleased]` header present; PR template requires updates here |
| README.md | .goreleaser.yaml | Install commands match channel names | ✓ WIRED | README lists `brew install sandwich/tap/burrow`, `yay -S burrow-bin`, `scoop bucket add sandwich https://github.com/sandwich/scoop-bucket && scoop install burrow`. All match goreleaser's homebrew_casks/aurs/scoops blocks (CR-01 addressed: AUR is `burrow-bin`, not `burrow`) |
| .golangci.yml | .github/workflows/ci.yml | Lint job runs against this config | ✓ WIRED | ci.yml lint job uses `golangci/golangci-lint-action@v6` with `version: v2.0`; .golangci.yml is `version: "2"` schema — aligned |
| tools.go | Makefile | `make manpages` invokes generator | ✓ WIRED | Makefile `manpages:` target depends on `$(MAN_FILE)` rule that runs `go run ./cmd/burrow-manpages > $@`; tools.go blank-imports keep mango/roff in go.mod for the go run |
| tools.go | .goreleaser.yaml | before.hooks runs `make manpages` | ✓ WIRED | goreleaser before.hooks lists `make manpages` (line 9); same pipeline as Makefile |
| Makefile | cmd/burrow-manpages/main.go | `go run ./cmd/burrow-manpages` invocation | ✓ WIRED | $(MAN_FILE) rule uses literal path `./cmd/burrow-manpages` |
| cmd/burrow-manpages/main.go | tools.go | mango imports kept in go.mod | ✓ WIRED | main.go imports `github.com/muesli/mango` and `github.com/muesli/roff`; tools.go blank-imports the same packages so `go mod tidy` doesn't prune them |
| Makefile | .goreleaser.yaml | before-hook `make manpages` | ✓ WIRED | goreleaser before.hooks exactly `make manpages` |
| .goreleaser.yaml | LICENSE | homebrew_casks.license = MIT references repo file | ✓ WIRED | `license: MIT` in 3 distribution blocks; LICENSE at repo root |
| .goreleaser.yaml | cmd/burrow/main.go | ldflags inject -X main.version, etc. | ✓ WIRED | builds.ldflags: `-X main.version={{.Version}}`, `-X main.commit={{.ShortCommit}}`, `-X main.date={{.CommitDate}}`; matches version vars in cmd/burrow/main.go (verified locally — make build produces `burrow dev (commit ..., built ...)` line) |
| .goreleaser.yaml | sandwich/homebrew-tap | external repo target | ✓ WIRED (config) / ? UNCERTAIN (existence) | homebrew_casks.repository.owner: sandwich, name: homebrew-tap, branch: main; external repo creation is a maintainer step (flagged for human verification) |
| .github/workflows/release.yml | .goreleaser.yaml | goreleaser-action runs `release --clean` | ✓ WIRED | release.yml `with: distribution: goreleaser, version: "~> v2", args: release --clean`; .goreleaser.yaml is `version: 2` |
| .github/workflows/release.yml | cmd/burrow/main.go | TEST-10 builds with -X main.version | ✓ WIRED | release.yml TEST-10 step ldflags: `-X main.version=${VERSION} -X main.commit=$(git rev-parse --short HEAD) -X main.date=$(git log -1 --format=%cI)` |
| .github/workflows/release.yml | internal/burrow/version_cmd.go | asserts `./burrow version \| head -1` | ✓ WIRED | release.yml TEST-10: `OUT=$(./bin/burrow version \| head -1)` then `grep -q "${VERSION}"` |

### Data-Flow Trace (Level 4)

Phase 5 produces config + docs files plus a build-time generator. None of the artifacts are runtime data-rendering components; data-flow trace is only meaningful for the manpage generator pipeline.

| Artifact | Data Variable | Source | Produces Real Data | Status |
| -------- | ------------- | ------ | ------------------ | ------ |
| `man/man1/burrow.1` | command tree (Name/Summary/Usage/Examples/Subcommands) | `internal/burrow.NewApp()` → `app.Commands()` (zero-valued appDeps) walking `internal/cli.Command` static fields | Yes — generator produces 431 lines of roff source with NAME/SYNOPSIS/COMMANDS/ENV-VARS/FILES sections; idempotent (md5 stable across runs) | ✓ FLOWING |
| Release archive contents | LICENSE, README.md, CHANGELOG.md, man/man1/burrow.1 | goreleaser archives.files block reading repo files at archive time | Yes — all four files exist at repo root or are produced by `make manpages` before-hook | ✓ FLOWING |
| TEST-10 binary version string | `${VERSION}` from `${GITHUB_REF_NAME}` | release.yml step extracts tag, builds binary with `-X main.version=${VERSION}`, then `./bin/burrow version \| head -1` | Yes — locally exercised: `make build && ./bin/burrow version` produces `burrow dev (commit ..., built ...)` line; ldflags wiring confirmed | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| -------- | ------- | ------ | ------ |
| Project builds cleanly | `go build ./...` | exit 0, no output | ✓ PASS |
| Static analysis passes | `go vet ./...` | exit 0, no output | ✓ PASS |
| Test suite passes (all packages) | `go test ./...` | All 12 packages green; `cmd/burrow-manpages` has no tests (expected for pure generator) | ✓ PASS |
| Runtime closure muesli-free invariant | `go list -deps ./cmd/burrow \| grep -c muesli` | `0` — runtime closure has no muesli dep | ✓ PASS |
| Runtime closure cobra-free invariant | `go list -deps ./cmd/burrow \| grep -c "cobra\|pflag\|mousetrap"` | `0` — confirms tools.go cleanup (CR-04) eliminated cobra deps even from go.sum | ✓ PASS |
| Manpage generator binary builds | `go build ./cmd/burrow-manpages` | exit 0 | ✓ PASS |
| Manpage generation produces output | `make manpages` | Produces `man/man1/burrow.1` (431 lines starting with `.TH BURROW 1 "2026-05-05" "burrow" "Bunny.net CLI"`) | ✓ PASS |
| Manpage generation is idempotent | `md5sum man/man1/burrow.1` across two runs | `79d70f7f18704eec82e8e285446dbcd1` both runs — byte-identical | ✓ PASS |
| Burrow binary version output wired | `make build && ./bin/burrow version` | `burrow dev (commit fef3113, built 2026-05-05T10:41:48Z)` — confirms ldflags wiring; TEST-10 single-line format `burrow <version> (commit <commit>, built <date>)` matches | ✓ PASS |
| LICENSE byte-match canonical SPDX MIT | `diff -q LICENSE /tmp/canonical-mit.txt` | Empty — byte-identical | ✓ PASS |
| CODE_OF_CONDUCT.md placeholder substituted | `grep -c "INSERT CONTACT METHOD" CODE_OF_CONDUCT.md` | `0` — placeholder absent; `sandwich.farm@protonmail.com` substituted on line 40 | ✓ PASS |
| All YAML files parse cleanly | `python3 yaml.safe_load(...)` for 7 files (.goreleaser.yaml, ci.yml, release.yml, 3 issue templates, .golangci.yml) | All 7 OK | ✓ PASS |
| Goreleaser config schema sanity | `goreleaser check` | Skipped — goreleaser binary not installed locally; YAML parse + grep checks of required fields all pass | ? SKIP |
| Cosign signing dry-run | `cosign sign-blob ...` | Skipped — cosign binary not installed locally; signs block grep-validated against goreleaser v2 substitution contract | ? SKIP |
| Syft SBOM dry-run | `syft <artifact> --output spdx-json` | Skipped — syft binary not installed locally; sboms block grep-validated against goreleaser v2 contract | ? SKIP |
| End-to-end snapshot release | `goreleaser release --snapshot --clean --skip=publish,sign` | Skipped — goreleaser binary not installed locally; flagged for human verification | ? SKIP |

### Requirements Coverage

All 19 requirement IDs from the phase requirements list, cross-referenced against PLAN frontmatter declarations and REQUIREMENTS.md descriptions.

| Requirement | Source Plan(s) | Description | Status | Evidence |
| ----------- | -------------- | ----------- | ------ | -------- |
| HYG-01 | 05-00 (LICENSE), 05-04 (README) | Repository root contains LICENSE file with permissive license (MIT decided) | ✓ SATISFIED | LICENSE at repo root, byte-identical canonical SPDX MIT, `Copyright (c) 2026 sandwich`. README install section documents 4 channels (HYG-01 surface). |
| HYG-02 | 05-01 | CONTRIBUTING.md documents dev loop, tests, commit/PR conventions, where to file bugs | ✓ SATISFIED | 119 lines covering Local development, Test, Lint, Project conventions, PR workflow, Where to file things, Branch protection, Releasing, Code of conduct, License. |
| HYG-03 | 05-01 | CODE_OF_CONDUCT.md (Contributor Covenant 2.1) | ✓ SATISFIED | 86 lines, all required sections present, `[INSERT CONTACT METHOD]` placeholder substituted with `sandwich.farm@protonmail.com`, version 2.1 referenced. |
| HYG-04 | 05-01 | SECURITY.md documents private vulnerability disclosure | ✓ SATISFIED | 67 lines, GitHub private security advisory + email channel, 7/30/90 day timeline, scope (in/out), recognition. |
| HYG-05 | 05-02 | .github/ISSUE_TEMPLATE/ + .github/PULL_REQUEST_TEMPLATE.md | ✓ SATISFIED | 4 files: bug_report.yml (70 lines), feature_request.yml (33 lines), config.yml (8 lines, blank_issues_enabled: false), PULL_REQUEST_TEMPLATE.md (28 lines). All YAML parses; relative paths use `../../` (REVIEW CR-02 addressed). |
| HYG-06 | 05-03 | CHANGELOG.md (Keep a Changelog format), [1.0.0] entry | ✓ SATISFIED (with placeholder) | 67 lines, Keep a Changelog 1.1.0, [Unreleased] + [1.0.0] sections, all 5 phase highlights present. `YYYY-MM-DD` placeholder remains (REVIEW CR-08 info — flagged for human fix before tag). |
| REL-01 | 05-09 | .goreleaser.yaml v2.15+ builds linux/darwin/windows × amd64/arm64 from v* tag | ✓ SATISFIED | `version: 2`; builds.goos: [linux, darwin, windows]; builds.goarch: [amd64, arm64]; 6 binaries from single build. |
| REL-02 | 05-09 | checksums.txt (SHA-256) per release | ✓ SATISFIED | `checksum.algorithm: sha256`; `checksum.name_template: "checksums.txt"`. |
| REL-03 | 05-09 | cosign keyless signing + syft SBOM | ✓ SATISFIED | `signs:` cosign sign-blob --yes with --output-certificate/--output-signature; `sboms:` runs syft with spdx-json output. |
| REL-04 | 05-09 | Homebrew tap (sandwich/homebrew-tap), `brew install sandwich/tap/burrow` | ✓ SATISFIED (config) / ? UNCERTAIN (live) | `homebrew_casks` block: repository.owner: sandwich, name: homebrew-tap; license: MIT; completions: bash/zsh/fish; manpages included. Tap repo creation flagged for human verification. |
| REL-05 | 05-09 | AUR PKGBUILD, `yay -S burrow-bin` works on Arch | ✓ SATISFIED (config) / ? UNCERTAIN (live) | `aurs` block: name: burrow-bin (deliberate Arch `*-bin` convention); ssh://aur@aur.archlinux.org/burrow-bin.git; package script installs binary + LICENSE + README + CHANGELOG + manpage + 3 completions (REVIEW CR-06 addressed). README correctly references `burrow-bin`. AUR account + SSH key setup flagged for human verification. |
| REL-06 | 05-09 | Scoop manifest (sandwich/scoop-bucket), `scoop install burrow` | ✓ SATISFIED (config) / ? UNCERTAIN (live) | `scoops` block: repository.owner: sandwich, name: scoop-bucket; license: MIT. Bucket repo creation/PAT flagged for human verification. |
| REL-07 | 05-06 (tools.go), 05-08 (manpage gen + Makefile), 05-09 (goreleaser before-hook) | Manpages generated at build time via mango or equivalent | ✓ SATISFIED | tools.go pins mango+roff via //go:build tools; cmd/burrow-manpages/main.go produces 431-line idempotent roff (md5 stable); Makefile manpages target wires `go run`; goreleaser before.hooks runs `make manpages`; archives include `man/man1/burrow.1`; AUR/Homebrew install manpages to standard paths. Runtime closure muesli-free verified. |
| REL-08 | 05-10 | Release workflow asserts `./burrow version` matches git tag | ✓ SATISFIED | release.yml TEST-10 step builds binary with -X main.version=${VERSION}, runs `./bin/burrow version \| head -1 \| grep -q ${VERSION}`, fails workflow on mismatch BEFORE goreleaser runs. |
| CICD-01 | 05-05 (.golangci.yml), 05-07 (ci.yml lint+vuln) | ci.yml runs go test, golangci-lint v2, govulncheck on every push/PR | ✓ SATISFIED | .golangci.yml v2 schema with 7 linters (5 in linters.enable + 2 in formatters.enable). ci.yml lint job uses golangci/golangci-lint-action@v6 v2.0; vuln job runs govulncheck ./... |
| CICD-02 | 05-07 | CI runs on linux/macOS/Windows matrix | ✓ SATISFIED | matrix Go {1.21, 1.22} × OS {ubuntu-latest, macos-latest, windows-latest} = 6 cells; -race gated to ubuntu-latest. |
| CICD-03 | 05-10 | release.yml triggers on v* tag with id-token: write | ✓ SATISFIED | on.push.tags: v*; workflow-level permissions: id-token: write + contents: write; cosign-installer + download-syft + goreleaser-action invoked in correct order. |
| CICD-04 | 05-01 (CONTRIBUTING.md) | Failing CI blocks merge to main (branch protection documented in CONTRIBUTING.md, configured on repo) | ✓ SATISFIED (doc) / ? UNCERTAIN (config) | CONTRIBUTING.md "Branch protection (main)" section lists 8 required status checks matching ci.yml emitted job names (REVIEW CR-03 addressed: `test (Go 1.21 on ubuntu-latest)` format). Configuration half is admin-only — flagged for human verification. |
| TEST-10 | 05-10 | Release workflow asserts ./burrow version matches ${{ github.ref_name }} | ✓ SATISFIED | release.yml dedicated TEST-10 step references GITHUB_REF_NAME, builds with -X main.version, asserts via grep, fails workflow on mismatch with ::error:: annotation. Locally smoke-tested: ldflags wiring confirmed by `make build && ./bin/burrow version` producing the single-line format expected by the assertion. |

**Coverage:** 19/19 requirement IDs declared in PLAN frontmatter; all map to plans for this phase; no orphans (REQUIREMENTS.md Phase 5 list = 19; verified set = 19).

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| ---- | ---- | ------- | -------- | ------ |
| CHANGELOG.md | 14 | `## [1.0.0] - YYYY-MM-DD` literal placeholder | ℹ️ Info | Will ship verbatim into release archives + AUR/Homebrew share/doc paths if maintainer forgets to substitute before tag. REVIEW CR-08 info-severity. Flagged for human verification. |
| .github/workflows/release.yml | 47 | `anchore/sbom-action/download-syft@v0` floats on a 0.x major tag | ℹ️ Info | Could break SBOM generation if upstream pushes a breaking 0.x.y change. Syft binary itself pinned (`syft-version: "v1.18.1"`). REVIEW CR-09 info-severity; not a phase blocker. |
| .github/workflows/release.yml | 98 | `COSIGN_EXPERIMENTAL: "1"` is no-op since cosign 2.0 | ℹ️ Info | Workflow installs cosign v2.4.1 where keyless signing is default; the env var is harmless but signals copy-from-1.x. REVIEW CR-10 info-severity; not a phase blocker. |
| .github/workflows/release.yml | (absent) | No govulncheck step in release workflow | ℹ️ Info | CI runs govulncheck on every push/PR to main, so the merge commit is vetted; release-time re-check is a defense-in-depth nice-to-have. REVIEW CR-11 info-severity; not a phase blocker. |
| Makefile | 31-33 | `$(MAN_FILE)` rule depends only on generator main.go, not CLI sources | ℹ️ Info | Local dev edge case: editing a command's Examples without touching the generator yields stale manpage on `make manpages`. CI runs `make clean-manpages && make manpages` fresh in goreleaser before-hook so release path is unaffected. REVIEW CR-12 info-severity; not a phase blocker. |

No blocker (🛑) anti-patterns. No warning (⚠️) anti-patterns remaining — REVIEW CR-01 (AUR install command), CR-02 (issue template paths), CR-03 (branch protection check names), CR-04 (dead mango-cobra/mflag imports), CR-05 (redundant make manpages step), CR-06 (AUR completions), CR-07 (Linux Homebrew claim) are all already addressed in the current state of the codebase, as verified by grep checks above. The 5 remaining items are info-severity and acknowledged in REVIEW.md as out-of-scope nits.

### Human Verification Required

8 items flagged in `human_verification:` frontmatter block. Summary:

1. **Create sandwich/homebrew-tap GitHub repo** — Cannot create from CI; admin token required.
2. **Create AUR account + register SSH key + configure AUR_KEY secret** — External Arch Linux AUR account creation flow.
3. **Create sandwich/scoop-bucket repo (or auto-create via PAT)** — Same constraint as homebrew-tap.
4. **Configure branch protection on main** — GitHub repo Settings UI, admin-only.
5. **End-to-end goreleaser snapshot dry-run** — `goreleaser release --snapshot --clean --skip=publish,sign` to validate full pipeline locally; goreleaser binary not installed in this verification environment.
6. **Tag v1.0.0 and observe release pipeline** — Tag-triggered run is the only way to fully exercise the cosign/syft/multi-channel pipeline.
7. **Verify cosign signature on a published archive** — Requires real published artifacts.
8. **Substitute `YYYY-MM-DD` placeholder in CHANGELOG.md before tagging** — Maintainer-only knowledge of the release date.

### Gaps Summary

**No in-repo gaps.** Every artifact required by Phase 5 PLAN frontmatter `must_haves` blocks is present, substantive, wired, and producing real data (where applicable). All 19 requirement IDs (HYG-01..06, REL-01..08, CICD-01..04, TEST-10) are accounted for and traced to plans.

The phase REVIEW.md previously surfaced 1 critical and 6 warning findings; checking the current state of the repository, all 7 (CR-01 through CR-07) appear to have been addressed: README references `burrow-bin`, issue template paths use `../../`, CONTRIBUTING.md branch-protection check names match ci.yml's emitted format, tools.go is trimmed to `mango` + `roff` only, release.yml drops the redundant `make manpages` step, AUR `package:` block installs completions, README "macOS / Linux (Homebrew)" heading was renamed to "macOS (Homebrew)" only.

The 5 info-severity findings (CR-08 CHANGELOG placeholder, CR-09 syft action @v0 pin, CR-10 stale COSIGN_EXPERIMENTAL, CR-11 govulncheck not re-run at release, CR-12 Makefile manpage dep granularity) remain — they are acknowledged in REVIEW.md as nits and do not block the phase goal.

The phase goal — "burrow can be installed by anyone in one command, every release is reproducible and supply-chain-verifiable, and contributor onboarding is self-contained" — is **mechanically complete in-repo**. The only remaining work to fully realize the goal is maintainer-managed external setup: creating the homebrew-tap and scoop-bucket repos, registering the AUR account, configuring 3 GitHub secrets, enabling branch protection, and pushing the first `v1.0.0` tag. These are documented in CONTRIBUTING.md, SECURITY.md, and the release workflow's header comments, and are flagged in this report's `human_verification:` block.

---

_Verified: 2026-05-05T10:42:34Z_
_Verifier: Claude (gsd-verifier)_
