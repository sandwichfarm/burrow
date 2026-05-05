# Milestones

## v1.0.0 v1.0.0 Initial Release (Shipped: 2026-05-05)

**Phases completed:** 5 phases, 39 plans, 77 tasks

**Key accomplishments:**

- 3 tasks committed atomically; 14 files created; 42 test functions across 4 packages set the failing-test contract that Wave 1+2 must turn green.
- Drop-in `io.ReadAll` replacement caps HTTP response bodies at 100 MB (env-overridable), surfaces a typed `ErrTruncated` sentinel, and gives Wave-1 callsites the first line of defense against memory-exhaustion DoS.
- In-house token-bucket rate limiter (no golang.org/x/time/rate) with per-host RateLimitedTransport middleware, plus a 5-line IsCI helper — all stdlib, all behind injected clock/env seams.
- CI-gated SelectStore that auto-skips macOS Keychain when CI=true OR GITHUB_ACTIONS=true (STAB-06), plus a Diagnostics surface so auth/doctor commands can detect plaintext-fallback (STAB-05) — added without breaking the existing SelectStore signature.
- Method-gated http.RoundTripper retry middleware (GET/HEAD/OPTIONS on 429+5xx, full-jitter backoff, Retry-After honored) composed with the 01-02 rate limiter into a single NewTransport entry point — all stdlib, all behind injected clock/RNG seams.
- SSR extractor upgraded from string-search to golang.org/x/net/html tokenizer walker with regex fallback; SHA-256 shape-hash detector emits warning when Bunny SSR top-level key set diverges from baseline.
- All 9 io.ReadAll(resp.Body) callsites in internal/burrow/ migrated to httputil.BoundedRead, App.HTTP wired through NewTransport (rate-limited + retry-gated), redundant fetchURL retry loop deleted, and contracts sync emits a stderr Warning on Bunny SSR shape drift.
- Wires credentials.Diagnostics from 01-03 into the user-facing surfaces — auth login emits a contextual Warning when SelectStore auto-fell-back to plaintext, and doctor flags the file store as a security WARNING with a remediation hint plus a CI-mode notice recommending BUNNY_API_KEY.
- 14 new files (7 JSON fixtures, 4 new test files, 4 extended test files) plus a stub `data/contract.json` so `//go:embed` succeeds in 02-01; 36 RED test stubs across 8 files pin every Phase 2 public-symbol contract.
- 1. [Rule 1 - Bug] Source URLs from `import-openapi --file` were local paths, not canonical spec URLs
- 1. [Rule 1 - Bug] Type name conflict: existing `type Source struct` collided with planned `type Source string`
- `burrow endpoints call` now warns to stderr before dispatch when an endpoint's `key_scope` mismatches the inferred-account credential (storage/stream), and separately when an endpoint is marked `deprecated`; `--ignore-scope` suppresses only the scope warning.
- 02-contract-bundling-key-scope
- `burrow doctor` now reports contract source + per-scope endpoint counts + concurrent connectivity probes (HEAD /, 5s timeout, max 4 in flight, aggregate report) + contract validation + per-service env vars — all without regressing the Phase 1 output contract
- Five `contracts.Load` callsites in the user-facing read commands replaced with `contracts.Resolve`, so the bundled fallback (built in 02-01/02-02) is now reached on a fresh install. CONT-03 and CONT-05 fully satisfied at the user-visible surface.
- 12 RED test files + 5 golden fixtures + 2 placeholder source files pinning the test contract for UX-01..07/TEST-03/04, with gopkg.in/yaml.v3 as a TEST-ONLY dep that 03-01..03-08 will turn GREEN.
- Formatter interface + For factory + Tabler in internal/format, with encoding/json passthrough JSON formatter and RFC-4180-quoted TSV formatter; 13 RED tests turn GREEN.
- 1. [Rule 2 - Missing critical functionality] Added reflection-driven typed-Tabler-slice path
- 1. [Rule 1 - Bug] Replaced /dev/null assertion with os.Pipe() write end
- Privacy-preserving HTTP debug logger for `burrow --debug`: wraps any RoundTripper, masks AccessKey+Authorization+Cookie+api[-_]?key+secret+token+password, never reads response body, deterministic sorted output.
- CI-pipeline-friendly version subcommand with exact-shape JSON output: `burrow version` prints a human one-liner; `burrow version --json` emits `{version, commit, date, go_version}` with stdout purity guaranteed.
- Adds an `Examples []string` field to `cli.Command` rendered as an `Examples:` section in `--help`, regroups `burrow --help` subcommands under five area headings, and populates concrete examples on all 21 leaf commands.
- `--output json|yaml|table|tsv` wired across all 5 read commands plus `api` (json|yaml only); global `--debug` outermost-wraps App.HTTP.Transport with DebugTransport; `--no-color` plumbed to NewTable; DoctorReport populated and emitted via formatter; stdout-purity invariant locked by 8 dedicated tests; phase3_placeholders.go deleted (DoctorReport moved to doctor_cmd.go).
- 9 t.Skip RED stubs + 5-endpoint offline contract fixture pinning every CONTEXT-locked decision (D-01..D-08) so Wave 1 implementation is a mechanical RED → GREEN flip.
- Hidden cli field + 4 //go:embed completion templates + completion/`__complete endpoints` subcommands flipping all 9 Wave 0 RED stubs to GREEN — offline by construction, zero network, zero credential access, zero stderr noise.
- Linux-only `unshare -rn` end-to-end test asserting `burrow completion bash` and `burrow __complete endpoints` exit 0 in <200ms with networking blocked at the kernel boundary — closes COMP-03/TEST-08 and locks the offline guarantee against future regressions.
- MIT LICENSE at repo root with `Copyright (c) 2026 sandwich` — canonical SPDX text so goreleaser/Homebrew/AUR/Scoop parse `license = MIT` without manual override.
- Three repo-root governance documents (CONTRIBUTING, Contributor Covenant 2.1, Security Policy) with maintainer-email contact, Conventional-Commits convention, branch-protection documentation, and a 90-day coordinated disclosure timeline.
- Form-style GitHub issue templates (bug + feature) with blank-issue blocker, plus a PR template wiring CHANGELOG/gofmt/go vet/Conventional Commits/no-new-runtime-deps as merge-time checks.
- Keep a Changelog 1.1.0 file at repo root with [Unreleased] forward-section and a curated [1.0.0] entry crediting every Phase 1-5 user-visible deliverable.
- README.md now opens with `brew install sandwich/tap/burrow` plus AUR, Scoop, and signed GitHub Releases — source-build path preserved verbatim under a `### From source` sub-section.
- `.golangci.yml` v2 schema landed at repo root — 7 locked linters (errcheck/govet/ineffassign/staticcheck/unused + gofmt/goimports), default: none, module-aware goimports, no exotic rules.
- Created `tools.go` with `//go:build tools` constraint to track muesli/mango (manpage generator) as a direct build-time dep without leaking it into cmd/burrow's runtime import closure.
- GitHub Actions `ci.yml` with 6-cell test matrix (Go 1.21+1.22 × ubuntu/macos/windows), Linux-only golangci-lint v2.0, and Linux-only govulncheck — gates merges to `main` once branch protection is enabled.
- `make manpages` produces a deterministic man/man1/burrow.1 roff manpage from the burrow CLI command tree via a tiny `cmd/burrow-manpages` generator using muesli/mango + roff.
- Single `.goreleaser.yaml` file (188 lines) drives the entire v1 release pipeline: 6-binary cross-compile, archives with bundled docs/manpage, SHA-256 checksums, cosign keyless signatures, syft SBOMs, and three auto-managed package-manager channels (Homebrew tap, AUR, Scoop bucket).
- Tag-triggered cosign-keyless + syft-SBOM + goreleaser release pipeline with TEST-10 version-drift assertion blocking distribution channel pushes on mismatch.

---
