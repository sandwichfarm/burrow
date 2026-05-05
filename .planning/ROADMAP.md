# ROADMAP: burrow v1.0.0

**Milestone:** v1.0.0 — first public OSS release
**Created:** 2026-05-03
**Granularity:** standard (5 phases)
**Coverage:** 51/51 v1 requirements mapped

## Decision Log

### Tests: Folded into Producing Phases (not a standalone phase)

The research synthesizer proposed a dedicated Phase 6 for the test suite. After reviewing requirement
groupings, this roadmap folds each TEST requirement into the phase that produces the code under test:

- TEST-01 (httputil tests) → Phase 1 (httputil is produced in Phase 1)
- TEST-02 (transport tests) → Phase 1 (transport is produced in Phase 1)
- TEST-03 (formatter tests) → Phase 3 (format package is produced in Phase 3)
- TEST-04 (JSON stdout purity CI test) → Phase 3 (formatter contract established in Phase 3)
- TEST-05 (embedded contract tests) → Phase 2 (embedded contract is produced in Phase 2)
- TEST-06 (HTML parser fixture tests) → Phase 1 (HTML parser upgrade is in Phase 1)
- TEST-07 (credential store failure tests) → Phase 1 (credential warning logic is in Phase 1)
- TEST-08 (completion offline test) → Phase 4 (completions are produced in Phase 4)
- TEST-09 (contract merge/user-defined survival test) → Phase 2 (merge semantics are in Phase 2)
- TEST-10 (release version-match assertion) → Phase 5 (release workflow is in Phase 5)

Rationale: Each phase should be self-verifying. Tests written alongside production code catch
integration issues earlier and prevent shipping untested stability fixes. A dedicated "test cleanup"
phase creates an anti-pattern where code ships first and is tested only as an afterthought.

### OSS Hygiene + Release Infrastructure + CI/CD: Merged into Phase 5

The synthesizer proposed separate OSS hygiene and release phases. These are merged because:
- All three categories share the same completion gate: the first public `v*` tag
- LICENSE (HYG-01) is required by goreleaser before `.goreleaser.yaml` can be finalized
- CI workflows (CICD-01..04) must be in place before the release workflow (CICD-03) can fire
- None of these can ship independently — they form one coherent "ship-ready" gate

### License Decision Gate (HYG-01)

HYG-01 (choose MIT vs Apache-2.0) must be resolved before Phase 5 begins. The Homebrew Casks
`license:` field, the goreleaser AUR/Scoop config, and the go-licenses CI check all require a
committed `LICENSE` file. This is flagged as a requirements-gate: Phase 5 planning must confirm
the license is decided.

---

## Phases

- [ ] **Phase 1: HTTP Stability + Credential Hardening** — Cap all HTTP reads, add rate-limited retry transport, upgrade HTML extraction to x/net/html, and surface credential store warnings. Eliminates the four release-blocking production-readiness gaps.
- [ ] **Phase 2: Contract Bundling + Key Scope** — Embed a curated Bunny.net contract (sourced from official OpenAPI specs), add three-key scope annotations, expand doctor checks, and harden sync merge semantics. Makes `endpoints list` useful out of the box.
- [ ] **Phase 3: Output Formatter + UX Polish** — Implement the `Formatter` interface and wire `--output json|yaml|table|tsv` into all read commands. Add `--debug`, `NO_COLOR`, `burrow version --json`, and improved `--help` with examples.
- [ ] **Phase 4: Shell Completions** — Add `burrow completion bash|zsh|fish|powershell` with contract-aware endpoint path suggestions. Strictly offline: no network, no credential resolution.
- [ ] **Phase 5: OSS Hygiene + Release Infrastructure + CI/CD** — LICENSE, contributing files, GitHub templates, CHANGELOG, CI workflows (test + lint + vuln), goreleaser release pipeline (multi-platform binaries, Homebrew, AUR, Scoop, cosign, SBOM), and manpages.

---

## Phase Details

### Phase 1: HTTP Stability + Credential Hardening

**Goal**: The CLI is safe to run against arbitrary servers — responses are bounded, outbound calls are rate-limited with smart retry, HTML extraction is robust, and credential store fallback is explicit.

**Depends on**: Nothing (first phase; all new packages created here)

**Requirements**: STAB-01, STAB-02, STAB-03, STAB-04, STAB-05, STAB-06, TEST-01, TEST-02, TEST-06, TEST-07

**Success Criteria** (what must be TRUE):
  1. Running `burrow api GET /` against a server that streams 100 MB of data exits with a clear truncation error instead of exhausting memory.
  2. Running `burrow contracts sync` when Bunny returns 429 results in automatic backoff with jitter; a POST endpoint call that hits 500 surfaces the error immediately without retrying.
  3. Running `burrow auth login` in a headless environment (Docker, CI without a desktop session) prints an explicit stderr warning that credentials are stored in plaintext.
  4. Running `burrow doctor` in a GitHub Actions macOS runner uses `BUNNY_API_KEY` and never invokes the system Keychain.
  5. Running `burrow contracts sync` against a page whose HTML structure has changed prints a warning before any user-visible failure, rather than failing silently.

**Plans**: 8 plans (4 waves)
- [x] 01-00-PLAN.md — Wave 0: Test scaffolding + HTML fixtures (RED stubs for TEST-01/02/06/07)
- [x] 01-01-PLAN.md — Wave 1: BoundedRead + ErrTruncated in internal/httputil (STAB-01, TEST-01)
- [x] 01-02-PLAN.md — Wave 1: In-house token bucket + RateLimitedTransport + IsCI helper (STAB-02, STAB-06)
- [x] 01-03-PLAN.md — Wave 1: credentials IsCI + Diagnostics + SelectStoreWithDiagnostics CI gate (STAB-05/06, TEST-07)
- [x] 01-04-PLAN.md — Wave 2: RetryTransport (method-gated, full-jitter, Retry-After) + NewTransport composition (STAB-02/03, TEST-02)
- [x] 01-05-PLAN.md — Wave 2: golang.org/x/net/html walker + regex fallback + ShapeHash (STAB-04, TEST-06)
- [x] 01-06-PLAN.md — Wave 3: Callsite migration to BoundedRead + delete redundant retry loop + wire CheckShape (STAB-01/02/04)
- [x] 01-07-PLAN.md — Wave 3: appDeps.Diagnostics wireup; auth login + doctor warnings + CI notice (STAB-05/06)

**Risk**: Bunny rate-limit thresholds are LOW confidence (official docs 404'd). Conservative defaults (500ms base, 60s cap, 5 retries, full-jitter) must be validated empirically against real Bunny endpoints before this phase ships. Flag for contact with Bunny support if thresholds remain unverified.

---

### Phase 2: Contract Bundling + Key Scope

**Goal**: `burrow endpoints list` is useful immediately after install with no setup, and users receive clear guidance when their stored credential's scope doesn't match the target Bunny.net service.

**Depends on**: Phase 1 (bounded reads required for safe OpenAPI spec fetch; transport must exist before embedded contract tests exercise HTTP)

**Requirements**: CONT-01, CONT-02, CONT-03, CONT-04, CONT-05, CONT-06, CONT-07, TEST-05, TEST-09

**Success Criteria** (what must be TRUE):
  1. A fresh install with no prior setup — `burrow endpoints list` returns a non-empty list of Bunny.net endpoints covering PullZone, Storage Zone, Stream, Statistics, Purge, and DNS.
  2. Running `burrow endpoints call <storage-endpoint>` with an account API key prints a clear stderr warning identifying that a storage zone password is required, before sending the request.
  3. Running `burrow contracts sync` when a user has manually added an endpoint tagged `user_defined: true` leaves that endpoint untouched after sync completes.
  4. Running `burrow doctor` reports the active credential store, warns if it is the plaintext file backend, and confirms connectivity to each Bunny service base URL.
  5. Setting `BURROW_STREAM_BASE_URL` overrides the stream endpoint base URL without affecting requests to `api.bunny.net`.

**Plans**: 7 plans (4 waves)
- [x] 02-00-PLAN.md — Wave 0: Test scaffolding + JSON fixtures + stub data files (RED stubs for CONT-01..07/TEST-05/TEST-09)
- [x] 02-01-PLAN.md — Wave 1: Embedded bundled contract via //go:embed + maintainer regen pipeline (CONT-01, CONT-02, TEST-05)
- [x] 02-02-PLAN.md — Wave 1: Layered contract resolution chain + sync.Once notice (CONT-03)
- [x] 02-03-PLAN.md — Wave 1: Endpoint struct extension + Merge function + sync wired to Merge (CONT-04, TEST-09)
- [x] 02-04-PLAN.md — Wave 2: Key-scope mismatch warning + --ignore-scope flag + deprecated warning (CONT-05)
- [x] 02-05-PLAN.md — Wave 2: bunny.BaseURLFor + per-service env vars + endpoints call wiring (CONT-06)
- [x] 02-06-PLAN.md — Wave 3: doctor expansion (contract source + scope counts + concurrent connectivity probes + validation) (CONT-07)

**Risk**: Storage API OpenAPI spec URL was verified live during research (HTTP 200, 4 documented operations). storage_fallback.json kept as defense-in-depth in case the spec URL breaks during a future maintainer regen. Storage spec returning only 4 endpoints is the actual API surface — not a regen failure (RESEARCH.md Pitfall 9).

---

### Phase 3: Output Formatter + UX Polish

**Goal**: Every read command produces structured output that scripts and pipelines can depend on, and the CLI has a polished first-run experience.

**Depends on**: Phase 2 (formatter needs to know the data shapes that exist; table column design informed by contract endpoint structure)

**Requirements**: UX-01, UX-02, UX-03, UX-04, UX-05, UX-06, UX-07, TEST-03, TEST-04

**Success Criteria** (what must be TRUE):
  1. Piping `burrow endpoints list --output json` through `jq` works without error; stdout contains exactly one valid JSON document with no stray text.
  2. Running `burrow endpoints list --output yaml` produces valid YAML that parsers accept; `--output table` produces aligned human-readable columns; `--output tsv` produces tab-separated rows suitable for `awk`.
  3. Running `burrow version --json` emits a JSON object with `version`, `commit`, `date`, and `go_version` fields, usable in CI version-match assertions.
  4. Running `burrow api GET /pullzone --debug` prints request/response metadata to stderr with the `AccessKey` value replaced by `[REDACTED]`; stdout is unaffected.
  5. Setting `NO_COLOR=1` suppresses all ANSI escapes in human-readable output; `--output json|yaml|tsv` is always color-free regardless.
  6. Every command's `--help` output includes at least one concrete example invocation.

**Plans**: TBD

---

### Phase 4: Shell Completions

**Goal**: Users can tab-complete `burrow` subcommands, flags, and known endpoint paths in bash, zsh, fish, and PowerShell without any network activity.

**Depends on**: Phase 3 (CLI command tree finalized; `--output` and other new flags must exist before completions reference them)

**Requirements**: COMP-01, COMP-02, COMP-03, TEST-08

**Success Criteria** (what must be TRUE):
  1. Running `burrow completion bash` (and `zsh`, `fish`, `powershell`) prints a script that can be sourced or installed, enabling tab-completion of all top-level subcommands and common flags.
  2. Tab-completing `burrow endpoints call <TAB>` suggests endpoint paths read from the local contract file, with no network requests and no credential store access.
  3. Completion completes successfully in under 200ms on a system with networking blocked — verified by running the completion subcommand in a network-isolated context.

**Plans**: 3 plans (3 waves)
- [x] 04-00-PLAN.md — Wave 1: RED test scaffolding + offline contract fixture (COMP-01..03, TEST-08 stubs)
- [x] 04-01-PLAN.md — Wave 2: cli.Hidden field + 4 embedded shell templates + completionCommand + hidden __complete endpoints (COMP-01, COMP-02)
- [x] 04-02-PLAN.md — Wave 3: Linux-only unshare -rn offline-latency test + goreleaser smoke-test docs (COMP-03, TEST-08)

**Risk**: goreleaser's `generate_completions_from_executable: true` compatibility with burrow's hand-rolled (non-Cobra) completion subcommand needs a test run during this phase before committing to the Homebrew Casks config.

---

### Phase 5: OSS Hygiene + Release Infrastructure + CI/CD

**Goal**: burrow can be installed by anyone in one command, every release is reproducible and supply-chain-verifiable, and contributor onboarding is self-contained.

**Depends on**: Phase 4 (completion subcommand must exist for goreleaser's Homebrew integration; go.mod must be stable — all runtime deps added in Phases 1–3 — before goreleaser validates the build matrix)

**Requirements**: HYG-01, HYG-02, HYG-03, HYG-04, HYG-05, HYG-06, REL-01, REL-02, REL-03, REL-04, REL-05, REL-06, REL-07, REL-08, CICD-01, CICD-02, CICD-03, CICD-04, TEST-10

**Success Criteria** (what must be TRUE):
  1. `brew install sandwich/tap/burrow` installs a working binary on macOS and Linux; `yay -S burrow` works on Arch Linux; `scoop install burrow` works on Windows.
  2. Every GitHub release has a `checksums.txt` (SHA-256), a cosign bundle for verification, and a syft-generated SBOM alongside the binaries.
  3. A push to `main` triggers CI that runs tests (with `-race` on Linux), golangci-lint v2, and govulncheck; a failing run blocks merge.
  4. Pushing a `v*` tag triggers the goreleaser release workflow and the resulting binary reports a version string equal to the tag.
  5. The repository root contains `LICENSE`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, `CHANGELOG.md`, and GitHub issue/PR templates — a new contributor can open a PR without asking where anything is.

**Plans**: 11 plans (5 waves)
- [x] 05-00-PLAN.md — Wave 0: LICENSE (MIT) at repo root (HYG-01)
- [x] 05-01-PLAN.md — Wave 0: CONTRIBUTING.md + CODE_OF_CONDUCT.md + SECURITY.md (HYG-02..04, CICD-04 doc half)
- [ ] 05-02-PLAN.md — Wave 0: GitHub issue forms + PR template (HYG-05)
- [ ] 05-03-PLAN.md — Wave 0: CHANGELOG.md with hand-written [1.0.0] (HYG-06)
- [ ] 05-04-PLAN.md — Wave 0: README.md Install section update (HYG-01 surface)
- [ ] 05-05-PLAN.md — Wave 1: .golangci.yml v2 with 7 linters (CICD-01)
- [ ] 05-06-PLAN.md — Wave 1: tools.go (//go:build tools) + mango build-time dep (REL-07)
- [ ] 05-07-PLAN.md — Wave 2: .github/workflows/ci.yml matrix test+lint+vuln (CICD-01, CICD-02)
- [ ] 05-08-PLAN.md — Wave 2: cmd/burrow-manpages + Makefile manpages target (REL-07)
- [ ] 05-09-PLAN.md — Wave 3: .goreleaser.yaml (build+archive+checksum+sign+sbom+brews+aurs+scoops) (REL-01..07)
- [ ] 05-10-PLAN.md — Wave 4: .github/workflows/release.yml + TEST-10 version-drift assertion (REL-08, CICD-03, TEST-10)

**Requirements gate**: HYG-01 (LICENSE decision: MIT vs Apache-2.0) must be resolved before this phase begins. The Homebrew Casks `license:` field and goreleaser AUR/Scoop configs both require a committed LICENSE file.

**Risk**: mango's support for burrow's two-level subcommand hierarchy (`burrow contracts init`, `burrow endpoints list`) needs verification during implementation — top-level flag support is confirmed but nested subcommands are only MEDIUM confidence.

---

## Progress Table

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. HTTP Stability + Credential Hardening | 0/0 | Not started | - |
| 2. Contract Bundling + Key Scope | 0/0 | Not started | - |
| 3. Output Formatter + UX Polish | 0/0 | Not started | - |
| 4. Shell Completions | 0/3 | Not started | - |
| 5. OSS Hygiene + Release Infrastructure + CI/CD | 0/0 | Not started | - |

---

## Requirement Coverage

All 51 v1 requirements mapped. No orphaned requirements.

| Requirement | Phase |
|-------------|-------|
| STAB-01 | Phase 1 |
| STAB-02 | Phase 1 |
| STAB-03 | Phase 1 |
| STAB-04 | Phase 1 |
| STAB-05 | Phase 1 |
| STAB-06 | Phase 1 |
| CONT-01 | Phase 2 |
| CONT-02 | Phase 2 |
| CONT-03 | Phase 2 |
| CONT-04 | Phase 2 |
| CONT-05 | Phase 2 |
| CONT-06 | Phase 2 |
| CONT-07 | Phase 2 |
| UX-01 | Phase 3 |
| UX-02 | Phase 3 |
| UX-03 | Phase 3 |
| UX-04 | Phase 3 |
| UX-05 | Phase 3 |
| UX-06 | Phase 3 |
| UX-07 | Phase 3 |
| COMP-01 | Phase 4 |
| COMP-02 | Phase 4 |
| COMP-03 | Phase 4 |
| REL-01 | Phase 5 |
| REL-02 | Phase 5 |
| REL-03 | Phase 5 |
| REL-04 | Phase 5 |
| REL-05 | Phase 5 |
| REL-06 | Phase 5 |
| REL-07 | Phase 5 |
| REL-08 | Phase 5 |
| HYG-01 | Phase 5 |
| HYG-02 | Phase 5 |
| HYG-03 | Phase 5 |
| HYG-04 | Phase 5 |
| HYG-05 | Phase 5 |
| HYG-06 | Phase 5 |
| CICD-01 | Phase 5 |
| CICD-02 | Phase 5 |
| CICD-03 | Phase 5 |
| CICD-04 | Phase 5 |
| TEST-01 | Phase 1 |
| TEST-02 | Phase 1 |
| TEST-03 | Phase 3 |
| TEST-04 | Phase 3 |
| TEST-05 | Phase 2 |
| TEST-06 | Phase 1 |
| TEST-07 | Phase 1 |
| TEST-08 | Phase 4 |
| TEST-09 | Phase 2 |
| TEST-10 | Phase 5 |

---

*Roadmap created: 2026-05-03*
*Last updated: 2026-05-03 after initial creation*
