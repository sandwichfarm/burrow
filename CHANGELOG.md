# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

<!-- Add user-visible changes here as PRs land. Use the categories below as needed:
     Added / Changed / Deprecated / Removed / Fixed / Security
-->

## [1.0.0] - YYYY-MM-DD

First public release. burrow is now installable in one command across macOS, Linux, and Windows
via Homebrew, AUR, and Scoop. Releases are reproducible, signed via cosign keyless mode (Sigstore),
and ship with a per-archive SBOM.

### Added

#### Stability + Defensive HTTP (Phase 1)

- `internal/httputil.BoundedRead` caps every HTTP response body read; raises `ErrTruncated` on over-cap (default 100 MB; configurable via `BURROW_MAX_RESPONSE_SIZE`).
- `internal/httputil.NewTransport` composes a per-host `RateLimitedTransport` (token bucket, conservative defaults: 10 req/s, burst 20) and a `RetryTransport` (method-gated: GET/HEAD/OPTIONS retry on 429 and 5xx with full-jitter exponential backoff; POST/PUT/PATCH/DELETE never retry).
- `Retry-After` header parsing (integer seconds + HTTP-date) honored by the retry transport.
- HTML extraction in `internal/readme` upgraded from regex-only to `golang.org/x/net/html` walker with regex fallback; SHA-256 page-shape hash detects upstream HTML changes and emits a warning before user-visible failure.
- `auth login` and `doctor` emit explicit stderr warnings when the credential store auto-falls-back to the plaintext `file` backend (`STAB-05`).
- macOS Keychain skipped automatically in CI (`CI=true` or `GITHUB_ACTIONS=true`); `doctor` documents `BUNNY_API_KEY` as the supported headless auth pattern (`STAB-06`).

#### Bundled Contract + Key-Scope Awareness (Phase 2)

- `internal/contracts/data/contract.json` now ships embedded via `//go:embed` and contains 202 endpoints across PullZone, Storage Zone, Stream, Statistics, Purge, and DNS — sourced from Bunny.net's official OpenAPI specs (Core, Stream, Shield, Storage, Edge Scripting), not HTML scraping.
- Layered contract resolution chain: on-disk → environment override (`BURROW_CONTRACT_PATH`) → config-dir → bundled fallback (with one-time stderr notice). `endpoints list` is useful immediately after install with no setup.
- `contracts sync` now `Merge`s into the existing contract instead of replacing — entries marked `"user_defined": true` are preserved across sync; deprecated upstream endpoints are kept and marked, not deleted.
- Each endpoint carries a `key_scope` annotation (`account` | `storage` | `stream`); `endpoints call` warns on stderr when the active credential's scope mismatches the endpoint scope. Suppressible via `--ignore-scope`.
- `BURROW_STREAM_BASE_URL` and `BURROW_STORAGE_BASE_URL` env vars (and matching flags) override per-service base URLs independently of the global `BURROW_BASE_URL`.
- `burrow doctor` expanded with: contract-source reporting, key-scope counts, concurrent connectivity probes against each Bunny base URL, and contract validation.

#### Output Formatter + UX Polish (Phase 3)

- `internal/format` ships a `Formatter` interface with JSON, YAML, table, and TSV emitters; YAML is a stdlib-only implementation.
- `--output json|yaml|table|tsv` is supported on every read command (`endpoints list`, `endpoints resolve`, `contracts show`, `contracts validate`, `doctor`); `api` accepts `--output json|yaml`.
- `burrow version --json` emits `{version, commit, date, go_version}` for CI version-match assertions.
- Global `--debug` flag prints request/response metadata to stderr with the `AccessKey` header value redacted; stdout is unaffected in `--output json` mode.
- `NO_COLOR` env var (per no-color.org) and `--no-color` flag suppress ANSI escapes; structured formats (json/yaml/tsv) are always color-free.
- `--help` includes at least one concrete example invocation per command; root help groups subcommands by area (auth, api, endpoints, contracts, scrape, config, doctor, completion, version).
- Stdout-purity invariant: every read command with `--output json` passes `json.Valid(stdout)` — verified by dedicated CI tests.

#### Shell Completions (Phase 4)

- `burrow completion bash|zsh|fish|powershell` emits a static completion script suitable for sourcing or installing.
- Tab-completion covers top-level subcommands, common flags (`--output`, `--debug`, `--no-color`, `--base-url`), and contract-aware endpoint paths read from the local contract on completion-time (no network, no credential resolution).
- Offline-by-construction: completion subcommands never open sockets, never resolve credentials, never spawn credential-store subprocesses. Verified by a Linux `unshare -rn` test asserting <200ms latency under blocked networking.

#### Release Infrastructure + OSS Hygiene (Phase 5)

- `LICENSE` (MIT), `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1), `SECURITY.md`, `CHANGELOG.md`, GitHub issue/PR templates, and `.github/workflows/ci.yml` + `release.yml`.
- Multi-platform binaries built by goreleaser v2 for `linux/{amd64,arm64}`, `darwin/{amd64,arm64}`, `windows/{amd64,arm64}`.
- Per-archive SHA-256 checksums (`checksums.txt`); cosign keyless signatures (`.sig` + `.crt`) per artifact via Sigstore Fulcio (GitHub OIDC); syft SBOMs (`*.sbom.json`) per archive.
- Distribution channels: Homebrew tap (`sandwich/homebrew-tap`), Arch User Repository (`burrow` PKGBUILD), Scoop bucket (`sandwich/scoop-bucket`).
- Manpages generated at build time via `muesli/mango` (build-time only, `//go:build tools` constraint — not in the runtime closure) and bundled in archives.
- CI matrix: Go 1.21 + 1.22 × ubuntu-latest, macos-latest, windows-latest. Race detector on Linux only. golangci-lint v2 (gofmt, govet, staticcheck, errcheck, unused, ineffassign, goimports). govulncheck ./... blocks on HIGH/CRITICAL. Failing CI blocks merge to `main`.
- Release workflow asserts `./burrow version` matches the git tag — version drift fails the release.

[Unreleased]: https://github.com/sandwich/burrow/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/sandwich/burrow/releases/tag/v1.0.0
