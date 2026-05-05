# Requirements: burrow

**Defined:** 2026-05-03
**Core Value:** A trustworthy, scriptable Bunny.net CLI that anyone can install in one command and use safely in CI.

## v1 Requirements

Requirements for the first public OSS release (v1.0.0). Each maps to exactly one roadmap phase.

### Stability — Defensive HTTP, Auth, and Diagnostics

- [x] **STAB-01**: All HTTP response bodies are read through a bounded-size helper (`internal/httputil`) that caps memory usage and surfaces a typed truncation error when the cap is exceeded. No call site uses `io.ReadAll` against an arbitrary server.
- [x] **STAB-02**: A `RateLimitedTransport` wraps the shared HTTP client used by every command, applying per-host token-bucket throttling, parsing `Retry-After` (integer seconds and HTTP-date), and using full-jitter exponential backoff with conservative defaults (500ms base, 60s cap, ≤5 retries).
- [x] **STAB-03**: Auto-retry is gated by HTTP method: `GET`/`HEAD`/`OPTIONS` retry on `429` and `5xx`; `POST`/`PUT`/`PATCH`/`DELETE` never auto-retry, even on `429`. Non-idempotent failures surface immediately with a clear error.
- [x] **STAB-04**: `contracts sync` HTML extraction uses `golang.org/x/net/html` to walk the document; falls back to a regex pass when SSR props are missing; and detects shape changes (page hash mismatch) emitting a clear warning before any user-visible failure.
- [x] **STAB-05**: When the credential store auto-falls-back to the plaintext `file` backend (because no native store is available), `auth login` and `doctor` emit an explicit stderr warning. `doctor` flags `file` as a security concern.
- [x] **STAB-06**: macOS Keychain is skipped automatically in CI environments (`CI=true` or `GITHUB_ACTIONS=true`); `doctor` documents `BUNNY_API_KEY` as the supported CI auth pattern.

### Contract — Bundled, OpenAPI-Sourced, Multi-Key-Aware

- [x] **CONT-01**: A curated `internal/contracts/data/contract.json` is embedded in the binary via `go:embed` and covers the major Bunny.net surface: PullZone, Storage Zone, Stream, Statistics, Purge, and DNS.
- [ ] **CONT-02**: The bundled contract is authored from Bunny's official OpenAPI specs (Core, Stream, Shield, Storage, Edge Scripting) — not from HTML scraping — using `burrow contracts import-openapi` against the spec URLs published Jan 2026.
- [x] **CONT-03**: Contract loading uses layered resolution: on-disk contract takes precedence; falls back to bundled contract with a one-time stderr notice. `endpoints list` is useful immediately after install with no setup.
- [ ] **CONT-04**: `burrow contracts sync` *merges* into the existing contract (never replaces). Entries marked `"user_defined": true` are preserved across sync. Conflicts surface as warnings, not silent overwrites.
- [x] **CONT-05**: Each bundled contract endpoint carries a `key_scope` annotation (`account` | `storage` | `stream`). When the active credential's scope mismatches the endpoint's scope at call time, `endpoints call` prints a clear stderr warning before the request.
- [ ] **CONT-06**: `BURROW_STREAM_BASE_URL` and `BURROW_STORAGE_BASE_URL` env vars (and matching flags) override per-service base URLs independently of the global `BURROW_BASE_URL`, so users can target the right Bunny service without overriding all of them.
- [x] **CONT-07**: `burrow doctor` is expanded to: verify connectivity to each Bunny base URL, validate the active contract, report the resolved credential store and warn on plaintext fallback, and report whether the bundled contract is in use vs an on-disk one.

### Output / UX — Scriptability + Polish

- [x] **UX-01**: A `Formatter` interface in `internal/format` produces JSON, YAML, table, and TSV output. Command handlers hand off `any` data and never call `json.Marshal` directly.
- [x] **UX-02**: `--output json|yaml|table|tsv` is supported on all read commands (`endpoints list`, `endpoints resolve`, `contracts validate`, `api`, `doctor`). Default is human-readable; explicit flag is binding.
- [x] **UX-03**: When `--output json` is set, stdout contains exactly one valid JSON document; all logs, warnings, and progress go to stderr. Verified by a CI test that pipes every read command through `json.Valid`.
- [x] **UX-04**: `burrow version` prints a human-readable line; `burrow version --json` emits structured `{version, commit, date, go_version}` for scripts and CI version-match assertions.
- [x] **UX-05**: A global `--debug` flag prints request/response metadata to stderr with the `AccessKey` header value redacted. `--debug` never alters stdout in `--output json` mode.
- [x] **UX-06**: `NO_COLOR` env var (per `no-color.org`) and a `--no-color` flag suppress all ANSI escapes in human-readable output. `--output json|yaml|tsv` is always color-free regardless.
- [x] **UX-07**: Every command's `--help` includes at least one concrete example invocation. Top-level `burrow --help` lists subcommands grouped by area (auth, api, endpoints, contracts, scrape, config, doctor, completion, version).

### Completions — Shell-Native and Offline-Only

- [x] **COMP-01**: `burrow completion bash|zsh|fish|powershell` prints a static shell completion script suitable for sourcing or installing into the shell's completion directory.
- [x] **COMP-02**: Completions cover top-level subcommands, common flags (`--output`, `--debug`, `--no-color`, `--base-url`), and contract-aware endpoint paths (read from local contract on completion-time, no network).
- [x] **COMP-03**: Completion subcommands are strictly offline: they never open sockets, never resolve credentials, never spawn subprocesses for credential stores. Verified by a `unshare -n`-style test asserting completion completes successfully with networking blocked, in <200ms.

### Release Infrastructure — Multi-Platform, Multi-Channel

- [x] **REL-01**: A `.goreleaser.yaml` (goreleaser v2.15+) builds binaries for `linux/{amd64,arm64}`, `darwin/{amd64,arm64}`, and `windows/{amd64,arm64}` from a single `v*` tag.
- [x] **REL-02**: Each release publishes a `checksums.txt` (SHA-256 over all artifacts) alongside the binaries.
- [x] **REL-03**: Release artifacts are signed using `cosign` keyless mode (GitHub OIDC via Sigstore) and accompanied by a `syft`-generated SBOM.
- [x] **REL-04**: A Homebrew tap (`sandwich/homebrew-tap`) is updated automatically on release via goreleaser's `homebrew_casks` block; `brew install sandwich/tap/burrow` works on macOS and Linux.
- [x] **REL-05**: An AUR `PKGBUILD` is published automatically on release via goreleaser's `aurs` block; `yay -S burrow` works on Arch.
- [x] **REL-06**: A Scoop manifest is published automatically on release via goreleaser's `scoops` block; `scoop install burrow` works on Windows.
- [x] **REL-07**: Manpages are generated at build time (via `muesli/mango` or equivalent) and ship in the goreleaser archives so package managers install them automatically.
- [x] **REL-08**: The release workflow asserts `./burrow version` (and `--version` flag if any) reports a string equal to the git tag — version drift fails the release.

### OSS Hygiene — License, Contribution, Security

- [x] **HYG-01**: Repository root contains a `LICENSE` file with a chosen permissive license (decision: MIT vs Apache-2.0 — finalized before Phase 5 begins).
- [x] **HYG-02**: `CONTRIBUTING.md` documents the local dev loop, how to run tests, the commit/PR conventions, and where to file bugs.
- [x] **HYG-03**: `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1) is present.
- [x] **HYG-04**: `SECURITY.md` documents private vulnerability disclosure (GitHub's private security advisories enabled on the repo).
- [x] **HYG-05**: `.github/ISSUE_TEMPLATE/` contains bug-report and feature-request templates; `.github/PULL_REQUEST_TEMPLATE.md` exists.
- [x] **HYG-06**: `CHANGELOG.md` follows the Keep a Changelog format and is updated as part of every PR that changes user-visible behavior. The first entry is `[1.0.0]` on the v1 release date.

### CI / CD — Quality Gates and Release Automation

- [x] **CICD-01**: A `.github/workflows/ci.yml` runs on every push and PR: `go test ./...` (with `-race` on linux), `golangci-lint v2` against the project config, and `govulncheck v1` against the source.
- [x] **CICD-02**: CI runs the test suite on linux, macOS, and Windows runners (matrix), so platform-specific code paths (credential stores, path handling) are covered.
- [x] **CICD-03**: A `.github/workflows/release.yml` triggers on `v*` tag push and runs goreleaser end-to-end with `permissions: id-token: write` for cosign keyless signing.
- [x] **CICD-04**: Failing CI blocks merge to `main` (branch protection rule documented in CONTRIBUTING.md, configured on the repo). [Documentation half done in Phase 5; configuration half is maintainer-only via GitHub UI — tracked in 05-HUMAN-UAT.md item 4.]

### Test Suite — Coverage of New Surfaces and Pitfall Mitigations

- [x] **TEST-01**: `internal/httputil` has tests for: read under cap, read at cap (truncation error), read of zero-length body, and read with a context-cancelled reader.
- [x] **TEST-02**: `internal/bunny/transport.go` has tests using a mock RoundTripper for: 429 with `Retry-After: 5` (integer), 429 with `Retry-After: <HTTP-date>`, 5xx exponential backoff with full-jitter, per-host limiter isolation, and method-based retry gating (POST never retries).
- [x] **TEST-03**: `internal/format` has tests for each formatter (JSON, YAML, table, TSV) including empty inputs, nested structures, and a stdout-purity assertion test.
- [x] **TEST-04**: A CI integration test pipes `endpoints list --output json`, `contracts validate --output json`, and `api GET /pullzone --output json` through `json.Valid` and fails on any non-JSON byte on stdout.
- [x] **TEST-05**: `internal/contracts/embedded.go` has tests asserting the bundled contract is non-empty, parses without errors, and contains expected endpoint groups (PullZone, Storage Zone, Stream).
- [x] **TEST-06**: `internal/readme/ssr.go` and `internal/scrape/htmlparse.go` have fixture-driven tests for: well-formed Bunny docs page, SSR props missing (regex fallback), DOM-walk fallback, and a shape-change-detected warning.
- [x] **TEST-07**: `internal/credentials` has tests covering each backend's failure modes (mocked via `executil`): keychain unavailable, secret-tool exit-1, pass not installed, registry write failure, file-store fallback warning emitted.
- [x] **TEST-08**: `burrow completion`'s offline guarantee is verified by a test that runs the subcommand under blocked networking and asserts it returns successfully in <200ms.
- [x] **TEST-09**: `contracts sync` has a test asserting that a contract entry tagged `user_defined: true` survives a sync that would otherwise rewrite it.
- [x] **TEST-10**: The release workflow contains a step asserting `./burrow version` matches `${{ github.ref_name }}`.

## v2 Requirements

Acknowledged but deferred to a post-v1 milestone. Tracked here so they're not re-discovered.

### Resource-Aware Subcommands

- **RES-01**: `burrow pullzone list|create|delete|purge` as first-class commands wrapping the contract calls
- **RES-02**: `burrow stream upload <file>` with TUS resumable upload protocol support
- **RES-03**: `burrow storage sync <local> <zone>` (likely deferred to a "use rclone" pointer in docs rather than reimplemented)
- **RES-04**: `burrow logs tail` for streaming the (currently one-shot, pipe-separated) Bunny logging API

### Multi-Credential Storage

- **CRED-01**: Store and resolve multiple credentials side-by-side (account key + per-storage-zone passwords + per-stream-library keys), with auto-selection by `key_scope` from the contract

### Hosted Docs Site

- **DOCS-01**: A static docs site (mdBook/Hugo/Docusaurus) hosted at a permanent URL with task-oriented guides

### Extended Output Formatting

- **FMT-01**: `--output template=<go-template>` for arbitrary structured output
- **FMT-02**: `--output csv` (in addition to TSV)

## Out of Scope

| Feature | Reason |
|---------|--------|
| Resource-aware subcommands (`burrow pullzone list` etc.) | v1 stays a contract-driven generic CLI; resource subcommands are a meaty post-v1 milestone that compounds on a stable base |
| Hosted docs site | README + in-CLI examples + manpages cover v1; build a docs site if v1 demand justifies it |
| Real LLM-backed analyzer implementation | v1 keeps `BURROW_LLM_ANALYZER` as an extension point and ships only the heuristic reference; users bring their own LLM |
| Telemetry / phone-home | Never; the value prop includes scriptability without surveillance |
| Implicit stdin credential injection (without `--stdin` flag) | Avoided to prevent accidental key leakage |
| Multi-credential storage in v1 | v1 uses single credential + `key_scope` warnings; full multi-credential is post-v1 (see CRED-01) |
| TUS resumable upload | Large protocol implementation; defer to v2 with `burrow stream upload` resource command |
| Log streaming / tail | Bunny's logging API is one-shot pipe-separated download with 3-day retention; "streaming" requires polling and is deferred |
| Storage zone sync | Competes with rclone+S3-compat which is mature; v2 likely points users at rclone instead |
| Resource-locking / state files | This is a CLI, not Terraform; state belongs to the user |
| Replacing the custom CLI framework with cobra | Existing framework works; rewriting risks regressions and adds external dep |

## Traceability

Populated by the roadmapper (2026-05-03).

| Requirement | Phase | Status |
|-------------|-------|--------|
| STAB-01 | Phase 1 | Complete |
| STAB-02 | Phase 1 | Complete |
| STAB-03 | Phase 1 | Complete |
| STAB-04 | Phase 1 | Complete |
| STAB-05 | Phase 1 | Complete |
| STAB-06 | Phase 1 | Complete |
| CONT-01 | Phase 2 | Complete |
| CONT-02 | Phase 2 | Pending |
| CONT-03 | Phase 2 | Complete |
| CONT-04 | Phase 2 | Pending |
| CONT-05 | Phase 2 | Complete |
| CONT-06 | Phase 2 | Pending |
| CONT-07 | Phase 2 | Complete |
| UX-01 | Phase 3 | Complete |
| UX-02 | Phase 3 | Complete |
| UX-03 | Phase 3 | Complete |
| UX-04 | Phase 3 | Complete |
| UX-05 | Phase 3 | Complete |
| UX-06 | Phase 3 | Complete |
| UX-07 | Phase 3 | Complete |
| COMP-01 | Phase 4 | Complete |
| COMP-02 | Phase 4 | Complete |
| COMP-03 | Phase 4 | Complete |
| REL-01 | Phase 5 | Complete |
| REL-02 | Phase 5 | Complete |
| REL-03 | Phase 5 | Complete |
| REL-04 | Phase 5 | Complete |
| REL-05 | Phase 5 | Complete |
| REL-06 | Phase 5 | Complete |
| REL-07 | Phase 5 | Complete |
| REL-08 | Phase 5 | Complete |
| HYG-01 | Phase 5 | Complete |
| HYG-02 | Phase 5 | Complete |
| HYG-03 | Phase 5 | Complete |
| HYG-04 | Phase 5 | Complete |
| HYG-05 | Phase 5 | Complete |
| HYG-06 | Phase 5 | Complete |
| CICD-01 | Phase 5 | Complete |
| CICD-02 | Phase 5 | Complete |
| CICD-03 | Phase 5 | Complete |
| CICD-04 | Phase 5 | Complete (doc half — maintainer config tracked in HUMAN-UAT) |
| TEST-01 | Phase 1 | Complete |
| TEST-02 | Phase 1 | Complete |
| TEST-03 | Phase 3 | Complete |
| TEST-04 | Phase 3 | Complete |
| TEST-05 | Phase 2 | Complete |
| TEST-06 | Phase 1 | Complete |
| TEST-07 | Phase 1 | Complete |
| TEST-08 | Phase 4 | Complete |
| TEST-09 | Phase 2 | Complete |
| TEST-10 | Phase 5 | Complete |

**Coverage:**
- v1 requirements: 51 total
- Mapped to phases: 51 ✓
- Unmapped: 0 ✓

---
*Requirements defined: 2026-05-03*
*Last updated: 2026-05-03 — traceability populated by roadmapper*
