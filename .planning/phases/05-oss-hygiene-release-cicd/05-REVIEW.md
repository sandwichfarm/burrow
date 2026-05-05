---
status: findings
phase: 05-oss-hygiene-release-cicd
files_reviewed: 21
depth: standard
generated: 2026-05-05T10:33:34Z
findings:
  critical: 1
  warning: 6
  info: 5
  total: 12
---

# Phase 05 Code Review

**Reviewed:** 21 files at standard depth.

## Summary

Phase 5 ships a coherent release + OSS hygiene story: LICENSE/CoC/SECURITY/CONTRIBUTING are correctly populated, the `tools.go` build-tag pattern keeps `cmd/burrow` muesli-free (verified: `go list -deps ./cmd/burrow | grep -c muesli` returns 0), the manpage generator produces byte-identical output across runs, and the CI / release workflows wire cosign keyless OIDC, syft SBOMs, sha256 checksums, and a TEST-10 version-drift assertion in the right order. `go build`, `go vet`, and the full `go test ./...` suite pass; the `Commands()`/`buildCommands(deps)` refactor in `internal/burrow/app.go` preserves runtime behavior. The standout problem is **CR-01**: `README.md` instructs Arch users to `yay -S burrow`, but goreleaser publishes the AUR package as `burrow-bin` (per Arch binary-package convention) — first-time Arch installs will fail with "package not found" until the README is corrected. Several smaller documentation drifts (issue-template relative paths, branch-protection check-name format, redundant `make manpages` invocation, dead `mango-cobra`/`mflag` tool imports, AUR script missing completions) are noted as warnings/info.

## Findings

### CR-01 | critical | README.md:16 | AUR install command points at non-existent package `burrow`

**Category:** docs
**Severity:** critical

**Description:**
README's Arch Linux install instructions say `yay -S burrow` (and `paru -S burrow`), but `.goreleaser.yaml` publishes the AUR package under the name `burrow-bin` (line 160: `aurs[0].name: burrow-bin`, line 167: `git_url: ssh://aur@aur.archlinux.org/burrow-bin.git`). This is consistent with the planning record (`05-09-SUMMARY.md` line 102: "AUR package name `burrow-bin` — Standard Arch convention for binary package distribution from Go upstream"). Arch users following the README will hit `error: target not found: burrow`. Because the README is the project's "anyone can install in one command" surface (per CLAUDE.md core value), this breaks first-time install on Arch.

**Evidence:**
- `/home/sandwich/Develop/burrow/README.md:13-19`:
  ```
  ### Arch Linux (AUR)

  ```sh
  yay -S burrow
  # or with paru:
  paru -S burrow
  ```
  ```
- `/home/sandwich/Develop/burrow/.goreleaser.yaml:159-167`:
  ```yaml
  aurs:
    - name: burrow-bin
      ...
      git_url: "ssh://aur@aur.archlinux.org/burrow-bin.git"
  ```
- Planning intent: `/home/sandwich/Develop/burrow/.planning/phases/05-oss-hygiene-release-cicd/05-09-SUMMARY.md:102` confirms `burrow-bin` is the deliberate binary-package name.

**Recommendation:**
Update the AUR section of README.md to reference `burrow-bin`:

```sh
yay -S burrow-bin
# or with paru:
paru -S burrow-bin
```

Optionally add a note: "Package follows the Arch `*-bin` convention for prebuilt Go binaries."

---

### CR-02 | warning | .github/ISSUE_TEMPLATE/bug_report.yml:10, feature_request.yml:9 | Issue-template Markdown links use one-level-too-shallow relative paths

**Category:** docs
**Severity:** warning

**Description:**
The issue templates live at `.github/ISSUE_TEMPLATE/*.yml`. To reach repo-root files from there a relative link must climb two levels (`../../`), not one. The templates use `../SECURITY.md` and `../.planning/PROJECT.md`, which resolve to `.github/SECURITY.md` and `.github/.planning/PROJECT.md` — neither exists. GitHub renders the Markdown blocks inside issue-form bodies and treats those relative URLs as repo-relative when followed; the broken links will 404 for issue filers who try to read SECURITY/PROJECT before submitting.

**Evidence:**
- `/home/sandwich/Develop/burrow/.github/ISSUE_TEMPLATE/bug_report.yml:10`: `[SECURITY.md](../SECURITY.md)` — should be `../../SECURITY.md`.
- `/home/sandwich/Develop/burrow/.github/ISSUE_TEMPLATE/feature_request.yml:9`: `[PROJECT.md Out of Scope](../.planning/PROJECT.md)` — should be `../../.planning/PROJECT.md`.
- For comparison, `/home/sandwich/Develop/burrow/.github/PULL_REQUEST_TEMPLATE.md:24` correctly uses `../CONTRIBUTING.md` (PR template lives one level deep, not two).

**Recommendation:**
Change `../SECURITY.md` → `../../SECURITY.md` in `bug_report.yml` and `../.planning/PROJECT.md` → `../../.planning/PROJECT.md` in `feature_request.yml`. Alternatively, use absolute GitHub URLs (`https://github.com/sandwich/burrow/blob/main/SECURITY.md`) which are unambiguous regardless of where GitHub renders the form.

---

### CR-03 | warning | CONTRIBUTING.md:71-73 | Branch-protection check names don't match what GitHub Actions actually emits

**Category:** docs
**Severity:** warning

**Description:**
`CONTRIBUTING.md` lists the required branch-protection check names as `test (ubuntu-latest, 1.21)`, `test (macos-latest, 1.22)`, etc. (CSV-style with OS first). The CI workflow at `.github/workflows/ci.yml:18` defines the matrix job name as `test (Go ${{ matrix.go }} on ${{ matrix.os }})`, which expands to `test (Go 1.21 on ubuntu-latest)`, `test (Go 1.22 on macos-latest)`, etc. — Go-version first, with the literal word "on". A maintainer copy-pasting from CONTRIBUTING.md into GitHub's branch-protection UI will type strings that never match a status check, leaving the branch effectively unprotected on CI failure.

**Evidence:**
- `/home/sandwich/Develop/burrow/.github/workflows/ci.yml:17-24`:
  ```yaml
  test:
    name: test (Go ${{ matrix.go }} on ${{ matrix.os }})
    ...
        go: ["1.21", "1.22"]
        os: [ubuntu-latest, macos-latest, windows-latest]
  ```
- `/home/sandwich/Develop/burrow/CONTRIBUTING.md:71-73`:
  ```
  - `test (ubuntu-latest, 1.21)`, `test (ubuntu-latest, 1.22)`
  - `test (macos-latest, 1.21)`, `test (macos-latest, 1.22)`
  - `test (windows-latest, 1.21)`, `test (windows-latest, 1.22)`
  ```

**Recommendation:**
Either rewrite CONTRIBUTING.md to match the workflow's emitted names (`test (Go 1.21 on ubuntu-latest)`, …), or change the workflow's `name:` template to `test (${{ matrix.os }}, ${{ matrix.go }})` so the docs match. The doc is the easier change since it's a single section.

---

### CR-04 | warning | tools.go:30-33 | `mango-cobra` and `mango/mflag` imports are dead — comment misrepresents the active call site

**Category:** quality
**Severity:** warning

**Description:**
`tools.go` blank-imports four packages: `mango`, `mango-cobra`, `mango/mflag`, `roff`. The block comment says "burrow uses the stdlib `flag` package (not cobra) so `mflag` is the active call site for `make manpages`", but `cmd/burrow-manpages/main.go` imports neither `mflag` nor `mango-cobra`. The manpage generator manually walks the burrow `cli.Command` tree and emits `mango.Command` instances directly via `mango.NewCommand(...)`. So `mango-cobra` and `mango/mflag` exist only to keep `go mod tidy` from pruning them — they pull in `spf13/cobra`, `spf13/pflag`, `inconshreveable/mousetrap`, and `mango-pflag` (all currently in `go.sum`) for no real reason. The reference to `mflag` as "active" is incorrect documentation; the dead deps inflate the supply-chain surface area for the manpage tool.

**Evidence:**
- `/home/sandwich/Develop/burrow/tools.go:30-33`: imports `mango`, `mango-cobra`, `mango/mflag`, `roff`.
- `/home/sandwich/Develop/burrow/cmd/burrow-manpages/main.go:21-31`: only imports `mango` and `roff` (plus stdlib + internal packages).
- `grep -rn "mango-cobra\|mflag" /home/sandwich/Develop/burrow/ --include='*.go'` shows zero non-tools.go references.
- `go list -deps ./cmd/burrow-manpages | grep -E "muesli|cobra"` returns only `mango` and `roff` — confirming `mango-cobra` and `mflag` are not in the manpage-tool runtime closure either.

**Recommendation:**
Remove the unused blank imports from `tools.go`:
```go
_ "github.com/muesli/mango"
_ "github.com/muesli/roff"
```
…then `go mod tidy` to drop the now-orphaned `mango-cobra`, `mango-pflag`, `mango/mflag`, `cobra`, `pflag`, and `mousetrap` from `go.mod`/`go.sum`. Update the surrounding comment to reflect what the manpage generator actually uses (mango + roff, no cobra adapter, no mflag). If forward-compat for cobra is wanted, document it as a deferred-decision note rather than a live import.

---

### CR-05 | warning | .github/workflows/release.yml:82-83 | Redundant `make manpages` step duplicates `.goreleaser.yaml`'s `before.hooks`

**Category:** tooling
**Severity:** warning

**Description:**
The release workflow runs `make manpages` as a "pre-flight" step (line 83) and then invokes `goreleaser release` at line 86, but `.goreleaser.yaml:5-9` already lists `make manpages` under `before.hooks`. The hook fires every time goreleaser runs, so the workflow ends up generating the manpage twice (once in the workflow, once in the goreleaser pre-build hook). The output is byte-identical (verified by md5 hash on two consecutive `make manpages` runs), so it's not a correctness issue — but it's wasted CI minutes and slightly muddies the contract about which actor owns manpage generation. The redundancy may also have been added defensively in case `before.hooks` failed; if so, that defense isn't documented.

**Evidence:**
- `/home/sandwich/Develop/burrow/.goreleaser.yaml:5-9`:
  ```yaml
  before:
    hooks:
      - go mod tidy
      - go mod download
      - make manpages
  ```
- `/home/sandwich/Develop/burrow/.github/workflows/release.yml:82-83`:
  ```yaml
  - name: Generate manpages (pre-flight)
    run: make manpages
  ```
- Local test: `md5sum man/man1/burrow.1` is identical across two `make clean-manpages && make manpages` cycles.

**Recommendation:**
Drop the workflow step and let `before.hooks` handle it (this is the goreleaser-native path). If the duplication is intentional (e.g., to fail fast before goreleaser sets up its release temp dirs), add a comment in the workflow explaining the redundancy and consider removing it from `before.hooks` instead so there's exactly one source of truth.

---

### CR-06 | warning | .goreleaser.yaml:159-174 | AUR `package:` script doesn't install shell completions, while Homebrew cask does

**Category:** quality
**Severity:** warning

**Description:**
The `homebrew_casks.completions:` block (line 148-151) installs `bash`, `zsh`, and `fish` completion scripts on macOS. The `aurs[0].package:` script (lines 169-174) only installs the binary, LICENSE, README, CHANGELOG, and manpage — no `install -Dm644 completions/burrow.bash …` etc. Arch users will not get shell completions out of the box, while macOS Homebrew users will. This violates the symmetry implied by Phase 4's "shell completions for bash/zsh/fish/PowerShell" feature claim. Burrow does have a working `burrow completion bash|zsh|fish` command, so users can opt in manually, but the package distribution channels diverge silently.

**Evidence:**
- `/home/sandwich/Develop/burrow/.goreleaser.yaml:148-151` (cask):
  ```yaml
  completions:
    bash: completions/burrow.bash
    zsh: completions/_burrow
    fish: completions/burrow.fish
  ```
- `/home/sandwich/Develop/burrow/.goreleaser.yaml:169-174` (AUR — no completions installed).

**Recommendation:**
Extend the AUR `package:` block to install completions to the standard Arch paths:
```yaml
package: |-
  install -Dm755 burrow "${pkgdir}/usr/bin/burrow"
  install -Dm644 LICENSE "${pkgdir}/usr/share/licenses/burrow/LICENSE"
  install -Dm644 README.md "${pkgdir}/usr/share/doc/burrow/README.md"
  install -Dm644 CHANGELOG.md "${pkgdir}/usr/share/doc/burrow/CHANGELOG.md"
  install -Dm644 man/man1/burrow.1 "${pkgdir}/usr/share/man/man1/burrow.1"
  install -Dm644 completions/burrow.bash "${pkgdir}/usr/share/bash-completion/completions/burrow"
  install -Dm644 completions/_burrow "${pkgdir}/usr/share/zsh/site-functions/_burrow"
  install -Dm644 completions/burrow.fish "${pkgdir}/usr/share/fish/vendor_completions.d/burrow.fish"
```
This requires the completion scripts to be present at archive-build time. If goreleaser already populates `completions/` as part of the cask flow, they'll be available; if not, mirror Plan 10's pre-snapshot completion-generation step here.

---

### CR-07 | warning | README.md:7 | "macOS / Linux (Homebrew)" overstates Linux support — `homebrew_casks` is macOS-first

**Category:** docs
**Severity:** warning

**Description:**
The README groups Homebrew under a single "macOS / Linux" heading, implying Linux Homebrew (Linuxbrew) users can install via the same command. The goreleaser config uses `homebrew_casks` (not `brews`/`homebrew_formulas`); Homebrew Casks are officially macOS-only, and Linuxbrew explicitly does not support casks. A Linux user running `brew install sandwich/tap/burrow` after `brew tap sandwich/homebrew-tap` will get an error from Linuxbrew about casks being unsupported. Phase planning acknowledges this choice (`05-09-SUMMARY.md:99`: "homebrew_casks over homebrew_formulas — CONTEXT.md selected Casks") but the README hasn't been updated to reflect that Linux Homebrew is not actually a supported install path.

**Evidence:**
- `/home/sandwich/Develop/burrow/README.md:7-11`:
  ```
  ### macOS / Linux (Homebrew)

  ```sh
  brew install sandwich/tap/burrow
  ```
  ```
- `/home/sandwich/Develop/burrow/.goreleaser.yaml:138`: only `homebrew_casks:` is declared (no `brews:`).

**Recommendation:**
Pick one of:
1. Rename the heading to **"macOS (Homebrew)"** to match reality, and add a separate "Linux (binary download)" pointer for non-Arch Linux users.
2. Add a `brews:` (homebrew_formulas) block to `.goreleaser.yaml` alongside the cask so Linuxbrew users actually get a working formula. This requires the same `sandwich/homebrew-tap` repo to host both formula + cask, which Homebrew does support.

Option 1 is the safer near-term fix; option 2 closes the platform-coverage gap.

---

### CR-08 | info | CHANGELOG.md:14 | `## [1.0.0] - YYYY-MM-DD` placeholder will ship verbatim if maintainer forgets

**Category:** docs
**Severity:** info

**Description:**
`CHANGELOG.md` contains a literal `YYYY-MM-DD` placeholder for the v1.0.0 release date. There's no automation that substitutes the actual release date, so unless the maintainer remembers to edit this line before tagging `v1.0.0`, the changelog (which is bundled into release archives via `archives.files` and into the AUR/Homebrew `share/doc` paths) will ship with `YYYY-MM-DD` as the user-visible "release date". The release workflow's TEST-10 only checks the binary's `--version`, not the changelog content.

**Evidence:**
- `/home/sandwich/Develop/burrow/CHANGELOG.md:14`: `## [1.0.0] - YYYY-MM-DD`.

**Recommendation:**
Add a release-time check to `.github/workflows/release.yml` that fails if the tagged version still has a `YYYY-MM-DD` placeholder, e.g.:
```sh
if grep -E "^## \[${VERSION}\] - YYYY-MM-DD" CHANGELOG.md; then
  echo "::error::CHANGELOG.md still has YYYY-MM-DD placeholder for ${VERSION}"
  exit 1
fi
```
…or, more elegantly, use goreleaser's `changelog: use: github` + a release-notes generation step rather than maintaining a hand-edited `## [1.0.0]` section.

---

### CR-09 | info | .github/workflows/release.yml:47 | `anchore/sbom-action/download-syft@v0` floats on a major-zero tag

**Category:** supply-chain
**Severity:** info

**Description:**
The release workflow pins most actions to a stable major version (`actions/checkout@v4`, `actions/setup-go@v5`, `sigstore/cosign-installer@v3`, `goreleaser/goreleaser-action@v6`), but uses `anchore/sbom-action/download-syft@v0` — a 0.x major tag, which under semver allows breaking changes between minors. A future `v0.x` push to `anchore/sbom-action` could change the action's interface and silently break SBOM generation in releases. The actual `syft` binary version is correctly pinned (`syft-version: "v1.18.1"`), so the immediate blast radius is small, but the action wrapper itself is unpinned.

**Evidence:**
- `/home/sandwich/Develop/burrow/.github/workflows/release.yml:47-49`:
  ```yaml
  - name: Install syft
    uses: anchore/sbom-action/download-syft@v0
    with:
      syft-version: "v1.18.1"
  ```

**Recommendation:**
Pin to a specific minor (e.g., `@v0.17` once verified) or a full SHA (`@<commit-sha>`). Full-SHA pinning is the supply-chain best practice for release workflows; major-version tags are acceptable for CI but riskier for release-signing pipelines.

---

### CR-10 | info | .github/workflows/release.yml:99 | `COSIGN_EXPERIMENTAL=1` is no-op since cosign 2.0

**Category:** supply-chain
**Severity:** info

**Description:**
The release workflow sets `COSIGN_EXPERIMENTAL: "1"` (line 99) for keyless signing. This env var was required in cosign 1.x to opt into the keyless flow, but starting with cosign 2.0 (the workflow installs `v2.4.1`), keyless signing is the default and `COSIGN_EXPERIMENTAL` is a deprecated/unused flag. The `--yes` flag on `cosign sign-blob` (in `.goreleaser.yaml:75`) is the modern way to bypass the interactive prompt. Setting `COSIGN_EXPERIMENTAL=1` doesn't break anything but signals "this was copied from a 1.x example".

**Evidence:**
- `/home/sandwich/Develop/burrow/.github/workflows/release.yml:42-44`:
  ```yaml
  - name: Install cosign
    uses: sigstore/cosign-installer@v3
    with:
      cosign-release: "v2.4.1"
  ```
- `/home/sandwich/Develop/burrow/.github/workflows/release.yml:96-98`: comment + `COSIGN_EXPERIMENTAL: "1"`.
- `/home/sandwich/Develop/burrow/.goreleaser.yaml:74-83`: `cosign sign-blob --yes ...` already sets the right flags.

**Recommendation:**
Remove the `COSIGN_EXPERIMENTAL: "1"` line and its preceding comment. Update the inline comment block at lines 8-10 to reflect that keyless is now default; the `id-token: write` permission and the OIDC issuer are the only requirements.

---

### CR-11 | info | .github/workflows/release.yml | Release workflow does not run govulncheck before publishing

**Category:** supply-chain
**Severity:** info

**Description:**
CI (`.github/workflows/ci.yml`) gates merges on `govulncheck ./...` (lines 83-99), so by the time a tag is pushed, the merge commit has been vetted. But CI runs against `main` HEAD, not against the exact tag commit if the tag points at a different SHA, and Go vuln DB updates frequently — a vulnerability disclosed *between* the last CI run and the release tag would ship unflagged. Most release pipelines re-run `govulncheck` (or a stricter security scan) inside the release workflow as a final gate.

**Evidence:**
- `/home/sandwich/Develop/burrow/.github/workflows/release.yml`: no `govulncheck` step.
- `/home/sandwich/Develop/burrow/.github/workflows/ci.yml:83-99`: govulncheck only runs on push/PR to `main`.

**Recommendation:**
Add a `govulncheck` step in `release.yml` after the version-drift assertion and before `goreleaser release` runs. Failing it should abort the release before any artifacts are uploaded or distribution channels are touched (matching the spirit of TEST-10). Example:
```yaml
- name: govulncheck (release gate)
  run: |
    go install golang.org/x/vuln/cmd/govulncheck@latest
    govulncheck ./...
```

---

### CR-12 | info | Makefile:31 | `$(MAN_FILE)` only depends on the manpage generator's `main.go`, not on the burrow CLI sources

**Category:** tooling
**Severity:** info

**Description:**
The Makefile rule `$(MAN_FILE): cmd/burrow-manpages/main.go` regenerates the manpage when the generator's source changes, but the manpage content is derived from the burrow CLI command tree (via `app.Commands()` walking `internal/burrow/*_cmd.go` and reading `cli.Command.{Summary,Usage,Examples}`). If a contributor updates a command's `Examples` or `Summary` in `internal/burrow/api_cmd.go` and runs `make manpages`, Make will report "Nothing to be done" because the dependency graph misses the actual content sources. Local devs may ship a stale manpage. (CI/release is unaffected because `make clean-manpages && make manpages` is run fresh in the goreleaser hook.)

**Evidence:**
- `/home/sandwich/Develop/burrow/Makefile:31-33`:
  ```make
  $(MAN_FILE): cmd/burrow-manpages/main.go
      mkdir -p $(MAN_DIR)
      go run ./cmd/burrow-manpages > $@
  ```

**Recommendation:**
Either:
1. Make `manpages` a `.PHONY` target that always regenerates (it's fast — sub-second `go run`), drop the file-dependency rule.
2. Expand the prereqs to include all `internal/burrow/*.go` and `internal/cli/*.go` files (less ergonomic, more accurate).

Option 1 is the simpler fix and matches what `make clean-manpages && make manpages` already does in CI.

---

## Validation

Commands run from the repo root at `/home/sandwich/Develop/burrow`:

| Command | Result |
|---|---|
| `go build ./...` | PASS (no output) |
| `go vet ./...` | PASS (no output) |
| `go test -count=1 ./...` | PASS (all packages green; `cmd/burrow-manpages` has no tests, expected) |
| `go list -deps ./cmd/burrow \| grep -c muesli` | **0** — runtime closure invariant holds |
| `go list -deps ./cmd/burrow-manpages \| grep -E "muesli\|cobra"` | `mango`, `roff` only — confirms `mango-cobra`/`mflag` are dead in tools.go (CR-04) |
| `head -1 LICENSE` | `MIT License` — canonical SPDX MIT (full byte-diff against canonical text: zero) |
| `grep -c "INSERT CONTACT METHOD" CODE_OF_CONDUCT.md` | **0** — placeholder substituted with `sandwich.farm@protonmail.com` (line 40) |
| `python3 -c "import yaml; yaml.safe_load(...)"` on all YAML files | All parse cleanly: `.goreleaser.yaml`, `.github/workflows/{ci,release}.yml`, `.github/ISSUE_TEMPLATE/{bug_report,feature_request,config}.yml`, `.golangci.yml` |
| `make build` | PASS — produces `bin/burrow`; `./bin/burrow version` prints `burrow dev (commit 44a4ec1, built ...)` confirming ldflags wiring |
| `make clean-manpages && make manpages` | PASS — produces `man/man1/burrow.1` (9521 bytes, 431 lines) |
| Manpage idempotency (two consecutive runs, md5sum) | **Identical** (`79d70f7f18704eec82e8e285446dbcd1` both runs) — REL-07 holds |
| `gofmt -l cmd/burrow-manpages/main.go internal/burrow/app.go tools.go` | PASS (empty) |
| `go mod verify` | `all modules verified` |

**Could not validate locally** (tools not installed):
- `goreleaser check` / `goreleaser release --snapshot --clean --skip=publish,sign` — goreleaser binary not present. Schema validity covered via YAML parse only; full schema-field validation deferred to Plan 10's snapshot smoke test.
- `cosign sign-blob --yes ...` — cosign not installed. Args shape (`--output-certificate=${certificate}`, `--output-signature=${signature}`, `${artifact}`) matches goreleaser's `signs:` substitution contract per planning notes.
- `syft <artifact> --output spdx-json=<doc>` — syft not installed. The `args: ["$artifact", "--output", "spdx-json=$document"]` shape uses the literal `$artifact`/`$document` substitutions documented for goreleaser v2 `sboms.cmd: syft`.
- `golangci-lint run --timeout=5m ./...` — local `golangci-lint` is v1; `.golangci.yml` is v2 schema (`version: "2"`). CI uses v2 (action input `version: v2.0`), so lint will run there.
- `govulncheck ./...` — not installed locally.

## Notes

**Cross-file consistency observations:**

- **Goreleaser schema vs release-action version:** `.goreleaser.yaml:1` declares `version: 2`; `.github/workflows/release.yml:89` sets `version: "~> v2"` on `goreleaser/goreleaser-action@v6`. Compatible.
- **Linter alignment:** CONTRIBUTING.md (line 35), `.golangci.yml` (line 1: `version: "2"`), and `.github/workflows/ci.yml:80` (`version: v2.0`) all agree on golangci-lint v2.
- **License identifier consistency:** `.goreleaser.yaml` `homebrew_casks.license`, `aurs.license`, `scoops.license` all set to `MIT`. Repo `LICENSE` is canonical SPDX MIT. Aligned.
- **Contact-info consistency:** `sandwich.farm@protonmail.com` appears in CoC enforcement contact, SECURITY.md email channel, and `.goreleaser.yaml` AUR maintainer field. Aligned.
- **`tools.go` build-tag invariant:** `//go:build tools` correctly excludes the file from the `cmd/burrow` build. Verified empirically: `go list -deps ./cmd/burrow | grep -c muesli` returns 0.
- **`Commands()`/`buildCommands(deps)` refactor:** The `internal/burrow/app.go:189-191` `Commands()` accessor returns `buildCommands(appDeps{})` — a zero-valued `appDeps`. The doc comment correctly warns that `Run/Flags` closures will panic if invoked on the resulting commands. The manpage generator only reads `Name/Summary/Usage/Examples/Subcommands/Hidden` (cmd/burrow-manpages/main.go:77-122), all of which are static fields not closures. No runtime regression. Test suite passes with the refactor in place.
- **CHANGELOG.md "Unreleased" / "1.0.0" anchoring:** The footer link `[1.0.0]: https://github.com/sandwich/burrow/releases/tag/v1.0.0` will resolve once the tag exists. Pre-tag, the link 404s — acceptable for a pre-release file.
- **`.gitignore` and goreleaser archive expectations:** `/man/` is gitignored (line 10) and `archives.files[].src: man/man1/burrow.1` expects the file at archive-build time. The `before.hooks: make manpages` flow generates it just-in-time. Correct.

**Items that did not rise to a finding:**
- The `homebrew_casks.completions:` map shape (`bash: <path>`) appears valid for goreleaser v2's cask schema based on planning context, though I could not validate against the live schema without `goreleaser check`. Plan 10 will surface any schema mismatch in the first snapshot run.
- `gopkg.in/yaml.v3` is listed as a direct require but only used in tests (`internal/burrow/output_integration_test.go`, `internal/format/yaml_test.go`). It does not enter the runtime closure (`go list -deps ./cmd/burrow | grep yaml` is empty). Acceptable; this is the standard Go modules behavior for test-only direct deps.
