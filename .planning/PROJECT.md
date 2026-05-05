# burrow

## What This Is

`burrow` is a public, open-source command-line tool for the Bunny.net platform, written in Go. It gives developers and operators a fast, scriptable, well-distributed way to interact with the entire Bunny.net REST API — from generic ad-hoc calls to typed, contract-driven endpoint invocation — without writing curl/Postman boilerplate or leaking API keys into shell history.

## Core Value

**A trustworthy, scriptable Bunny.net CLI that anyone can install in one command and use safely in CI.** If the binary is hard to install, leaks credentials, hangs on bad responses, or returns ad-hoc text instead of structured output, the project has failed.

## Requirements

### Validated

<!-- Inferred from existing code (commit `9344bba` + codebase map). These are working today. -->

- ✓ Multi-platform secure credential storage (macOS Keychain, Linux secret-tool/pass, Windows DPAPI/Registry, file fallback) — existing
- ✓ `BURROW_CREDENTIAL_STORE` override + env-var-based non-interactive auth flow — existing
- ✓ Generic `burrow api METHOD PATH` HTTP caller with `--json | --file | --stdin` body input and `--pretty` output — existing
- ✓ Base URL resolution chain (flag → env → config → hardcoded default) — existing
- ✓ Contract data model with JSON persistence and atomic writes — existing
- ✓ `burrow endpoints list / resolve / call` against local contract with path-param interpolation and per-endpoint base-URL — existing
- ✓ `burrow contracts init / validate / sync / import-openapi` — existing
- ✓ `burrow scrape enqueue / sitemap / run` with persistent job queue and pluggable LLM-analyzer subprocess (`BURROW_LLM_ANALYZER`) — existing
- ✓ `burrow doctor` and `burrow doctor --check-auth` — existing
- ✓ `burrow config set --base-url` with `~/.config/burrow/config.json` persistence — existing
- ✓ Reference companion analyzer binary at `cmd/burrow-analyzer` (heuristic, no LLM) — existing
- ✓ Buildable via plain `go build`, `make build`, `make install`; `make test` / `make coverage` targets — existing
- ✓ Pure stdlib, zero external Go deps — existing

### Active

<!-- Hypotheses for the v1 milestone. Move to Validated when shipped. -->

**Stability — fix the four blocking concerns surfaced by the codebase map:**

- ✓ Cap and stream HTTP response reads everywhere (no more unbounded `io.ReadAll` against arbitrary servers) — Validated in Phase 1 (`internal/httputil.BoundedRead`)
- ✓ Replace brittle ReadMe-specific HTML regex extraction with a robust strategy — Validated in Phase 1 (`internal/readme` x/net/html walker + ShapeHash)
- ✓ Add per-host rate limiting and 429-aware retry/backoff to all outbound HTTP — Validated in Phase 1 (`httputil.NewTransport` stack)
- ✓ Expand the test suite to cover: network errors, malformed responses, oversized responses, missing-credential paths, and each credential-store backend's failure modes — Validated in Phase 1 (TEST-01/02/06/07 green)

**Public-OSS release surface:**

- ✓ Tagged GitHub releases with prebuilt binaries for linux/macOS/windows × amd64/arm64, with sha256 checksums + cosign keyless signatures + syft SPDX SBOMs — Validated in Phase 5 (`.goreleaser.yaml` + `.github/workflows/release.yml`; goreleaser v2 schema; supply-chain-verifiable end to end)
- ✓ Distribution via Homebrew tap, AUR, and Scoop bucket — Validated in Phase 5 (goreleaser `homebrew_casks` + `aurs` + `scoops` channels with completions and manpages)
- ✓ OSS hygiene: LICENSE, CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md, GitHub issue/PR templates, CHANGELOG (Keep a Changelog 1.1.0) — Validated in Phase 5 (HYG-01..06 + CICD-04 documented half closed)
- ✓ CI/CD via GitHub Actions: test + lint + vuln scan on push (matrix Go 1.21+1.22 × ubuntu/macos/windows), automated multi-platform release on `v*` tag with TEST-10 version-drift assertion — Validated in Phase 5 (`.github/workflows/ci.yml` + `release.yml`; CICD-01..03 closed; CICD-04 configuration half is maintainer admin step)

**UX polish for first-class CLI feel:**

- ✓ `--output json|yaml|table|tsv` across read commands — Validated in Phase 3 (Formatter interface + 4 emitters; stdlib-only with custom YAML)
- ✓ Shell completions for bash, zsh, fish, and PowerShell — Validated in Phase 4 (`burrow completion <shell>` + hidden `__complete endpoints` callback; offline-by-construction; <200ms in network-isolated test)
- ✓ Improved `--help` with concrete examples per command — Validated in Phase 3 (Examples field on cli.Command, populated for every command, grouped root help). Manpages deferred to Phase 5 (REL-07)

**Contract:**

- ✓ Bundle a curated `contracts/contract.json` covering the most-used Bunny.net endpoints — Validated in Phase 2 (202 endpoints embedded via `//go:embed`; 5 official OpenAPI source specs; PullZone, Storage Zone, Stream, Statistics, Purge, DNS coverage)
- ✓ `contracts sync` upgrades the bundled contract in place, preserving any user-added entries — Validated in Phase 2 (`Merge` function with `(method, path, base_url)` identity key; user_defined wins; deprecated marker for removed-upstream)

### Out of Scope

<!-- v1 boundaries. Reasons captured to prevent re-adding. -->

- Resource-aware subcommands à la `gh` (e.g. `burrow pullzone list`, `burrow stream upload`) — defer to a "Bunny power-tool" milestone after v1; v1 stays a contract-driven generic CLI
- Hosted docs site — README + in-CLI examples + manpages cover v1; a docs site is post-v1 if demand exists
- An actual LLM-backed analyzer implementation — v1 keeps the `BURROW_LLM_ANALYZER` extension point and ships only the heuristic reference; users bring their own LLM
- Mutating credentials via shell stdin without `--stdin` flag — explicitly avoided to prevent accidental leakage
- Telemetry / phone-home — never; the value prop includes scriptability without surveillance
- Breaking the zero-dependency constraint without strong justification — Go stdlib + small carefully-chosen deps only (e.g. for goreleaser config); runtime stays stdlib-only

## Context

- **Codebase state:** Working scaffold with one commit (`9344bba` + the docs commits added during this initialization). All major subsystems exist and appear to compile, but production-readiness gaps are real (see Active → Stability).
- **Existing artifacts:** Detailed codebase map already exists at `.planning/codebase/` (STACK, ARCHITECTURE, STRUCTURE, CONVENTIONS, TESTING, INTEGRATIONS, CONCERNS) — every planning phase should consult these.
- **Bunny.net ecosystem:** Bunny is a CDN / object storage / video / DNS provider with a documented but not always machine-readable REST API. They publish docs on docs.bunny.net (ReadMe-hosted); an official OpenAPI spec may or may not be available — `contracts sync` currently scrapes the docs site.
- **Author / owner:** GitHub `sandwich/burrow` (per README clone URL). Repo is public-intent.
- **Comparable tools:** `gh` (the GitHub CLI) for the UX bar; `awscli` for the contract-driven generic-call pattern; `bunnycdnpython` and similar wrappers exist but no high-quality cross-platform CLI as of this writing.
- **Rate limits:** Bunny's published rate limits should be confirmed during research; today the client has none and this is a real risk.

## Constraints

- **Tech stack:** Go 1.21+, standard library only at runtime (current invariant). Build/release tooling can use third-party tools (goreleaser, golangci-lint).
- **Cross-platform:** Must run on linux, macOS, and Windows. Conditional compilation already used for credential stores; preserve that pattern.
- **Security:** API keys must never appear on disk in plaintext when an OS-native store is available; never logged; never sent over plaintext HTTP.
- **No telemetry:** Zero phone-home behavior, ever.
- **Backwards compatibility:** Once v1 ships under a semver tag, breaking changes require a major-version bump.
- **Bus factor:** Single-maintainer project today. Architecture and docs must keep contributor onboarding cheap.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Public OSS v1 (vs personal tool / internal) | User wants a `gh`-style CLI for Bunny that doesn't yet exist; OSS distribution amplifies impact and forces a quality bar | — Pending |
| Maximal release infrastructure (binaries + package managers + CI/CD + OSS hygiene) | A CLI that's hard to install or has no changelog isn't credible as public OSS | — Pending |
| Bundle a curated contract (not "fix sync, ship empty") | `endpoints` becoming useful out-of-the-box is a major UX win and de-risks the brittle-scrape concern for first-time users | — Pending |
| All four mapped concerns block v1 | Memory exhaustion, sync brittleness, rate-limit-induced bans, and untested edges are each release-blockers for a public tool | — Pending |
| License: TBD (likely MIT or Apache-2.0) | Standard Go-ecosystem permissive licenses; revisit during requirements | — Pending |
| Output formats include json + yaml + table (TSV bonus) | Scriptability is core value; matches `gh`/`kubectl` user expectations | — Pending |
| Defer resource-aware subcommands (`burrow pullzone list` etc.) to post-v1 | v1 stability + distribution + contract polish is already a meaty milestone; resource subcommands compound on a stable base | — Pending |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd:transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd:complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-05-05 — Phase 5 (OSS Hygiene + Release Infrastructure + CI/CD) complete; v1.0.0 milestone mechanically complete pending maintainer external setup (homebrew-tap / AUR / scoop-bucket repos, branch protection, v1.0.0 tag push)*
