# Project Research Summary

**Project:** burrow
**Domain:** Public-OSS single-binary Go CLI for Bunny.net REST API
**Researched:** 2026-05-03
**Confidence:** MEDIUM-HIGH overall (build tooling HIGH; Bunny rate limits LOW)

## Executive Summary

burrow is a working Go CLI scaffold being hardened for its first public v1 release. The project already has all major subsystems in place — credential stores, generic API caller, contract model, endpoints command, scrape pipeline, and OpenAPI importer — but production readiness gaps are real and all four block v1: unbounded HTTP reads, brittle HTML extraction in `contracts sync`, no rate limiting, and inadequate test coverage. The recommended approach is to treat these as hard preconditions before any distribution or UX work begins, because shipping a CLI that silently OOMs, hangs on rate-limited responses, or fails to sync its own contract is a reputation problem that cannot be patched after the first Homebrew install.

The most significant research discovery is that Bunny.net published official OpenAPI specs in January 2026 (Core, Stream, Shield, Edge Scripting, Storage). This changes the contract sync story: `contracts import-openapi --url <spec-url>` can now bootstrap and maintain the bundled contract directly from official machine-readable specs, substantially replacing the brittle ReadMe HTML scrape path for documented endpoints. The scraping infrastructure retains value for endpoints not yet covered by specs, but it is no longer the primary sync mechanism. The bundled `internal/contracts/data/contract.json` should be authored from the OpenAPI specs, not from scraped HTML.

The second major design implication is Bunny's three-key authentication model — Account API Key, Storage Zone Password, and Stream Library Key — all using the same `AccessKey` header but scoped to different base URLs and service layers. The current single-credential model is a release blocker because users will hit silent 401s on storage and stream endpoints with no diagnostic. This must be addressed in the contract bundling phase via `key_scope` annotations and explicit `burrow doctor` messaging, even without a full multi-credential store (which is post-v1).

## Key Findings

### Recommended Stack

The runtime dependency constraint in PROJECT.md ("stdlib-only") should be relaxed to permit three justified exceptions: `golang.org/x/time/rate` (token bucket for rate limiting — Go team maintained, zero transitive deps), `golang.org/x/net/html` (HTML5 tokenizer for robust SSR props extraction — Go team maintained, the only correct HTML parsing path in Go), and `gopkg.in/yaml.v3` (YAML output format — de facto standard, BSD licensed, no transitive deps). All three are the minimal correct solutions to real requirements; hand-rolling any of them would introduce correctness risk. Build-time tools (goreleaser v2.15.4, golangci-lint v2.12.1, govulncheck v1.3.0, cosign) remain external to the binary.

For release infrastructure, GoReleaser v2 is the clear choice — it handles multi-arch cross-compilation, checksums, Homebrew Casks (not Formulas — deprecated in v2.10), AUR PKGBUILD, and Scoop manifests from a single config. The supply chain story is cosign keyless signing (GitHub OIDC via Sigstore) plus syft-generated SBOMs. golangci-lint v2 (config format changed; `version: "2"` required at top of config) runs 100+ analyzers in CI. Shell completions are hand-rolled (no Cobra) and integrated via goreleaser's `generate_completions_from_executable: true` in `homebrew_casks`.

**Core technologies:**
- `golang.org/x/time/rate`: per-host token bucket rate limiter — only correct zero-dep approach; Go team maintained
- `golang.org/x/net/html`: HTML5 tokenizer for SSR props extraction — replaces brittle string-index approach; Go team maintained
- `gopkg.in/yaml.v3`: YAML output formatter — stdlib has no YAML encoder; this is the ecosystem standard
- goreleaser v2.15.4: release pipeline — multi-arch binaries + Homebrew/AUR/Scoop + checksums + SBOM from one config
- golangci-lint v2.12.1 + govulncheck v1.3.0: CI quality gates — parallel static analysis + stdlib CVE detection
- cosign (keyless): supply chain signing — GitHub OIDC ties signatures to CI identity without key management overhead

### Expected Features

The feature set is well-defined by existing PROJECT.md active requirements. Research confirmed the priority order and surfaced three new must-haves not in the original scope: `--debug` flag with redacted request logging, `NO_COLOR` env var support, and `burrow version --json`. Community Bunny.net CLI tools (bunny-sync, own3d/bunny-cli, dkfn/bunnycdn-cli) are all narrow, single-API, or unmaintained — burrow's multi-API contract model is a genuine differentiator with no current competition.

**Must have (table stakes):**
- Bounded HTTP reads + 429-aware retry with full-jitter backoff — scripts fail silently without this
- `--output json|table|tsv` on all read commands — scriptability is the core value prop
- Multi-platform goreleaser release (linux/macOS/windows x amd64/arm64) with checksums
- Homebrew tap (goreleaser generates automatically)
- `burrow completion bash|zsh|fish` — offline-only, reads local contract, no network
- OSS hygiene: LICENSE (decide MIT vs Apache-2.0), CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md (before first tag)
- GitHub issue/PR templates + CHANGELOG + GHA CI (test + lint + vuln) + GHA release workflow
- Bundled `internal/contracts/data/contract.json` covering Core, Storage, Stream, Statistics, Purge, DNS (sourced from OpenAPI specs)
- `contracts sync` using x/net/html tokenizer — robust SSR props extraction with shape-change warning
- Improved `--help` with examples + `burrow version --json` + `--debug` (redacted) + `NO_COLOR`
- `burrow doctor` expanded: connectivity, credential backend warning (file-store = security warning), contract validity

**Should have (competitive):**
- Contract-driven shell completion (endpoint path suggestions from local contract — no network)
- `--output yaml` — requested by Kubernetes/toolchain users; lower priority than json/table/tsv
- Manpages via muesli/mango (build-time only, ships in goreleaser archives)
- AUR + Scoop distribution targets (goreleaser supports both; validate after Homebrew)
- `key_scope` annotation in bundled contract endpoints to distinguish account/storage/stream keys

**Defer (v2+):**
- Resource-aware subcommands (`burrow pullzone list`, `burrow stream upload`)
- TUS resumable video upload — large protocol implementation
- Log tail / streaming — operational complexity
- Storage zone sync — competes with rclone+S3-compat; point users at rclone

### Architecture Approach

The existing package structure is sound and requires no new binaries or tree restructuring — only new files in existing packages or new packages within `internal/`. The four v1 changes map cleanly to layers: `internal/httputil/` (bounded reads helper used by all HTTP call sites), `internal/bunny/transport.go` (rate-limited RoundTripper wrapping the shared `appDeps.HTTP` client), `internal/format/` (output formatter interface wired into command handlers), and `internal/contracts/embedded.go` + `internal/contracts/data/contract.json` (go:embed bundled contract with layered resolution: disk → bundled). HTML extraction upgrades live in the existing `internal/readme/ssr.go` and a new `internal/scrape/htmlparse.go`.

**Major components:**
1. `internal/httputil/limit.go` — `ReadLimited(r, maxBytes)` replaces all `io.ReadAll` call sites; `io.LimitReader` (not `http.MaxBytesReader`) is correct for client response bodies
2. `internal/bunny/transport.go` — `RateLimitedTransport` wrapping `http.DefaultTransport`; per-host `rate.Limiter`; Retry-After header parsing; full-jitter exponential backoff on 5xx; idempotent-only retry gate (GET/HEAD/OPTIONS only)
3. `internal/format/format.go` — `Formatter` interface with JSON/YAML/table/TSV implementations; constructed in command handler from `--output` flag; command handlers never call `json.Marshal` directly
4. `internal/contracts/embedded.go` — `LoadBundled()` via go:embed; resolution order: disk → bundled (with stderr notice); `contracts sync` merges (never replaces) to preserve user-added entries
5. `internal/readme/ssr.go` (upgraded) + `internal/scrape/htmlparse.go` (new) — two-tier HTML extraction: x/net/html tokenizer for SSR props (Tier 1), regex fallback (Tier 2), DOM-walk fallback (Tier 3); shape-change hash detection emits warning before blocking
6. `.goreleaser.yaml` + `.github/workflows/` — release artifact pipeline; must come after all runtime deps are stable in go.mod

**Build order (required sequence):**
`internal/httputil` → `internal/bunny/transport.go` → `internal/format/` + `internal/readme/ssr.go` (parallel) → `internal/contracts/embedded.go` + contract JSON content → `.goreleaser.yaml` + GHA workflows

### Critical Pitfalls

1. **Bunny three-key confusion** — Account, Storage Zone, and Stream Library keys all use `AccessKey` header but are not interchangeable. Current single-credential model causes silent 401s on storage/stream endpoints. Mitigation: `key_scope` field in bundled contract; `burrow doctor --check-auth` distinguishes key types; stderr warning at `endpoints call` time when key scope does not match target host.

2. **Retry on non-idempotent verbs** — Retry logic must gate on HTTP method: GET/HEAD/OPTIONS retry on 5xx/429; POST/DELETE/PATCH never auto-retry (duplicate resource creation, double-deletion). The existing `shouldRetryFetch` in `contracts_cmd.go` is GET-only but the pattern will be generalized — the gate must be explicit in the new transport.

3. **429 without Retry-After / retry storm** — Fixed or naive exponential backoff without full jitter causes thundering herd in CI matrix runs. Must implement full-jitter backoff; parse `Retry-After` as both integer seconds and HTTP-date. Bunny's rate limit doc pages 404'd — thresholds are unverified (LOW confidence, flag for empirical testing).

4. **Credential store silent file fallback** — On headless Linux (CI, Docker), secret-tool fails silently and credential falls back to plaintext `credentials.json` with no user warning. Emit explicit stderr warning when file store is auto-selected (not forced via env var); `burrow doctor` flags file-store as security concern.

5. **Contract clobber on sync** — `contracts sync` must merge, not replace. User-added entries tagged `"user_defined": true` must survive sync. The embedded contract is a bootstrap seed only — never auto-synced at runtime.

6. **JSON output purity** — In `--output json` mode, stdout must contain ONLY the JSON document. Any `fmt.Println` or progress message corrupts downstream `jq` pipelines. Enforce via CI test: pipe every read command through `json.Valid()`.

7. **macOS Keychain blocking in CI** — macOS GitHub Actions runners cannot unlock Keychain non-interactively. Detect `CI=true` or `GITHUB_ACTIONS=true` and skip Keychain; document `BUNNY_API_KEY` as the correct CI auth pattern.

## Implications for Roadmap

Research establishes a clear dependency graph that drives phase ordering. The ARCHITECTURE.md build order is the primary sequencing constraint: httputil must land before transport (bounded reads are needed before retry logic is safe), both must land before format and html (which can be parallel), and goreleaser must be last (validates against stable go.mod). Contract content curation (OpenAPI import) can happen in parallel with stability work but must complete before the release phase that embeds it.

### Phase 1: HTTP Stability Foundation

**Rationale:** All four Active stability concerns from PROJECT.md must be fixed before anything new is added or distributed. Memory exhaustion and rate-limit bans are each capable of embarrassing a public release. This is also the minimal surface to expand tests against.
**Delivers:** `internal/httputil/limit.go` replacing all `io.ReadAll` call sites; `internal/bunny/transport.go` with `RateLimitedTransport` (per-host rate limiting, idempotent-only retry, full-jitter backoff, Retry-After parsing); `internal/readme/ssr.go` upgraded to x/net/html tokenizer with shape-change detection; `internal/scrape/htmlparse.go` DOM-walk fallback; go.mod gains `x/time/rate` and `x/net/html`; credential store file-fallback warning; macOS Keychain CI guard.
**Addresses:** Bounded HTTP reads, 429-aware retry, sync brittleness, credential store silent fallback
**Avoids:** Pitfalls 2 (non-idempotent retry), 3 (retry storm), 4 (silent plaintext credential), 5 (macOS Keychain CI block)
**Research flag:** LOW confidence on Bunny rate-limit thresholds and Retry-After header behavior — implement conservative defaults (500ms base, 60s cap) and flag for empirical testing against real Bunny endpoints before this phase ships.

### Phase 2: Contract Bundling + Key Scope

**Rationale:** The bundled contract is the primary v1 value delivery for `endpoints list` being useful out of the box. Depends on Phase 1 (bounded reads needed for safe OpenAPI fetch). The three-key design issue must be addressed here via `key_scope` annotations — it cannot be retrofitted after users have already been confused.
**Delivers:** `internal/contracts/data/contract.json` authored from Bunny OpenAPI specs (Core, Stream, Shield, Storage) covering PullZone, StorageZone, Stream, Statistics, Purge, DNS; `internal/contracts/embedded.go` with `LoadBundled()` and layered resolution (disk → bundled with stderr notice); merge semantics for `contracts sync` (never replace, preserve `user_defined: true` entries); `key_scope` field in contract endpoints; `burrow doctor` expanded checks; per-service base URL env vars (`BURROW_STREAM_BASE_URL`, `BURROW_STORAGE_BASE_URL`).
**Addresses:** Bundled contract, doctor expanded checks, contracts sync merge semantics
**Avoids:** Pitfalls 1 (three-key confusion), 10 (contract clobber on sync), 13 (Stream base URL confusion)
**Research flag:** OpenAPI spec URLs confirmed at MEDIUM confidence — verify each URL resolves and contains expected endpoint surface before importing. Storage API spec URL needs verification (listed as relative path in STACK.md).

### Phase 3: Output Formatter + UX Polish

**Rationale:** The output formatter abstraction must be implemented once and wired into all commands before the release phase, because retrofitting `--output` onto individual commands after goreleaser is wired creates rework. This phase also completes the remaining UX table-stakes items.
**Delivers:** `internal/format/format.go` with JSON/YAML/table/TSV `Formatter` interface; `--output json|table|tsv|yaml` on `endpoints list`, `contracts show`, and `api`; `burrow version --json`; `--debug` flag with redacted `AccessKey` header; `NO_COLOR` env var + `--no-color` flag; improved `--help` with concrete examples per command; go.mod gains `gopkg.in/yaml.v3`.
**Addresses:** Output formatter, `version --json`, `--debug`, `NO_COLOR`, improved help
**Avoids:** Pitfall 9 (JSON/stderr mixing — enforce stdout purity contract in this phase; add CI validation)
**Research flag:** Standard patterns apply here; no additional research needed.

### Phase 4: Shell Completions

**Rationale:** Completions depend on Phase 3 (CLI framework stable, command set finalized) and Phase 2 (contract-aware path completion reads bundled contract). goreleaser's `generate_completions_from_executable: true` requires the completion subcommands to exist before the release config is finalized.
**Delivers:** Hand-rolled `burrow completion bash|zsh|fish|powershell` subcommand; static scripts for top-level commands and common flags; contract-aware endpoint path completion (reads local contract file only — no network, no credential resolution); offline-only guard verified via `unshare -n` test.
**Addresses:** Shell completions
**Avoids:** Pitfall 8 (completions hitting network or credential store — strict offline-only rule with benchmark test < 200ms)
**Research flag:** Verify `generate_completions_from_executable: true` works with non-Cobra binary convention during this phase (open gap in STACK.md).

### Phase 5: OSS Hygiene + Release Infrastructure

**Rationale:** goreleaser config is the final integration step — it must come after go.mod is stable (all three runtime deps added in Phases 1-3), completions subcommand exists (Phase 4), and OSS files are present (LICENSE is required by Homebrew formula generation). This phase must complete before any public tag.
**Delivers:** LICENSE; CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md (with GitHub private advisory enabled); issue/PR templates + CHANGELOG; `ci.yml` (test + golangci-lint v2 + govulncheck); `release.yml` (goreleaser on `v*` tag); `.goreleaser.yaml` (linux/macOS/windows x amd64/arm64, checksums.txt, cosign keyless signing, syft SBOM, Homebrew Casks tap, AUR PKGBUILD, Scoop manifest); `dist/` in `.gitignore`; manpages via muesli/mango (build-time, ships in archives).
**Addresses:** Multi-platform release, Homebrew tap, AUR, Scoop, OSS hygiene, CI/CD
**Avoids:** Pitfalls 6 (version drift — CI asserts `./burrow --version` == git tag), 7 (missing checksums), 11 (missing SECURITY.md), 12 (license omission)
**Research flag:** Standard goreleaser v2 patterns; mango nested subcommand support needs implementation-phase verification.

### Phase 6: Expanded Test Suite

**Rationale:** Test coverage develops incrementally alongside each prior phase (preferred), but a dedicated cleanup phase ensures nothing shipped under time pressure bypasses coverage requirements. This phase also runs the full "Looks Done But Isn't" checklist from PITFALLS.md.
**Delivers:** httputil truncation tests; transport rate-limiter tests (mock RoundTripper: 429+Retry-After, 5xx backoff, per-host isolation); formatter tests (JSON stdout purity via CI pipe test); embedded contract non-empty guard test; SSR parser fixture tests; credential store failure-mode table tests; completion offline test; contract merge/user-defined survival test; release version-match assertion in CI.
**Addresses:** Test suite expansion (PROJECT.md Active), verification of all pitfall mitigations
**Avoids:** All pitfalls — this phase verifies mitigations from prior phases

### Phase Ordering Rationale

- Phase 1 before everything: memory exhaustion and retry storms can affect any HTTP call; no new HTTP work is safe before bounded reads and rate limiting exist.
- Phase 2 before Phase 3: the formatter needs to know what data shapes exist; contract content informs table column design.
- Phase 3 before Phase 4: completions reference the finalized command tree; the formatter must be stable before completions expose `--output` in hints.
- Phase 4 before Phase 5: goreleaser's `generate_completions_from_executable` requires the completion subcommand to exist.
- Phase 5 last: validates the full build including all deps, all artifacts, all package manager targets.
- Phase 6 overlaps all: test-first preferred per phase, but the dedicated phase ensures completeness.

### Research Flags

Phases needing empirical validation during implementation:
- **Phase 1:** Bunny rate-limit thresholds and Retry-After header presence/format are unverified (official docs 404'd). Implement conservative defaults; validate against real Bunny endpoints with a test account before shipping. This is the single highest-uncertainty item in the entire roadmap.
- **Phase 2:** OpenAPI spec URL for Storage API listed as a relative path — verify it resolves before building the import pipeline around it.
- **Phase 4:** goreleaser `generate_completions_from_executable` compatibility with non-Cobra CLIs needs a test run before committing to the Homebrew Casks config.
- **Phase 5:** mango's support for nested subcommands beyond top-level flags needs verification during implementation.

Phases with well-documented standard patterns (skip research-phase):
- **Phase 3:** Output formatting patterns (JSON/table/TSV) are thoroughly documented across comparable CLIs with no Bunny-specific complexity.
- **Phase 6:** stdlib test patterns (httptest, table-driven, t.TempDir) are established and already partially used in the codebase.

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH (build tooling) / LOW (Bunny rate limits) | goreleaser, golangci-lint, govulncheck, cosign versions all verified from official sources; Bunny rate-limit docs 404'd; no Retry-After header behavior confirmed |
| Features | HIGH | gh, hcloud, doctl, az, awscli patterns all directly verified; Bunny multi-key complexity verified from support docs; community tool landscape directly inspected |
| Architecture | HIGH | Existing codebase read directly; Go stdlib APIs confirmed from pkg.go.dev; goreleaser artifact config confirmed from official docs |
| Pitfalls | MEDIUM-HIGH | Bunny three-key issue confirmed; credential store silent fallback confirmed (libsecret bug); goreleaser pitfalls confirmed; Bunny 429 retry storm risk confirmed from community reports but official behavior unverified |

**Overall confidence:** MEDIUM-HIGH

### Gaps to Address

- **Bunny rate-limit thresholds (LOW confidence):** The `docs.bunny.net/reference/api-limits` page 404'd. No official req/sec or req/min numbers obtainable. No confirmed Retry-After header presence or format. Implement conservative 429-triggered full-jitter backoff (500ms base, 60s cap, 5 retries); flag for Bunny support contact or community verification before Phase 1 ships.
- **Storage API OpenAPI spec URL:** Listed in STACK.md as a relative path — verify it resolves to a valid spec before Phase 2 contract import begins.
- **goreleaser `generate_completions_from_executable`:** Feature announced for cobra-based CLIs; compatibility with burrow's hand-rolled completion subcommand needs a test run in Phase 4.
- **mango nested subcommand support:** burrow has two-level subcommands. mango top-level flag support confirmed; nested support needs Phase 5 implementation-phase verification.
- **License decision (MIT vs Apache-2.0):** Must be decided in requirements before Phase 5 — Homebrew formula generation requires a license string.

## Sources

### Primary (HIGH confidence)
- `github.com/goreleaser/goreleaser/releases` — v2.15.4 version, Homebrew Casks vs Formulas deprecation, AUR/Scoop config
- `github.com/golangci/golangci-lint/releases` — v2.12.1, v2 config format changes
- `pkg.go.dev/golang.org/x/vuln/cmd/govulncheck` — v1.3.0
- `pkg.go.dev/golang.org/x/time/rate` — v0.15.0, Go team maintained, zero external deps
- `pkg.go.dev/golang.org/x/net/html` — HTML5 tokenizer, Go team maintained
- `pkg.go.dev/embed` — go:embed stable since Go 1.16
- Existing codebase `/home/sandwich/Develop/burrow/internal/` — read directly
- `no-color.org` — NO_COLOR env var standard
- `learn.microsoft.com/en-us/cli/azure/format-output-azure-cli` — json/yaml/table/tsv/none full reference
- `bugs.launchpad.net/ubuntu/+source/libsecret/+bug/1420914` — confirmed libsecret headless Linux failure

### Secondary (MEDIUM confidence)
- `docs.bunny.net/openapi` — official OpenAPI spec URLs (fetched successfully; paths extracted)
- `docs.bunny.net/reference/bunnynet-api-overview` — AccessKey auth header confirmed
- `docs.bunny.net/docs/cdn-logging-api` — Logging API format, 3-day retention, query params
- `github.com/muesli/mango/blob/main/README.md` — stdlib flag support via mflag confirmed
- `github.com/goreleaser/example-supply-chain` — cosign + SBOM + attestation pattern
- Community Bunny CLI tools (bunny-sync, own3d/bunny-cli, dkfn/bunnycdn-cli) — directly inspected
- `jhanley.com/blog/bunny-net-account-and-api-keys/` — Bunny three key types confirmed

### Tertiary (LOW confidence — needs validation)
- `docs.bunny.net/reference/api-limits` — 404'd during research; rate-limit thresholds unverified
- `docs.bunny.net/reference/edge-storage-api-limits` — 404'd; 100 concurrent connections/IP from community sources only
- Bunny Retry-After header behavior — not confirmed from official docs; inferred from 429 response pattern

---
*Research completed: 2026-05-03*
*Ready for roadmap: yes*
