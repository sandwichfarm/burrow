# Feature Research

**Domain:** Public OSS Go CLI for a CDN/object-storage/video platform API (Bunny.net)
**Researched:** 2026-05-03
**Confidence:** HIGH (core UX patterns), MEDIUM (Bunny-specific limits), LOW (undocumented rate-limit headers)

---

## Context: What Already Exists in burrow

The following capabilities are **already shipped** and must NOT be re-planned:

| Capability | Where |
|-----------|-------|
| `burrow auth login/logout/status` with multi-platform secure credential store | `internal/credentials/`, `commands.go` |
| `BUNNY_API_KEY` env-var fallback for CI | `credentials.go` → `ResolveAPIKey()` |
| `BURROW_CREDENTIAL_STORE` override | `select.go` |
| `burrow api METHOD PATH` generic HTTP caller, `--json/--file/--stdin` body, `--pretty` | `api_cmd.go` |
| Base URL resolution: flag → env → config → default | `app.go` |
| `burrow config set --base-url` | `config_cmd.go` |
| `burrow contracts init/validate/sync/import-openapi` | `contracts_cmd.go` |
| `burrow endpoints list/resolve/call` with path-param interpolation | `endpoints_cmd.go` |
| `burrow scrape enqueue/sitemap/run` + pluggable `BURROW_LLM_ANALYZER` | `scrape_cmd.go` |
| `burrow doctor` + `burrow doctor --check-auth` | `doctor_cmd.go` |
| Buildable via `go build`, `make build/test/coverage/install` | `Makefile` |
| Pure stdlib, zero external Go runtime deps | `go.mod` |

---

## Feature Landscape

### Table Stakes — Users Expect These

Missing any of these makes a v1 CLI feel unfinished compared to `gh`, `doctl`, `hcloud`, `awscli`.

| Feature | Why Expected | Complexity | Existing Hook | Notes |
|---------|--------------|------------|---------------|-------|
| `--output json\|table\|tsv` on all read commands | Every comparable tool does this — `az` supports json/yaml/table/tsv/none, `gh` does `--json`+`--jq`+`--template`, `awscli` does `--output json\|table\|text`. Without it stdout is not reliably pipeable. | M | `api_cmd.go` emits raw/pretty JSON today; no table/tsv renderer exists | Must be uniform across `endpoints list`, `api`, `contracts list`, future resource commands. TSV enables `cut`/`awk` pipelines. |
| `--no-color` flag + `NO_COLOR` env var | No-color.org standard; respected by all modern CLIs (`gh`, `hcloud`, wrangler). CI runners and terminal multiplexers break on ANSI codes. | S | No color emitted today (stdout is plain); flag still needed for future rich output | Low cost now, painful to retrofit later. Honor `NO_COLOR` env per no-color.org spec. |
| `burrow version` / `burrow version --json` | Every OSS CLI ships version info for bug reports and CI pinning. `gh version` prints version+commit+date. `hcloud version` prints version. JSON variant enables programmatic version checks. | S | ldflags inject `version`, `commit`, `date` into `main.go` BuildInfo today | Add top-level `version` command that prints `version/commit/date`; `--json` outputs `{"version":"x","commit":"y","date":"z"}`. |
| 429 / rate-limit aware retry with backoff | Bunny.net imposes per-server storage limits (100 concurrent connections/IP, 50 concurrent uploads/storage zone). API returns 429 on overload. `awscli` retries with exponential backoff; `gh` surfaces rate-limit headers. Hitting 429 without retry causes scripts to silently fail. | M | No retry logic exists today — flagged as Active stability concern | Implement per-host retry with exponential backoff + jitter, capped retries, respect `Retry-After` if present. Print "rate limited, retrying in Xs..." to stderr. |
| Streaming / bounded HTTP response reads | Without this the CLI has memory-exhaustion risk against arbitrary servers. This is a stability requirement users assume is met. | M | `io.ReadAll` used today — flagged as Active stability concern | Cap response reads, stream large responses to stdout/file. Already in the Active milestone scope. |
| Tagged GitHub releases with multi-platform binaries + checksums | Users assume `curl | sh` or direct download works for linux/mac/win × amd64/arm64. Without this the tool feels experimental. `gh`, `hcloud`, `flyctl` all do goreleaser-style releases. | M | Build system exists (`Makefile` with ldflags); no goreleaser config yet | goreleaser config with GOARCH matrix + `sha256sum`; publish checksums file. |
| Homebrew tap install | macOS users default to `brew install`. `gh`, `doctl`, `hcloud` all have Homebrew formulas/taps. Without this macOS adoption is blocked. | S | No Homebrew tap exists | goreleaser generates tap formula automatically. Separate tap repo (`homebrew-burrow`). |
| Shell completions (bash, zsh, fish) | CLI users expect tab-completion, especially for subcommand trees and flag names. `gh`, `hcloud`, and `wrangler` all ship completions. | M | No completion generation exists | Add `burrow completion bash\|zsh\|fish` subcommand; goreleaser can include completion files in archives and homebrew formula. |
| OSS hygiene files | GitHub penalizes repos without LICENSE, CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md. Contributors won't submit PRs without CONTRIBUTING.md. Security researchers need SECURITY.md. | S | None exist (first commit only has code) | Boilerplate files; Apache-2.0 or MIT (decide in requirements). |
| GitHub issue/PR templates + CHANGELOG | Polished OSS repos use Keep a Changelog format. `gh` and `hcloud` both maintain CHANGELOGs. Users check changelogs before upgrading. | S | None exist | `.github/ISSUE_TEMPLATE/`, `.github/PULL_REQUEST_TEMPLATE.md`, `CHANGELOG.md` starting at v1.0.0. |
| CI/CD: test + lint + vuln scan on push, release on tag | Users trust tools that have visible green CI. `gh`, `flyctl`, `hcloud` all have GHA workflows. GoReleaser natively integrates with GHA. | M | No `.github/workflows/` exists | GHA: `test.yml` (go test + golangci-lint + govulncheck) + `release.yml` (goreleaser on tag push). |
| Bundled contract covering core Bunny.net endpoints | Without a bundled contract, `burrow endpoints list` returns nothing out of the box. The contract-driven model only delivers value when the contract has useful content. | M | Contract model exists; no bundled JSON yet | Embed `contracts/contract.json` covering PullZone, StorageZone, Stream, Statistics, Purge, Logging, DNS. Use `go:embed`. |
| Improved `--help` with concrete examples | Tools like `gh` and `hcloud` show usage examples in `--help`. New users bounce off tools with no examples. | S | Help text exists but is minimal (Summary field only) | Add `Examples` or `Long` field to cli.Command; show 2-3 real invocations per subcommand. |
| `--debug` flag / request logging (redacted) | Power users and bug reporters need to see what HTTP requests are being sent. `gh --verbose` prints HTTP traffic. `awscli --debug` does same. Must redact `AccessKey` header value. | S | No debug mode exists | Flag sets `a.Debug=true`; HTTP client wrapper prints `> METHOD URL\n< STATUS` to stderr; replaces AccessKey value with `[REDACTED]`. |
| `burrow doctor` expanded checks | Already exists but should cover: connectivity to `api.bunny.net`, credential store backend selection, contract file validity, binary version. This is table stakes for a tool that asks users to set up credentials. | S | `doctor_cmd.go` exists with auth check | Add connectivity check (GET `/country`), contract-exists check, storage-zone base URL reachability if configured. |

### Differentiators — Competitive Advantage

These would make burrow genuinely better than existing community tools (bunnycdnpython, bunny-sync, own3d/bunny-cli, dkfn/bunnycdn-cli) which are all narrow, language-specific, or unmaintained.

| Feature | Value Proposition | Complexity | Existing Hook | Notes |
|---------|-------------------|------------|---------------|-------|
| Contract-driven `endpoints` with path param completion | No other Bunny.net tool exposes a contract model. Users can add/customize endpoints without editing Go code. The `endpoints call` workflow is genuinely novel. | M | `endpoints_cmd.go`, contracts model fully exists | Shell completion can read the local contract at completion time and suggest known paths — unique to burrow. |
| Bundled contract with multi-API coverage (Core + Storage + Stream + Logging) | Competitors cover one API at a time (bunny-sync = Storage only, own3d/bunny-cli = Storage deploy only). burrow is the only tool covering the whole platform. | M | Contract model + openapi importer exists | Curate contract from OpenAPI + manual additions; this is the v1 differentiator claim. |
| `burrow api` generic caller with stdin/file body | Community tools are narrow wrappers. `burrow api` lets power users call any undocumented endpoint without writing curl. Similar to `gh api`. | — | Already ships | Just needs to survive stability hardening (bounded reads, retry). |
| Per-host rate-limit UX | No community Bunny.net tool handles 429 gracefully. Showing "rate limited, retrying in 3s (attempt 2/5)..." to stderr while continuing is a meaningful DX improvement over silent failure. | M | No retry logic today | Pairs with table-stakes retry requirement; the UX (visible countdown) is the differentiator. |
| `contracts sync` preserving user customizations | Other tools don't have an upgrade path that preserves local edits. `UpsertEndpoints()` already does this. | — | Already ships | Needs the scrape brittleness fix to be reliable (Active concern). |
| `--output tsv` for pipe-friendly scripting | Azure CLI proves TSV is the most pipeline-friendly format (`cut`, `awk`, `xargs`). Most CDN CLIs output human text only. | S | No output formatter exists | Pair with table output; adds minimal code once the formatter abstraction exists. |

### Anti-Features — Deliberately NOT Building for v1

Per `PROJECT.md → Out of Scope`. Captured here so roadmap doesn't re-add them.

| Anti-Feature | Why Requested | Why Not v1 | What to Do Instead |
|-------------|---------------|------------|-------------------|
| Resource-aware subcommands (`burrow pullzone list`, `burrow stream upload`) | Looks like `gh`, `doctl`, `hcloud` — familiar patterns | Compounds on a stable base we don't yet have; locks in API surface before stability hardening; each resource is a separate milestone | Use `burrow endpoints call` with bundled contract. Post-v1 milestone. |
| TUS resumable video uploads (stream) | Power feature; bunny.net supports TUS for video ingest; no CLI tool implements it | Large protocol implementation (chunked state machine, checkpoint resumption), zero-dep constraint pressure; needs stable HTTP layer first | `burrow api` + raw endpoints can call upload endpoint; TUS is post-v1. |
| Log tail / streaming from logging.bunnycdn.com | Useful for ops; logs are available via API (pipe-separated, 3-day retention, gzip) | Requires polling loop or syslog forwarding — operational complexity not suited for v1 | `burrow api GET` against logging API works for one-shot downloads; streaming is post-v1. |
| Storage Zone sync (rsync-style) | bunny-sync, bunny-transfer, lftp all exist for this; users ask for it constantly | File tree diffing + parallel upload + retry state is a large feature; competes with rclone + S3 compat; bunny.net now has S3 compat mode | Point users at rclone with S3-compat or bunny-transfer; defer to post-v1. |
| Hosted docs site | Makes the project look serious | README + in-CLI `--help` + manpages covers v1; docs site is a maintenance burden for a single-maintainer project | Invest in `--help` examples and manpages instead. |
| Telemetry / phone-home | Common in CLIs (wrangler, flyctl have opt-in telemetry) | Explicitly violates burrow's value prop ("scriptable without surveillance"); would undermine trust | Never. |
| Interactive prompts / wizard mode | Onboarding friendliness | `burrow auth login` already prompts for key when not provided — that's enough interactivity for v1 | Keep the single existing prompt; don't add wizards. |
| LLM-backed analyzer (real implementation) | The extension point exists and is useful | External dependency, API keys, cost; out of scope per PROJECT.md | Keep `BURROW_LLM_ANALYZER` extension point; users bring their own. |

---

## Bunny-Specific Feature Notes

### API Key Complexity — Must Communicate Clearly

Bunny.net uses three distinct key types that go to different hosts:

| Key Type | Used For | Header | Base URL |
|----------|----------|--------|----------|
| Account API Key | Core API (pull zones, stats, purge, DNS, billing) | `AccessKey` | `api.bunny.net` |
| Storage Zone Password (read-write or read-only) | Storage API (file upload/download/list) | `AccessKey` | `{zone}.storage.bunnycdn.com` |
| Stream Library Access Key | Stream API (video CRUD, uploads) | `AccessKey` | `video.bunnycdn.com` |

**Implication for burrow:** The contract model's per-endpoint `base_url` field already accommodates this. The bundled contract must populate correct base URLs per endpoint group. `burrow auth` should document which key to use for which commands; `burrow doctor` should validate the right key for the configured base URL. This multi-key complexity is the #1 Bunny-specific pitfall users will hit.

### Logging API — One-Shot Download (Not Streaming)

The logging API at `logging.bunnycdn.com/{MM-DD-YY}/{pullzone_id}.log` returns pipe-separated log lines for one calendar day. It supports query params (`start`, `end`, `status`, `search`, `download`) and gzip compression. 3-day retention. **Not a streaming API** — there is no WebSocket or SSE; "real-time" forwarding requires the syslog/log-forwarding feature which is server-configured, not CLI-driven.

**Implication:** `burrow api GET` against the logging endpoint with `--output` piped to grep/awk is the correct v1 story. A dedicated `burrow logs` command is post-v1.

### Purge Cache — High-Value, Low-Complexity

`POST api.bunny.net/pullzone/{id}/purgeCache` with optional `CacheTag` body. This is the #1 operational command Bunny users want to script. It must be in the bundled contract and should have a concrete example in `--help`.

### Storage Zone Sync — Point at rclone

Bunny.net added S3 compatibility (must be enabled at zone creation). rclone supports S3-compatible endpoints. For v1, `burrow doctor` or README should mention rclone as the sync path rather than building rsync logic.

### Statistics API

`GET api.bunny.net/statistics` returns bandwidth, requests, cache-hit ratio per pull zone. Useful for dashboards and scripts. Must be in the bundled contract. Table output format makes this immediately useful in CI (`burrow endpoints call GET /statistics | burrow --output table`).

---

## Feature Dependencies

```
[Bounded HTTP reads]
    └──required-by──> [429 retry/backoff] (retry logic needs safe reads)
    └──required-by──> [All stability]

[Output formatter abstraction (json|table|tsv)]
    └──required-by──> [--output flag on all commands]
    └──required-by──> [--quiet flag] (quiet = suppress non-json output)
    └──enables──> [Shell completion for output format values]

[goreleaser config]
    └──produces──> [Multi-platform binaries]
    └──produces──> [Homebrew tap formula]
    └──produces──> [Manpages in archives]
    └──produces──> [Completions in archives]
    └──requires──> [burrow completion subcommand]
    └──requires──> [OSS hygiene files (LICENSE required by many package managers)]

[Bundled contract (go:embed)]
    └──requires──> [contracts/contract.json curated content]
    └──enables──> [endpoints list useful out of the box]
    └──enables──> [shell completion for endpoint paths]

[burrow version command]
    └──requires──> [BuildInfo already in App struct — no new dep]

[Shell completions]
    └──enhanced-by──> [Bundled contract] (contract-aware path completion)
    └──requires──> [completion subcommand in CLI framework]

[doctor expanded checks]
    └──requires──> [bounded HTTP reads] (connectivity check must not hang)
    └──enhanced-by──> [bundled contract] (can verify contract validity)
```

### Dependency Notes

- **Bounded reads and retry must come before anything that makes new HTTP calls** — completions fetching contract from network, doctor connectivity checks, etc.
- **Output formatter is a foundational abstraction** — implement once, wire into every command. Doing it per-command results in inconsistency and rework.
- **goreleaser config depends on completions subcommand** — goreleaser can generate completion files via `pre-hooks` calling `burrow completion`, but the subcommand must exist first.
- **Bundled contract depends on contract content curation** — the `go:embed` mechanism is trivial; populating a high-quality contract.json is the actual work.

---

## MVP Definition

### Launch With (v1)

Core stability + minimal distribution + output ergonomics.

- [ ] Bounded HTTP reads + 429-aware retry with backoff — without these, scripts fail silently at scale
- [ ] `--output json|table|tsv` on `endpoints list` and `api` (minimum viable set) — scriptability is the core value
- [ ] `burrow version --json` — needed for every bug report
- [ ] `--debug` flag with redacted request logging — needed for user self-service debugging
- [ ] `NO_COLOR` env var + `--no-color` flag — CI compatibility
- [ ] Tagged GitHub release via goreleaser (linux/mac/win × amd64/arm64) with checksums
- [ ] Homebrew tap (goreleaser generates automatically)
- [ ] `burrow completion bash|zsh|fish`
- [ ] OSS hygiene: LICENSE (MIT or Apache-2.0), CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md
- [ ] GitHub issue/PR templates + CHANGELOG starting at v1.0.0
- [ ] GHA CI (test + lint + vuln scan) + GHA release workflow on tag
- [ ] Bundled `contracts/contract.json` covering: PullZone (CRUD, purge), StorageZone (CRUD), Stream (library, video CRUD), Statistics, Logging, DNS Zone
- [ ] `contracts sync` brittleness fix (robust extraction or stable fallback)
- [ ] Improved `--help` with concrete examples per command
- [ ] `burrow doctor` expanded: connectivity, contract validity, auth check

### Add After Validation (v1.x)

- [ ] `--output yaml` — requested by Kubernetes users; lower priority than json/table/tsv
- [ ] Manpages — goreleaser can include them once a generation script exists; worth adding in first patch
- [ ] AUR (Arch Linux) and Scoop (Windows) distribution targets — goreleaser supports both; add after Homebrew is validated
- [ ] Contract-aware shell completion (suggest known endpoint paths) — requires completion infrastructure first
- [ ] `--jq` flag for JSON filtering inline (like `gh --jq`) — depends on output formatter being stable

### Future Consideration (v2+)

- [ ] Resource-aware subcommands (`burrow pullzone list`, `burrow stream upload`) — post-v1 milestone, builds on stable base
- [ ] TUS resumable video upload — large protocol implementation
- [ ] Log tail / streaming — operational complexity
- [ ] Storage zone sync (rsync-style) — competes with rclone+S3-compat

---

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| Bounded HTTP reads + retry | HIGH | MEDIUM | P1 |
| `--output json\|table\|tsv` | HIGH | MEDIUM | P1 |
| Multi-platform release (goreleaser) | HIGH | LOW | P1 |
| Bundled contract (curated content) | HIGH | MEDIUM | P1 |
| Homebrew tap | HIGH | LOW | P1 |
| Shell completions | HIGH | MEDIUM | P1 |
| OSS hygiene files | HIGH | LOW | P1 |
| GHA CI/CD | HIGH | LOW | P1 |
| `burrow version --json` | MEDIUM | LOW | P1 |
| `--debug` + redacted logging | MEDIUM | LOW | P1 |
| `NO_COLOR` / `--no-color` | MEDIUM | LOW | P1 |
| Improved `--help` examples | MEDIUM | LOW | P1 |
| `contracts sync` brittleness fix | HIGH | MEDIUM | P1 |
| doctor expanded checks | MEDIUM | LOW | P1 |
| CHANGELOG + issue/PR templates | MEDIUM | LOW | P1 |
| `--output yaml` | LOW | LOW | P2 |
| Manpages | LOW | LOW | P2 |
| AUR + Scoop distribution | MEDIUM | LOW | P2 |
| Contract-aware completion | MEDIUM | MEDIUM | P2 |
| `--jq` inline filter | LOW | MEDIUM | P3 |
| Resource subcommands | HIGH | HIGH | P3 (v2+) |
| TUS video upload | MEDIUM | HIGH | P3 (v2+) |
| Storage zone sync | MEDIUM | HIGH | P3 (v2+) |

---

## Competitor Feature Analysis

| Feature | gh (GitHub CLI) | hcloud (Hetzner) | doctl (DigitalOcean) | awscli | community Bunny tools | burrow v1 plan |
|---------|----------------|-----------------|---------------------|--------|----------------------|----------------|
| JSON output | `--json fields --jq expr --template tmpl` | `-o json` on describe | `--output json` | `--output json` | None (human text) | `--output json` |
| Table output | `--template` + tablerow/tablerender | Default for list | Default for list | `--output table` | None | `--output table` |
| TSV/text output | N/A (template covers it) | N/A | N/A | `--output text` | N/A | `--output tsv` |
| Shell completions | bash/zsh/fish/PowerShell | bash/zsh/fish/PowerShell | bash/zsh/fish | bash/zsh | None | bash/zsh/fish |
| Manpages | No | Yes (in .deb/.rpm) | Yes | No | No | v1.x |
| Homebrew | Yes (homebrew-core) | Yes (homebrew-tap) | Yes | Yes | No | tap via goreleaser |
| AUR | No | Yes | Community | Community | No | v1.x |
| `version --json` | `gh version` (plain text) | `hcloud version` (plain) | `doctl version` (plain) | `aws --version` (plain) | None | `--json` flag on version |
| `--debug` / verbose | `--verbose` (HTTP traffic) | N/A | `--verbose` | `--debug` | None | `--debug` (redacted) |
| `NO_COLOR` | Yes | Yes | Yes | Yes | N/A | Yes |
| doctor / health check | `gh auth status` | N/A | `doctl auth init --context` | N/A | None | `burrow doctor` (existing+expanded) |
| Rate limit handling | Shows `X-RateLimit-*` in `--verbose` | N/A | Exponential backoff | Exponential backoff w/ `--retry-max` | None | Exponential backoff + stderr message |
| CI-friendly auth | `GH_TOKEN` env var | `HCLOUD_TOKEN` env | `DIGITALOCEAN_ACCESS_TOKEN` | `AWS_ACCESS_KEY_ID` + env | None | `BUNNY_API_KEY` (already exists) |
| Generic API caller | `gh api METHOD /endpoint` | N/A | N/A | N/A | None | `burrow api` (already exists) |
| Bundled resource contract | N/A | N/A | N/A | N/A | None | Curated `contract.json` (v1) |
| OSS hygiene | Full | Full | Full | Full | Partial | Full (v1) |
| Single-binary | Yes | Yes | Yes | No (Python) | No (npm/pip) | Yes (Go binary) |

---

## Confidence Assessment

| Area | Confidence | Basis |
|------|------------|-------|
| Table stakes UX patterns | HIGH | `gh` docs, `hcloud` docs, Azure CLI docs, no-color.org — all directly verified |
| Distribution via goreleaser | HIGH | goreleaser docs, multiple community articles |
| Bunny.net API surface (endpoints) | MEDIUM | bunny-launcher.net endpoint list, docs.bunny.net overview — not all limits confirmed |
| Bunny.net rate limits | LOW | bunny.net docs return 404 for /reference/api-limits; storage limits documented (100 concurrent conns) but general API throttle thresholds not published; behavior under 429 not documented (no Retry-After header confirmed) |
| Community tool landscape | HIGH | Direct inspection of bunny-sync, own3d/bunny-cli, dkfn/bunnycdn-cli, bunnycdnpython repos |
| Logging API behavior | HIGH | Directly verified from docs.bunny.net/docs/cdn-logging-api |
| Multi-API key complexity | HIGH | Verified from bunny.net support docs + BunnyCDN-PHP docs + gitguardian detector |

---

## Sources

- [GitHub CLI formatting docs](https://cli.github.com/manual/gh_help_formatting) — `--json`, `--jq`, `--template` patterns
- [GitHub CLI scripting blog](https://github.blog/engineering/engineering-principles/scripting-with-github-cli/) — piping/TSV behavior
- [Azure CLI output formats](https://learn.microsoft.com/en-us/cli/azure/format-output-azure-cli) — json/yaml/table/tsv/none full reference (HIGH confidence)
- [AWS CLI retry docs](https://docs.aws.amazon.com/cli/v1/userguide/cli-configure-retries.html) — exponential backoff with 20s cap
- [no-color.org](https://no-color.org/) — `NO_COLOR` env var standard
- [GoReleaser homebrew taps](https://goreleaser.com/customization/homebrew/) — tap generation
- [GoReleaser + completions (Cobra)](https://carlosbecker.com/posts/golang-completions-cobra/) — completion generation pattern
- [Distributing manpage via goreleaser](https://appliedgo.net/spotlight/install-with-manpage/) — manpage in Homebrew formula
- [bunny.net Core API overview](https://docs.bunny.net/reference/bunnynet-api-overview) — authentication, API categories
- [bunny.net Logging API](https://docs.bunny.net/docs/cdn-logging-api) — log format, 3-day retention, query params
- [bunny.net TUS resumable uploads](https://docs.bunny.net/reference/tus-resumable-uploads) — stream upload protocol
- [Bunny-launcher supported endpoints](https://bunny-launcher.net/bunny-sdk/supported-endpoints/) — comprehensive Bunny API surface map
- [bunny-sync (maintenance mode)](https://github.com/jlarmstrongiv/bunny-sync) — community storage sync tool
- [own3d/bunny-cli](https://github.com/own3d/bunny-cli) — community deploy tool
- [dkfn/bunnycdn-cli](https://dkfn.github.io/bunnycdn-cli/) — community pull zone + file transfer CLI
- [hcloud CLI GitHub](https://github.com/hetznercloud/cli) — completions + manpages in .deb/.rpm
- [UX patterns for CLI tools](https://lucasfcosta.com/2022/06/01/ux-patterns-cli-tools.html) — stderr/stdout routing, error DX
- [bunny.net API key types (jhanley.com)](https://www.jhanley.com/blog/bunny-net-account-and-api-keys/) — key type differences
- [bunny.net S3 compatibility announcement](https://bunny.net/blog/whats-happening-with-s3-compatibility/) — S3 compat status

---
*Feature research for: burrow — public OSS Go CLI for Bunny.net*
*Researched: 2026-05-03*
