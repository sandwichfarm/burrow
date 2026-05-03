# Stack Research

**Domain:** Public OSS single-binary Go CLI for Bunny.net REST API
**Researched:** 2026-05-03
**Confidence:** MEDIUM-HIGH (build tooling HIGH; Bunny.net rate limits LOW — official docs 404'd during research)

---

## Constraint Reminder

**Runtime stays stdlib-only.** Every item in this file is either:
- A build-time / CI-only tool (installed in CI, not in the Go binary), or
- A fact about Bunny.net's API that informs burrow's HTTP client behavior.

Nothing below should be added to `go.mod` unless explicitly marked "optional runtime dep — justify separately."

---

## 1. Bunny.net API Facts

These inform client implementation, not tooling decisions.

### Authentication

| Header | Value | Scope |
|--------|-------|-------|
| `AccessKey` | account API key | Core API (`api.bunny.net`), Stream API, Shield API |
| `AccessKey` | storage zone password | Edge Storage API (different credential per zone) |

The existing `internal/bunny/client.go` already uses `AccessKey` — this is confirmed correct.
Source: `docs.bunny.net/reference/bunnynet-api-overview` (MEDIUM confidence — verified via search, direct page confirmed header name).

### Base URLs per Service

| Service | Base URL | Notes |
|---------|----------|-------|
| Core Platform API | `https://api.bunny.net` | Pull zones, DNS, billing, statistics |
| Stream / Video API | `https://video.bunnycdn.com` | Video libraries, uploads |
| Edge Storage API | `https://storage.bunnycdn.com` (region-specific) | File upload/download; region prefix varies |
| Shield API | `https://api.bunny.net/shield` | WAF, rate limit rules |
| Edge Scripting API | Covered by Core API | Compute/edge scripts |

The existing `contracts/contract.json` already captures per-endpoint `base_url` — the schema correctly models this multi-URL reality.

### OpenAPI Specs (Official — HIGH confidence)

Bunny.net publishes official OpenAPI specs as of January 2026 (announced in their developer docs revamp).

| Service | Spec URL |
|---------|----------|
| Core Platform API | `https://core-api-public-docs.b-cdn.net/docs/v3/public.json` |
| Stream API | `https://video.bunnycdn.com/openapi/bunnynet-video-api.public.json` |
| Shield API | `https://api.bunny.net/shield/docs/v1/swagger.json` |
| Edge Scripting | `https://core-api-public-docs.b-cdn.net/docs/v3/compute.json` |
| Storage API | `https://docs.bunny.net/api-reference/storage/openapi.json` (relative path — verify) |

Source: `docs.bunny.net/openapi` (MEDIUM confidence — fetched successfully, paths extracted from page content).

**Implication for burrow:** `burrow contracts import-openapi --url <spec-url>` can now ingest the official specs directly. The bundled `contracts/contract.json` should be bootstrapped from these specs rather than scraped HTML. This directly addresses the "brittle HTML scrape" concern from PROJECT.md.

### API Versioning

No versioning path prefix (e.g. `/v1/`, `/v2/`) is present in the Core API URL structure. Bunny uses breaking-change-via-new-endpoint rather than version prefixes. The API is unversioned from the URL perspective.
Source: OpenAPI spec URL structure + docs observation (LOW-MEDIUM confidence — inferred from spec URLs, not an official versioning statement).

### Rate Limits (LOW confidence — official docs pages 404'd)

The `docs.bunny.net/reference/api-limits` page returned 404 during research. Key facts gathered from secondary sources:

- HTTP 429 is returned when limits are exceeded.
- Edge Storage limits are applied **per-server** — connecting to multiple regional servers multiplies effective limits.
- No specific req/sec or req/min numbers were obtainable from official docs.
- No documented `Retry-After` or `X-RateLimit-*` headers confirmed.

**Recommendation for implementation:** Implement conservative exponential backoff on 429 responses (start at 1s, cap at 32s, 5 retries). This is the safe default when official limits are undocumented. Flag this as needing manual verification against Bunny support or community reports before v1 ships.

---

## 2. Release Pipeline

### GoReleaser

**Use: GoReleaser v2.15.4** (latest stable as of 2026-04-21)
**Not: goreleaser v1** — v2 is current; v1 is unmaintained and lacks Homebrew Casks support.
**Not: manual release scripts** — multi-arch cross-compilation, checksum generation, and package manager publication are all standard goreleaser features.

Confidence: HIGH — verified from GitHub releases page.

**Installation in CI (build-time only):**
```yaml
- uses: goreleaser/goreleaser-action@v7
  with:
    version: "~> v2"
    args: release --clean
  env:
    GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

**Minimal .goreleaser.yaml shape:**
```yaml
version: 2

project_name: burrow

before:
  hooks:
    - go mod tidy

builds:
  - id: burrow
    binary: burrow
    main: ./cmd/burrow
    env:
      - CGO_ENABLED=0
    goos: [linux, darwin, windows]
    goarch: [amd64, arm64]
    ldflags:
      - -s -w
      - -X main.version={{.Version}}
      - -X main.commit={{.Commit}}
      - -X main.date={{.Date}}

archives:
  - id: burrow
    builds: [burrow]
    format: tar.gz
    format_overrides:
      - goos: windows
        format: zip
    name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"

checksum:
  name_template: checksums.txt
  algorithm: sha256

changelog:
  sort: asc
  use: github
  groups:
    - title: Features
      regexp: '^feat'
    - title: Bug Fixes
      regexp: '^fix'
    - title: Other
      regexp: '.*'

homebrew_casks:
  - name: burrow
    repository:
      owner: sandwich
      name: homebrew-tap
    description: "Scriptable CLI for the Bunny.net CDN platform"
    homepage: "https://github.com/sandwich/burrow"
    license: MIT
    generate_completions_from_executable: true

scoops:
  - name: burrow
    repository:
      owner: sandwich
      name: scoop-bucket
    homepage: "https://github.com/sandwich/burrow"
    description: "Scriptable CLI for the Bunny.net CDN platform"
    license: MIT

aurs:
  - name: burrow-bin
    git_url: "ssh://aur@aur.archlinux.org/burrow-bin.git"
    private_key: "{{ .Env.AUR_KEY }}"
    homepage: "https://github.com/sandwich/burrow"
    description: "Scriptable CLI for the Bunny.net CDN platform"
    license: MIT

signs:
  - artifacts: checksum
    args: ["--batch", "-u", "{{ .Env.GPG_FINGERPRINT }}", "--output",
           "${signature}", "--detach-sign", "${artifact}"]

release:
  github:
    owner: sandwich
    name: burrow
```

**Homebrew: Casks not Formulas.** GoReleaser deprecated `brews` (Homebrew Formulas) in v2.10. Use `homebrew_casks`. The `generate_completions_from_executable: true` field (added v2.15) instructs Homebrew to invoke the binary at install time to dump completion scripts — this works with any binary that supports `completion bash|zsh|fish` subcommands, not just cobra.

**AUR note:** goreleaser generates a `PKGBUILD` for binary-only packages and enforces the `-bin` suffix. The `git_url` must be the SSH URL for the AUR repo. Requires `AUR_KEY` env var (unencrypted SSH private key) in CI secrets.

**Scoop note:** Use `scoops` (plural) not `scoop` — the singular form was deprecated in v2.

---

## 3. CI/CD — GitHub Actions

### Workflow Structure

Two workflows:

**`.github/workflows/ci.yml`** — runs on every push/PR:
```yaml
name: CI
on:
  push:
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.21"
          cache: true
      - run: go build ./...
      - run: go test ./...
      - run: go vet ./...

  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.21"
          cache: true
      - uses: golangci/golangci-lint-action@v8
        with:
          version: v2.12.1

  vuln:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.21"
      - run: go install golang.org/x/vuln/cmd/govulncheck@latest
      - run: govulncheck ./...
```

**`.github/workflows/release.yml`** — runs on tag push:
```yaml
name: Release
on:
  push:
    tags: ["v*"]

permissions:
  contents: write
  id-token: write
  attestations: write

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v5
        with:
          go-version: "1.21"
          cache: true
      - uses: sigstore/cosign-installer@v3
      - uses: goreleaser/goreleaser-action@v7
        with:
          version: "~> v2"
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          AUR_KEY: ${{ secrets.AUR_KEY }}
```

**Why `fetch-depth: 0`:** GoReleaser needs full git history to compute the changelog and determine the previous tag.

**Why `id-token: write` + `attestations: write`:** Required for keyless cosign signing via GitHub's OIDC token. Without these permissions, cosign cannot generate a certificate from Sigstore's Fulcio CA.

---

## 4. Linting

**Use: golangci-lint v2.12.1** (latest as of 2026-05-01)
**Not: golangci-lint v1** — v1 config format is incompatible; v2 dropped `enable-all`/`disable-all`.
**Not: `go vet` alone** — golangci-lint runs vet plus 100+ additional analyzers in parallel.

Confidence: HIGH — version verified from GitHub releases.

**Minimal `.golangci.yml` for a stdlib-only Go project:**
```yaml
version: "2"

linters:
  default: standard
  enable:
    - bodyclose      # HTTP response body close check
    - errcheck       # unchecked errors
    - govet          # go vet checks
    - staticcheck    # SA/S/QF staticcheck rules
    - noctx          # HTTP requests without context
    - gosec          # security lints (G401, G501, etc.)
    - misspell       # common misspellings
    - gofmt          # format check (redundant if CI also runs gofmt -l)
  disable:
    - exhaustruct    # over-strict for internal structs

issues:
  max-issues-per-linter: 0
  max-same-issues: 0

run:
  timeout: 5m
```

**What changed from v1:** `enable-all`/`disable-all` replaced by `linters.default: all|none|standard|fast`. Config file now requires `version: "2"` at the top. Use `golangci-lint migrate` to convert an existing v1 config.

**Installation in CI:** Use the official `golangci/golangci-lint-action@v8` action — it caches the binary and lint results between runs.

---

## 5. Vulnerability Scanning

**Use: govulncheck v1.3.0** (latest stable as of 2026-04-22)
**Not: Trivy alone for Go source scanning** — Trivy scans Go binaries using module graph analysis, producing false positives for vulnerabilities in code paths that aren't actually called. govulncheck uses static analysis to confirm call reachability and is the authoritative tool from the Go security team.
**Not: Trivy instead of govulncheck** — they are complementary: govulncheck for source/binary Go vulns; Trivy for container image scanning (not needed for a CLI release).

Confidence: HIGH for govulncheck (official Go tool); MEDIUM for Trivy dismissal (based on known behavior from docs/community discussion).

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

Since burrow has zero runtime deps, govulncheck's value is primarily for stdlib vulnerabilities (e.g. `crypto/tls`, `net/http` CVEs). Still worth running — stdlib CVEs happen.

---

## 6. Signing and Supply Chain

**Use: cosign (Sigstore) keyless signing** via GitHub Actions OIDC
**Not: GPG signing** — GPG requires key management overhead and private key distribution. Keyless cosign ties signatures to GitHub's OIDC identity, which is auditable via the Rekor transparency log without any key distribution problem.

Confidence: MEDIUM — cosign is the ecosystem standard; keyless via OIDC is the recommended approach per Sigstore docs and goreleaser example-supply-chain repo.

**What to sign:** Sign the `checksums.txt` file (not individual archives). Users verify `checksums.txt.sig` against the cosign certificate, then `sha256sum -c checksums.txt` verifies all archives.

**goreleaser signs config:**
```yaml
signs:
  - cmd: cosign
    artifacts: checksum
    output: true
    args:
      - "sign-blob"
      - "--yes"
      - "--bundle=${signature}"
      - "${artifact}"
```

**SBOM generation:** Use `goreleaser`'s built-in SBOM support via `syft` (installed separately in CI):
```yaml
sboms:
  - artifacts: archive
    id: sbom
```

---

## 7. Changelog Automation

**Use: goreleaser's built-in changelog** with `use: github` (generates from PR titles and commit messages, groups by prefix)
**Not: git-cliff** — goreleaser's native changelog is sufficient for a single-maintainer project; git-cliff adds a dependency and separate config file for marginal gain at this scale.
**Not: github-changelog-generator** — Ruby dependency, separate toolchain, legacy.

Confidence: MEDIUM — git-cliff is actively maintained and superior for complex projects, but for a simple Go CLI the goreleaser native approach reduces moving parts.

**Manual CHANGELOG.md:** Follow Keep a Changelog format (`keepachangelog.com`). Maintain it manually per release by editing the goreleaser-generated release notes into structured format. This is the pragmatic choice for a single-maintainer project.

---

## 8. Output Formatting (Runtime — stays stdlib)

**Use: hand-rolled table, JSON, YAML formatting using stdlib only**
**Not: `olekukonko/tablewriter`** — adds a runtime dep; stdlib `text/tabwriter` is sufficient for aligned columns.
**Not: `gopkg.in/yaml.v3`** — adds a runtime dep; for YAML output, the subset of YAML that is valid JSON can be printed as JSON (since JSON is valid YAML 1.2). For true YAML output, implement a minimal encoder or accept the dep with justification.

Confidence: HIGH for table/JSON via stdlib; MEDIUM for YAML (the stdlib-only YAML output path requires a hand-rolled encoder or accepting that JSON output satisfies YAML consumers).

**Recommended approach:**
- `--output json`: use `encoding/json` with `json.MarshalIndent`
- `--output table`: use `text/tabwriter` with tab-separated rows
- `--output tsv`: raw tab-separated printing to stdout
- `--output yaml`: consider accepting `gopkg.in/yaml.v3` as the sole justified runtime dep (it is pure Go, MIT-licensed, minimal, and the ecosystem standard). Decision: document the tradeoff; defer to implementation phase.

---

## 9. Shell Completions (Runtime — hand-rolled, no cobra)

Burrow uses a custom `internal/cli/` framework built on `flag`. Cobra's completion system is not available.

**Use: hand-rolled `completion` subcommand** that prints static shell completion scripts.
**Not: cobra** — the project deliberately avoids cobra; introducing it for completions would restructure the entire CLI framework.
**Not: `posener/complete`** — designed for `flag`-based CLIs (dynamically installs itself via environment variable), but it's a runtime dependency and modifies install behavior in a way that conflicts with package-manager distribution.

Confidence: MEDIUM — hand-rolled completions are the only runtime-dep-free path for a non-cobra CLI.

**Pattern:** Embed static completion scripts as Go string constants, output via `burrow completion bash|zsh|fish|powershell`. Scripts reference a fixed set of top-level commands and common flags; dynamic contract-driven completions (completing known endpoint paths) require the contract to be read at completion-script generation time, which is achievable.

**goreleaser integration:** With `generate_completions_from_executable: true` in `homebrew_casks`, Homebrew will call `burrow completion bash`, `burrow completion zsh`, `burrow completion fish` at install time and install the outputs automatically. This requires the binary to accept those subcommands and print to stdout.

**AUR / Scoop completions:** Declare completion file install paths in the PKGBUILD `package()` function. goreleaser's AUR package template supports a `package` override block for this.

---

## 10. Manpage Generation (Build-time)

**Use: `muesli/mango` with `mango/mflag` adapter** — supports Go's standard `flag` package via a visitor pattern.
**Not: cobra's built-in manpage gen** — cobra is not used.
**Not: pandoc/ronn/scdoc** — external toolchain dependencies; mango generates roff natively from Go.

Confidence: MEDIUM — mango supports stdlib `flag` (confirmed from README); activity level is moderate (packaged in Debian/Arch, actively used).

**Pattern:**
```go
// cmd/burrow/gendocs.go (build tag: generate)
//go:build ignore

package main

import (
    "flag"
    "fmt"
    "github.com/muesli/mango"
    "github.com/muesli/mango/mflag"
    "github.com/muesli/roff"
)

func main() {
    manPage := mango.NewManPage(1, "burrow", "CLI for the Bunny.net platform")
    flag.VisitAll(mflag.FlagVisitor(manPage))
    fmt.Println(manPage.Build(roff.NewDocument()))
}
```

mango is a **build-time only** dependency invoked via `go generate` or a Makefile target, not part of the shipped binary. Add to `tools.go` with a blank import to pin the version:
```go
//go:build tools
package tools
import _ "github.com/muesli/mango"
```

Generated manpages (`.1` files) ship in goreleaser archives and are installed by Homebrew Casks (via the `manpages` field), AUR PKGBUILD, and Scoop manifests.

---

## 11. OSS Hygiene Files

These are not tools but required artifacts for a credible public OSS release:

| File | Notes |
|------|-------|
| `LICENSE` | MIT or Apache-2.0; decide and commit before v1 |
| `CONTRIBUTING.md` | PR workflow, development setup, test requirements |
| `CODE_OF_CONDUCT.md` | Contributor Covenant is the standard template |
| `SECURITY.md` | Vulnerability reporting policy; link to GitHub private advisory |
| `.github/ISSUE_TEMPLATE/bug_report.md` | Structured bug reports |
| `.github/ISSUE_TEMPLATE/feature_request.md` | Feature requests |
| `.github/pull_request_template.md` | PR checklist |
| `CHANGELOG.md` | Keep a Changelog format; start with `[Unreleased]` section |

---

## Alternatives Considered

| Recommended | Alternative | Why Not |
|-------------|-------------|---------|
| GoReleaser v2 | Manual release scripts | goreleaser handles multi-arch cross-compile, checksum gen, Homebrew/AUR/Scoop publication atomically |
| Homebrew Casks | Homebrew Formulas (brews) | Deprecated in goreleaser v2.10 |
| golangci-lint v2 | revive, staticcheck alone | golangci-lint runs 100+ linters in parallel with caching; single config file |
| govulncheck | Trivy (for source scanning) | Trivy produces false positives for Go source; govulncheck does reachability analysis |
| cosign keyless signing | GPG signing | GPG requires key distribution; cosign OIDC ties to GitHub identity automatically |
| hand-rolled completions | posener/complete | posener/complete is a runtime dep; installs itself via env var — incompatible with package manager distribution model |
| muesli/mango (build-time) | cobra manpage gen | cobra not used in burrow |
| goreleaser native changelog | git-cliff | git-cliff is superior for large projects; overkill for single-maintainer CLI at this stage |

---

## What NOT to Use

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| `spf13/cobra` | Burrow's CLI framework is custom; adopting cobra would require restructuring the entire command tree | Keep `internal/cli/`; hand-roll completions |
| `spf13/viper` | Config is a single small JSON file; viper adds 50+ transitive deps for a problem already solved by `encoding/json` | `internal/config/Manager` already works |
| `olekukonko/tablewriter` | Runtime dep for formatting output; `text/tabwriter` covers the use case | `text/tabwriter` (stdlib) |
| `goreleaser/goreleaser-pro` | Paid tier; all needed features (multi-arch, Homebrew, AUR, Scoop, signing) are in the free tier | goreleaser OSS v2 |
| `golangci-lint v1` | Config format incompatible with v2; `enable-all` removed | golangci-lint v2.12.1 |
| `scoop` (singular) in .goreleaser.yaml | Deprecated in favor of `scoops` (plural) | `scoops` |
| `brews` in .goreleaser.yaml | Deprecated in v2.10 | `homebrew_casks` |
| Trivy for Go source vuln scanning | High false positive rate for Go; doesn't do call-graph reachability | govulncheck |

---

## Version Compatibility Summary

| Tool | Version | Verified |
|------|---------|---------|
| goreleaser | v2.15.4 (stable as of 2026-04-21) | YES — GitHub releases page |
| goreleaser-action | v7 | YES — official docs |
| golangci-lint | v2.12.1 (as of 2026-05-01) | YES — GitHub releases |
| golangci-lint-action | v8 | YES — official action repo |
| govulncheck | v1.3.0 (as of 2026-04-22) | YES — pkg.go.dev |
| cosign-installer action | v3 | YES — official Sigstore docs |
| Go toolchain (runtime) | 1.21+ (already locked) | Existing constraint |
| muesli/mango | latest (no breaking changes seen) | MEDIUM — pkg.go.dev, not version-pinned in research |

---

## Sources

- `github.com/goreleaser/goreleaser/releases` — goreleaser v2.15.4 version (HIGH)
- `goreleaser.com/customization/ci/actions/` — GitHub Actions workflow, goreleaser-action@v7 (HIGH)
- `goreleaser.com/customization/homebrew/` — Homebrew Casks vs Formulas deprecation (HIGH)
- `goreleaser.com/customization/publish/scoop/` — Scoop config (HIGH)
- `goreleaser.com/customization/aur/` — AUR config (HIGH)
- `goreleaser.com/blog/goreleaser-v2.15/` — generate_completions_from_executable (MEDIUM)
- `github.com/golangci/golangci-lint/releases` — v2.12.1 version (HIGH)
- `golangci-lint.run/docs/configuration/file/` — v2 config format, linters.default (HIGH)
- `pkg.go.dev/golang.org/x/vuln/cmd/govulncheck` — v1.3.0 version (HIGH)
- `docs.bunny.net/openapi` — official OpenAPI spec URLs (MEDIUM)
- `docs.bunny.net/reference/bunnynet-api-overview` — AccessKey auth header (MEDIUM)
- `github.com/muesli/mango/blob/main/README.md` — stdlib flag support via mflag (MEDIUM)
- `github.com/goreleaser/example-supply-chain` — cosign + SBOM + attestation pattern (MEDIUM)
- `github.com/aquasecurity/trivy/discussions/5625` — Trivy false positives for Go (MEDIUM)
- `docs.bunny.net/reference/api-limits` — 404'd; rate limits unverified (LOW — needs manual research)

---

## Open Research Gaps

1. **Bunny.net rate limits** — The official `api-limits` and `edge-storage-api-limits` pages returned 404 during research. Exact req/sec or req/min thresholds are unknown. The implementation should use conservative 429-triggered backoff and this gap should be closed by checking with Bunny support or reading community reports before the rate-limiting phase ships.

2. **Storage API base URL** — Regional storage URLs (e.g. `storage.bunnycdn.com`, `uk.storage.bunnycdn.com`) need confirmation. The OpenAPI spec for Storage should clarify this.

3. **`generate_completions_from_executable` compatibility** — Whether this Homebrew feature works with any binary subcommand convention (not just cobra's `completion bash|zsh|fish`) needs a test during the completion-implementation phase. The announcement did not specify CLI framework requirements.

4. **mango and multi-level subcommands** — burrow has nested subcommands (`burrow contracts init`, `burrow endpoints list`, etc.). mango's support for subcommand hierarchies beyond top-level flags needs verification during the manpage implementation phase.

---

*Stack research for: burrow — public OSS Go CLI for Bunny.net*
*Researched: 2026-05-03*
