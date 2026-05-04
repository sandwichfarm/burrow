# Phase 2: Contract Bundling + Key Scope - Context

**Gathered:** 2026-05-04
**Status:** Ready for planning

<domain>
## Phase Boundary

`burrow endpoints list` becomes useful immediately after install with no setup, via a curated bundled contract embedded by `go:embed`. Bunny.net's three-key model (account/storage/stream) becomes first-class: every bundled endpoint carries a `key_scope` annotation; `endpoints call` warns when the active credential's scope mismatches the target endpoint. Per-service base URL overrides (`BURROW_STREAM_BASE_URL`, `BURROW_STORAGE_BASE_URL`) let users target the right Bunny service without overriding the global URL. `contracts sync` upgrades to merge-not-replace semantics, preserving any user-defined entries. `doctor` expands to verify per-service connectivity, validate the active contract, report the resolved credential store, and indicate whether the bundled or an on-disk contract is in use.

**In scope:** CONT-01..07, TEST-05, TEST-09.
**Out of scope:** Output formatting (Phase 3 — `--output json|yaml|table|tsv`), shell completions (Phase 4), release/distribution (Phase 5).

</domain>

<decisions>
## Implementation Decisions

### Bundled Contract Authoring & Resolution
- **Authoring approach:** maintainer runs `burrow contracts import-openapi` against each official Bunny.net spec (Core, Stream, Shield, Storage, Edge Scripting), curates the merged JSON, and **commits `internal/contracts/data/contract.json` to the repo**. Reproducible (any maintainer can regenerate), reviewable in PRs, and no build-time network requirement.
- **Embedding:** `internal/contracts/embedded.go` uses `//go:embed data/contract.json` to bundle the JSON into the binary at compile time.
- **On-disk resolution order:** `--contract <path>` flag → `BURROW_CONTRACT_PATH` env → `$BURROW_CONFIG_DIR/contract.json` → embedded fallback.
- **One-time stderr notice when bundled fallback is used:** **once per process** via `sync.Once`, emitted at first endpoint load. Format: `Note: using bundled contract (no on-disk contract found at <searched paths>). Run \`burrow contracts sync\` to fetch latest.`

### Contract Sync Merge Semantics (CONT-04)
- **Merge identity key:** `(method, path, base_url)` triple — distinguishes same path on different services (e.g., `/zone` on stream vs storage).
- **On `user_defined: true` conflict:** user entry **wins, no overwrite, no warning** — explicit user intent is sacred.
- **On upstream-vs-upstream conflict (different content):** **upstream wins (replace), warn to stderr** — sync is meant to update.
- **Endpoints removed upstream but present locally:** **mark as `deprecated: true` rather than delete** — preserves user scripts; emit a stderr warning on `endpoints call` against a deprecated endpoint.

### Key Scope Mismatch + Per-Service Base URLs (CONT-05, CONT-06)
- **Key scope values:** `account` | `storage` | `stream` (annotated per endpoint in bundled contract).
- **Mismatch behavior at call time:** **warn to stderr, then proceed** — info > friction; user may be intentionally testing with a wrong key.
- **Override flag to suppress warning:** **`--ignore-scope`** on `endpoints call` — explicit single-call opt-out. **No env var** for this (env-var suppression encourages global silencing).
- **Per-service base URL precedence chain (most specific wins):**
  1. per-call `--base-url <url>` flag
  2. service-specific env: `BURROW_STREAM_BASE_URL`, `BURROW_STORAGE_BASE_URL`
  3. endpoint's `base_url` field in the contract
  4. global `BURROW_BASE_URL` env
  5. hardcoded default (`https://api.bunny.net`)
- **Mismatch warning emission point:** in the `endpoints call` handler, **before the request is dispatched** — keeps `internal/bunny/transport.go` service-agnostic; surfaces context cleanly with the endpoint name in the warning.

### Doctor Connectivity Checks + Storage Spec Risk
- **Connectivity check method:** HEAD `/` against each service base URL with **5-second timeout**; expect any 2xx or 4xx response (treat 5xx and timeout as failure). Avoids relying on a documented health endpoint that doesn't exist; minimal Bunny-side traffic.
- **Execution model:** **concurrent across services** using bounded `errgroup`-style fan-out (max 4 in flight). Fast aggregate result.
- **Failure mode:** **aggregate report — don't fail-fast.** Show `✓` / `✗` per service with status code or error message. Doctor is a diagnostic tool; it should give the full picture even if one service is down.
- **Storage API spec fallback:** try the documented Storage spec URL first. On 404 / network failure, **fall back to a manually-curated set of ~12 known Storage Zone endpoints** (file/list/upload/delete/etc.) hand-written into `internal/contracts/data/storage_fallback.json` and merged into the bundled contract during import. Prevents Phase 2 from blocking on Bunny infra availability.

### Doctor Output Expansion (CONT-07)
- Show: active contract source (path or "bundled"), endpoint count by service, credential store name + plaintext warning (already from Phase 1), connectivity status per base URL, contract validation pass/fail with first 3 errors if invalid, CI-mode notice (already from Phase 1).
- Output stays human-readable in Phase 2; Phase 3 will add `--output json|yaml|table` to all read commands including `doctor`.

### Claude's Discretion
- Internal layout of the import pipeline — staged (download → parse → curate → write) vs single-pass (planner picks based on RESEARCH.md).
- Specific error types for contract resolution (`ErrNoContract`, `ErrBundledFallbackUsed`, etc.) — follow `internal/credentials.ErrNotFound` sentinel pattern.
- Whether `BURROW_STREAM_BASE_URL`/`BURROW_STORAGE_BASE_URL` get matching `--stream-base-url`/`--storage-base-url` flags — recommended yes for symmetry, but planner may scope to env-only if the flag surface bloats.
- Naming of the merge function in `internal/contracts/contracts.go` — e.g., `Merge(local, upstream Contract, opts MergeOpts) Contract` returning conflict report.
- Concurrent fetch implementation for connectivity check — `sync.WaitGroup` + channel vs `errgroup` (no third-party dep — use stdlib).
- Whether to add a `key_scope` field to the existing `Endpoint` struct or wrap it in a new annotation type — planner picks based on existing struct shape.

</decisions>

<code_context>
## Existing Code Insights

### Reusable Assets
- **`internal/contracts/contracts.go`** — `Contract` struct + `Endpoint` struct with JSON persistence and `UpsertEndpoints()` already exist. Extend `Endpoint` with `key_scope`, `deprecated`, and confirm `user_defined` fields.
- **`internal/openapi/`** — existing OpenAPI/Swagger spec parser. Reuse for spec ingestion in `contracts import-openapi`.
- **`internal/burrow/contracts_cmd.go`** — current `contracts init/sync/import-openapi/show/validate` subcommand wiring. Extend with merge semantics; remove the now-redundant retry plumbing (already deleted in Phase 1).
- **`internal/burrow/endpoints_cmd.go`** — current `endpoints list/resolve/call` subcommand wiring. Extend `call` with key-scope mismatch check + `--ignore-scope` flag.
- **`internal/burrow/doctor_cmd.go`** — Phase 1 already added credential-store severity + CI notice. Extend with contract source, endpoint counts, connectivity probes.
- **`internal/burrow/app.go`** — `App.HTTP` already wired through `httputil.NewTransport` (Phase 1). Reuse for connectivity probes; no new client construction needed.
- **`internal/httputil.BoundedRead` + `MaxBodySize`** — already in place for safe response reading; OpenAPI spec downloads must use these.
- **`internal/credentials.Diagnostics`** — already plumbed through `appDeps`; doctor reads from this.

### Established Patterns
- **JSON struct tags use snake_case:** `json:"key_scope,omitempty"`, `json:"user_defined,omitempty"`, `json:"deprecated,omitempty"`
- **Atomic writes** for state files (write to `.tmp` then `os.Rename`) — already used by config and contracts; preserve for `contracts sync` writes
- **Sentinel errors via `errors.New(...)`** then `errors.Is()` — follow `credentials.ErrNotFound` pattern
- **Mock RoundTripper for HTTP tests** — `roundTripperFunc` helper in `internal/bunny/client_test.go`; reuse for connectivity-check tests and import-openapi tests
- **Conditional compilation** preserved (irrelevant in Phase 2 — no platform-specific code expected)
- **Stdlib-only at runtime** with one approved exception (`golang.org/x/net/html` from Phase 1). Phase 2 should not add new runtime deps.

### Integration Points
- **`internal/contracts/data/contract.json`** (NEW) — file lives in repo, embedded via `//go:embed`. Maintainer regenerates via `burrow contracts import-openapi <spec> ... && burrow contracts merge ...`.
- **`internal/contracts/embedded.go`** (NEW) — exposes `Bundled() Contract` and `BundledRaw() []byte` for tests.
- **`internal/contracts/resolution.go`** (NEW or in contracts.go) — `Resolve(opts ResolveOpts) (Contract, Source, error)` implementing the search chain.
- **`internal/burrow/contracts_cmd.go`** — wires `contracts.Resolve`, `contracts.Merge`; adds `import-openapi --merge` mode.
- **`internal/burrow/endpoints_cmd.go`** — adds key-scope check before `app.HTTP.Do`.
- **`internal/burrow/doctor_cmd.go`** — calls `contracts.Resolve()` for source info; calls connectivity probe helper.
- **`internal/bunny/Client.NewRequest` (or wrapper)** — picks the right `base_url` per the precedence chain; the planner may add a `BaseURLFor(scope, endpoint)` resolver in `internal/bunny`.
- Two new env vars: `BURROW_STREAM_BASE_URL`, `BURROW_STORAGE_BASE_URL`. Document in `burrow doctor` output and README (README updates land in Phase 5).

</code_context>

<specifics>
## Specific Ideas

- **Bundled contract minimum coverage** — at least: PullZone (~25 endpoints), Storage Zone (~12 endpoints, manually-curated fallback if spec breaks), Stream (~30 endpoints), Statistics (~6 endpoints), Purge (~3 endpoints), DNS (~10 endpoints). Aim for ≥80 endpoints total.
- **Test-time contract:** ship a small `testdata/test_contract.json` fixture with 3-4 endpoints across all three key scopes; tests use this rather than the full bundled file for speed.
- **`burrow contracts diff` (nice-to-have)** — show what `sync` would change without writing. Planner may include or defer.
- **`burrow endpoints list --scope stream`** filter flag — useful for users with only one key. Planner may include or defer.
- **`doctor` connectivity probe URL set:** `https://api.bunny.net`, `https://video.bunnycdn.com` (Stream), `https://storage.bunnycdn.com` (Storage). Confirm exact hostnames during research.
- **One-time bundled-fallback notice tracking:** package-level `var bundledNoticeOnce sync.Once` in `internal/contracts/resolution.go`.
- **Test fixtures location:** `internal/contracts/testdata/{spec_pullzone.json, spec_stream.json, contract_with_user_defined.json, contract_after_sync.json}` for sync merge tests.

</specifics>

<deferred>
## Deferred Ideas

- **`burrow contracts diff`** — explicit dry-run for sync; nice but not in REQs. Planner may defer to Phase 3 polish.
- **Multi-credential storage (CRED-01)** — explicitly v2 per REQUIREMENTS.md; do not implement, but bundled contract's `key_scope` annotation lays the groundwork.
- **Per-service flag overrides (`--stream-base-url`)** — recommended for symmetry but planner may skip if bloated.
- **Concurrent fetch in sync** — flagged in CONCERNS.md as a perf opportunity; defer unless trivial.
- **HTML snapshot cache for sync re-runs** — flagged in CONCERNS.md; defer until users report sync re-fetch pain.
- **Output formatting (`--output json|yaml|table|tsv`)** — Phase 3 territory; CONT-07 doctor output stays human-readable here.
- **TUS resumable upload for Stream** — explicitly v2 (RES-02).
</deferred>
