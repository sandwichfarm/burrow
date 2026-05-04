# Phase 2: Contract Bundling + Key Scope - Research

**Researched:** 2026-05-04
**Domain:** Go binary embedding (`go:embed`), OpenAPI spec ingestion, Bunny.net multi-service routing, contract merge semantics
**Confidence:** HIGH (spec URLs all verified live; existing code surfaces read directly; stdlib-only path proven)

## Summary

Phase 2 turns `burrow endpoints list` into a useful first-run command by embedding a curated Bunny.net contract via `//go:embed` and adding multi-service awareness (per-endpoint `key_scope`, per-service base URL overrides). The locked decisions in `02-CONTEXT.md` constrain almost every design choice — this research validates the assumptions behind those decisions and surfaces the API/code surface the planner needs to write tasks against.

All five Bunny.net OpenAPI specs resolve and are usable as authoring inputs (verified live 2026-05-04): Core (90 ops, `https://api.bunny.net`), Stream (28 ops, `https://video.bunnycdn.com`), Shield (57 ops, `https://api.bunny.net`), Compute/Edge Scripting (23 ops, `https://api.bunny.net`), and Storage (4 ops, `https://storage.bunnycdn.com`). The Storage spec resolves cleanly at `https://docs.bunny.net/api-reference/storage/openapi.json` (HTTP 200, valid OpenAPI 3.0.0, 13 KB). It only documents 4 operations because the Edge Storage API actually has only 4 operations — that's the complete surface, not a gap. The CONTEXT.md "12 Storage endpoints" assumption is over-counted; the genuine surface is 4 ops × N regional hostnames. The `storage_fallback.json` mechanism is still worth implementing for resilience, but the curated bundled count from Storage alone is 4, not 12.

The binary-stdlib-only invariant holds: `go:embed` is stdlib (Go 1.16+), `sync.Once` is stdlib, no new dependencies are required. The existing Phase 1 transport (`httputil.NewTransport`) makes Storage spec fetches and connectivity probes safe by default. The single largest planning decision left to the planner is the layout of the Bunny client base-URL resolver — recommend a small pure function `BaseURLFor(scope, endpoint, env, cfg) string` rather than an interface, since there are exactly 5 inputs and zero state to encapsulate.

**Primary recommendation:** Build the embedded contract by running `burrow contracts import-openapi --merge` against all 5 verified spec URLs in a maintainer script, hand-annotate `key_scope` per top-level path group, commit the merged JSON to `internal/contracts/data/contract.json`, embed via `//go:embed`, and route resolution through a new `internal/contracts/resolution.go` with `sync.Once`-guarded fallback notice.

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

**Bundled Contract Authoring & Resolution**
- **Authoring approach:** maintainer runs `burrow contracts import-openapi` against each official Bunny.net spec (Core, Stream, Shield, Storage, Edge Scripting), curates the merged JSON, and **commits `internal/contracts/data/contract.json` to the repo**. Reproducible (any maintainer can regenerate), reviewable in PRs, and no build-time network requirement.
- **Embedding:** `internal/contracts/embedded.go` uses `//go:embed data/contract.json` to bundle the JSON into the binary at compile time.
- **On-disk resolution order:** `--contract <path>` flag → `BURROW_CONTRACT_PATH` env → `$BURROW_CONFIG_DIR/contract.json` → embedded fallback.
- **One-time stderr notice when bundled fallback is used:** **once per process** via `sync.Once`, emitted at first endpoint load. Format: `Note: using bundled contract (no on-disk contract found at <searched paths>). Run \`burrow contracts sync\` to fetch latest.`

**Contract Sync Merge Semantics (CONT-04)**
- **Merge identity key:** `(method, path, base_url)` triple — distinguishes same path on different services (e.g., `/zone` on stream vs storage).
- **On `user_defined: true` conflict:** user entry **wins, no overwrite, no warning** — explicit user intent is sacred.
- **On upstream-vs-upstream conflict (different content):** **upstream wins (replace), warn to stderr** — sync is meant to update.
- **Endpoints removed upstream but present locally:** **mark as `deprecated: true` rather than delete** — preserves user scripts; emit a stderr warning on `endpoints call` against a deprecated endpoint.

**Key Scope Mismatch + Per-Service Base URLs (CONT-05, CONT-06)**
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

**Doctor Connectivity Checks + Storage Spec Risk**
- **Connectivity check method:** HEAD `/` against each service base URL with **5-second timeout**; expect any 2xx or 4xx response (treat 5xx and timeout as failure). Avoids relying on a documented health endpoint that doesn't exist; minimal Bunny-side traffic.
- **Execution model:** **concurrent across services** using bounded `errgroup`-style fan-out (max 4 in flight). Fast aggregate result.
- **Failure mode:** **aggregate report — don't fail-fast.** Show `✓` / `✗` per service with status code or error message. Doctor is a diagnostic tool; it should give the full picture even if one service is down.
- **Storage API spec fallback:** try the documented Storage spec URL first. On 404 / network failure, **fall back to a manually-curated set of ~12 known Storage Zone endpoints** (file/list/upload/delete/etc.) hand-written into `internal/contracts/data/storage_fallback.json` and merged into the bundled contract during import. Prevents Phase 2 from blocking on Bunny infra availability.

**Doctor Output Expansion (CONT-07)**
- Show: active contract source (path or "bundled"), endpoint count by service, credential store name + plaintext warning (already from Phase 1), connectivity status per base URL, contract validation pass/fail with first 3 errors if invalid, CI-mode notice (already from Phase 1).
- Output stays human-readable in Phase 2; Phase 3 will add `--output json|yaml|table` to all read commands including `doctor`.

### Claude's Discretion
- Internal layout of the import pipeline — staged (download → parse → curate → write) vs single-pass (planner picks based on RESEARCH.md).
- Specific error types for contract resolution (`ErrNoContract`, `ErrBundledFallbackUsed`, etc.) — follow `internal/credentials.ErrNotFound` sentinel pattern.
- Whether `BURROW_STREAM_BASE_URL`/`BURROW_STORAGE_BASE_URL` get matching `--stream-base-url`/`--storage-base-url` flags — recommended yes for symmetry, but planner may scope to env-only if the flag surface bloats.
- Naming of the merge function in `internal/contracts/contracts.go` — e.g., `Merge(local, upstream Contract, opts MergeOpts) Contract` returning conflict report.
- Concurrent fetch implementation for connectivity check — `sync.WaitGroup` + channel vs `errgroup` (no third-party dep — use stdlib).
- Whether to add a `key_scope` field to the existing `Endpoint` struct or wrap it in a new annotation type — planner picks based on existing struct shape.

### Deferred Ideas (OUT OF SCOPE)
- **`burrow contracts diff`** — explicit dry-run for sync; nice but not in REQs. Planner may defer to Phase 3 polish.
- **Multi-credential storage (CRED-01)** — explicitly v2 per REQUIREMENTS.md; do not implement, but bundled contract's `key_scope` annotation lays the groundwork.
- **Per-service flag overrides (`--stream-base-url`)** — recommended for symmetry but planner may skip if bloated.
- **Concurrent fetch in sync** — flagged in CONCERNS.md as a perf opportunity; defer unless trivial.
- **HTML snapshot cache for sync re-runs** — flagged in CONCERNS.md; defer until users report sync re-fetch pain.
- **Output formatting (`--output json|yaml|table|tsv`)** — Phase 3 territory; CONT-07 doctor output stays human-readable here.
- **TUS resumable upload for Stream** — explicitly v2 (RES-02).
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| CONT-01 | Curated `internal/contracts/data/contract.json` embedded via `go:embed` covering PullZone, Storage Zone, Stream, Statistics, Purge, DNS | All 5 spec URLs verified live (Core 90 ops, Stream 28, Shield 57, Compute 23, Storage 4); authoring pipeline documented below; Storage actually has 4 ops not 12 — confirmed by direct spec read |
| CONT-02 | Bundled contract authored from official Bunny OpenAPI specs (Core/Stream/Shield/Storage/Edge Scripting) — Jan 2026 publication | Spec URLs confirmed at `docs.bunny.net/openapi`; all five resolve with HTTP 200; existing `internal/openapi/openapi.go` parser handles every spec format encountered |
| CONT-03 | Layered contract resolution: on-disk → bundled with one-time stderr notice; useful immediately after install | `sync.Once` pattern for notice; embedded.go API surface specified below; `Source` enum so doctor can report origin |
| CONT-04 | `burrow contracts sync` MERGES (never replaces); `user_defined: true` survives sync; conflicts warn | Existing `UpsertEndpoints` already does positive merge but doesn't honor `user_defined`; new `Merge` function spec'd below; conflict report shape returned to caller |
| CONT-05 | Each bundled endpoint carries `key_scope` annotation (`account`/`storage`/`stream`); mismatch warns before request | Endpoint struct extension specified; mismatch detection lives in `endpoints call` handler not transport (per locked decision); inferred-scope heuristic detailed below |
| CONT-06 | `BURROW_STREAM_BASE_URL` + `BURROW_STORAGE_BASE_URL` env vars override per-service base URL independently of global | Five-layer precedence chain documented; `BaseURLFor` resolver function spec'd; lives in `internal/bunny/baseurl.go` |
| CONT-07 | `burrow doctor` expanded: connectivity per base URL, contract validation, credential store report, bundled vs on-disk | HEAD probe pattern documented; concurrent fan-out using `sync.WaitGroup` + buffered channel (stdlib only); aggregate report format spec'd |
| TEST-05 | `internal/contracts/embedded.go` tests assert bundled contract non-empty, parses, contains expected groups | Test fixture strategy: small `testdata/test_contract.json` for unit tests; `BundledRaw()` accessor for embedded.go test |
| TEST-09 | `contracts sync` test asserts `user_defined: true` survives a sync that would otherwise rewrite it | Mock RoundTripper pattern from Phase 1 reusable; merge function deterministic — easy to fixture-test |
</phase_requirements>

## Project Constraints (from CLAUDE.md / AGENTS.md)

| Constraint | Source | Phase 2 Implication |
|------------|--------|---------------------|
| Go 1.21+, **standard library only at runtime** | CLAUDE.md → Tech stack | `go:embed`, `sync.Once`, `sync.WaitGroup` are all stdlib. **No new deps.** Only `golang.org/x/net` (added Phase 1) is the authorized exception. |
| Cross-platform (linux/macOS/windows) | CLAUDE.md → Tech stack | No platform-specific code expected in Phase 2; preserve conditional-compile pattern for credential stores untouched. |
| API keys never logged, never on disk plaintext when OS store available | CLAUDE.md → Security | Doctor connectivity probes do NOT send the AccessKey header (HEAD `/` is unauthenticated). |
| GSD workflow enforcement (no direct edits outside GSD command) | CLAUDE.md → GSD | Task plans must funnel through `/gsd:execute-phase`. |
| GoFmt enforced by CI | CONVENTIONS.md | Every new/modified file must pass `gofmt -l`. Tested in PR CI. |
| Snake_case JSON tags | CONVENTIONS.md | `json:"key_scope,omitempty"`, `json:"deprecated,omitempty"`, `json:"deprecated_reason,omitempty"`, `json:"user_defined,omitempty"` — match existing `base_url`, `updated_at` style. |
| Sentinel errors via `errors.New(...)` + `errors.Is()` | CONVENTIONS.md | New errors: `ErrNoContract`, `ErrBundledFallbackUsed` (informational, not actually returned to user). Pattern matches `internal/credentials.ErrNotFound`. |
| Atomic writes (write-temp + rename) | CONVENTIONS.md / contracts.go:74-82 | `contracts sync` already does this in `contracts.Save`. Preserve. |
| No interactive flags (`-i`) in git commands | CLAUDE.md | N/A for Phase 2 — but planner should avoid. |
| **NEVER pollute home directory with temp files** | AGENTS.md | Test fixtures go in `internal/contracts/testdata/`, never in `$HOME`. |
| Use `/tmp/burrow-*/` for any throwaway artifacts | AGENTS.md | Maintainer regen script for bundled contract should write to `/tmp/`, not `~/`. |

## Standard Stack

### Core (Phase 2 adds nothing new)
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `embed` (stdlib) | Go 1.16+ | `//go:embed` directive to bundle `data/contract.json` into binary | The only correct way to embed assets in a Go binary; zero deps; battle-tested |
| `sync` (stdlib) | Go 1.21 | `sync.Once` (one-time fallback notice) + `sync.WaitGroup` (concurrent connectivity probes) | Stdlib primitives; both used elsewhere in burrow already |
| `encoding/json` (stdlib) | Go 1.21 | Marshal/unmarshal embedded contract + spec ingestion | Already in use by `internal/contracts/contracts.go` |
| `internal/httputil` (in-tree, Phase 1) | n/a | Connectivity probes use `App.HTTP` already wired through `NewTransport` | Phase 1 outcome — bounded reads + rate-limited retry come for free |
| `golang.org/x/net` | v0.34.0 (pinned) | Already in `go.mod` from Phase 1 — Phase 2 does NOT add a new dep | Pinned at v0.34.0 (NOT @latest) to keep Go 1.21 floor — see Phase 1 decision |

### Supporting (existing in-tree)
| Package | Purpose | When to Use |
|---------|---------|-------------|
| `internal/openapi` | Parses OpenAPI 3.0 / Swagger 2.0 specs into `[]contracts.Endpoint` | Reuse verbatim for `import-openapi`; verified handles all 5 Bunny spec formats |
| `internal/contracts` | `Contract`/`Endpoint`/`Source` types + `UpsertEndpoints`/`Validate`/`Save`/`Load` | Extend `Endpoint` struct in place; add `Merge` function alongside existing `UpsertEndpoints` |
| `internal/bunny` | `Client.NewRequest` builds requests with `AccessKey` header | Add `BaseURLFor(scope, endpoint, env, cfg)` resolver in new `internal/bunny/baseurl.go`; `Client` itself unchanged |
| `internal/cli` | Custom flag parser (no Cobra) | Add `--ignore-scope`, `--contract`, `--replace`, `--merge` flags to existing subcommands |
| `internal/credentials` | `Diagnostics` + `Manager` | Doctor reads `deps.Diagnostics` (already wired Phase 1) — no new credentials code |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `//go:embed data/contract.json` | Build-time generation via `go generate` | Embed is reproducible from a committed file; generation requires network at build time and breaks `go install ./...`. **Locked decision: embed.** |
| `golang.org/x/sync/errgroup` for concurrent probes | `sync.WaitGroup` + buffered channel | errgroup is one extra dep. WaitGroup pattern is ~15 LOC more but zero new deps. **Stdlib invariant says use WaitGroup.** |
| New `Endpoint` annotation wrapper struct | Add fields directly to `Endpoint` struct | Wrapper adds indirection for no gain; existing struct already has 6 fields and the JSON tag `omitempty` makes new fields free for old contracts. **Recommend in-place extension.** |
| HTTP `GET /health` style probe | HEAD `/` with 2xx/4xx accept | Bunny doesn't publish a health endpoint. HEAD `/` is the locked decision — minimal traffic, accepts any documented response. |
| Per-service `BaseURLResolver` interface | Pure function `BaseURLFor(scope, endpoint, env, cfg) string` | No state to encapsulate; 5 inputs, 1 output. Function is simpler, easier to test (no mock needed). **Recommend function.** |

**Installation:** No new packages. `go.mod` stays at `golang.org/x/net v0.34.0 // indirect`. Confirm post-Phase-2 with:

```bash
go mod tidy   # MUST be a no-op
```

**Version verification:** Phase 2 ships zero new runtime dependencies. Verified `2026-05-04` against `/home/sandwich/Develop/burrow/go.mod`:
```
module github.com/sandwich/burrow
go 1.21
require golang.org/x/net v0.34.0 // indirect
```

## Architecture Patterns

### Recommended Project Structure (additions only)

```
internal/
├── contracts/
│   ├── contracts.go            # EXISTING — extend Endpoint struct + add Merge
│   ├── contracts_test.go       # EXISTING — extend with Merge tests
│   ├── embedded.go             # NEW — //go:embed data/contract.json + Bundled() / BundledRaw() / BundledSource()
│   ├── embedded_test.go        # NEW — TEST-05: parses, non-empty, has expected groups
│   ├── resolution.go           # NEW — Resolve(opts) (Contract, Source, error) + sync.Once notice
│   ├── resolution_test.go      # NEW — chain resolution + fallback notice tests
│   ├── data/
│   │   ├── contract.json       # NEW — committed, generated by maintainer script
│   │   └── storage_fallback.json # NEW — manually-curated 4 storage ops + any extras (~6-8)
│   └── testdata/
│       ├── test_contract.json              # small fixture for unit tests (4-6 endpoints, all 3 scopes)
│       ├── contract_with_user_defined.json # for TEST-09 merge/preservation test
│       ├── contract_after_sync.json        # expected merge output
│       ├── contract_with_deprecated.json   # marker preservation across re-sync
│       └── openapi_spec_pullzone.json      # for import-openapi merge test
├── bunny/
│   ├── client.go               # EXISTING — unchanged
│   ├── client_test.go          # EXISTING — unchanged
│   ├── baseurl.go              # NEW — BaseURLFor(scope, endpoint, env, cfg) string + KeyScope const
│   └── baseurl_test.go         # NEW — table-driven precedence chain tests
└── burrow/
    ├── contracts_cmd.go        # EXTEND — wire contracts.Resolve, add --merge/--replace, contracts diff
    ├── endpoints_cmd.go        # EXTEND — call uses BaseURLFor; warns on key_scope mismatch unless --ignore-scope
    └── doctor_cmd.go           # EXTEND — contract source line + connectivity probes (concurrent)
```

### Pattern 1: `go:embed` for bundled contract

**What:** Compile-time file embedding into the Go binary using the stdlib `embed` directive.
**When to use:** Single canonical authority lives in repo; needs to ship with binary; small enough (~50-200 KB JSON) to embed without bloat.
**Example:**

```go
// Source: https://pkg.go.dev/embed (verified 2026-05-04)
package contracts

import (
    _ "embed"  // required even though we don't reference embed directly
)

//go:embed data/contract.json
var bundledContractRaw []byte

// Bundled returns a deep copy of the embedded contract. Safe to mutate.
func Bundled() (Contract, error) {
    var c Contract
    if err := json.Unmarshal(bundledContractRaw, &c); err != nil {
        return Contract{}, fmt.Errorf("Bundled: parse embedded contract: %w", err)
    }
    return c, nil
}

// BundledRaw returns the raw bytes of the embedded contract for tests
// that want to verify exact content (e.g., TEST-05 sha256 invariants).
func BundledRaw() []byte {
    return bundledContractRaw
}

// BundledSource returns the static identifier "bundled" — used by doctor
// and the resolution chain to tell the user what they're looking at.
func BundledSource() Source {
    return Source{
        URL:       "embedded://internal/contracts/data/contract.json",
        FetchedAt: time.Time{}, // zero — not user-meaningful for embedded
        SHA256:    "",          // computed at test time if needed
    }
}
```

**Critical:** the `//go:embed` directive requires:
1. The `embed` package imported (with `_` alias if `embed.FS`/`embed.File` types aren't used).
2. The file path is relative to the source file (NOT `cwd`); `data/contract.json` resolves to `internal/contracts/data/contract.json`.
3. The variable must be **immediately** below the directive (no blank line).
4. Variable types: `string`, `[]byte`, or `embed.FS`. We want `[]byte` for unmarshal.

### Pattern 2: Resolution chain with `sync.Once` notice

**What:** Layered lookup with a one-time process-level stderr notice when fallback is used.
**When to use:** A user-facing tool wants to inform — but not nag — about an implicit fallback.
**Example:**

```go
// Source: https://pkg.go.dev/sync#Once (verified standard pattern)
package contracts

import (
    "fmt"
    "io"
    "os"
    "sync"
)

// Source identifies where a loaded contract came from.
type Source string

const (
    SourceFlag     Source = "flag"     // --contract <path>
    SourceEnv      Source = "env"      // BURROW_CONTRACT_PATH
    SourceConfig   Source = "config"   // $BURROW_CONFIG_DIR/contract.json
    SourceEmbedded Source = "embedded" // bundled fallback
)

// ResolveOpts captures the inputs for the search chain.
// Tests pass an in-memory Stderr; production passes a.Err.
type ResolveOpts struct {
    FlagPath   string                  // value of --contract; "" means unset
    Env        func(string) string     // a.Env (for BURROW_CONTRACT_PATH)
    ConfigDir  string                  // deps.Config.Dir (for $CONFIG_DIR/contract.json)
    Stderr     io.Writer               // where the bundled-fallback notice goes
}

// bundledNoticeOnce ensures the "using bundled contract" notice fires
// at most once per process — even if multiple commands call Resolve.
// Package-level intentionally; reset for tests via the sync.Once trick
// (allocate a new Once in test setup if needed).
var bundledNoticeOnce sync.Once

// Resolve walks the contract resolution chain and returns the loaded
// Contract along with the Source that produced it.
//
// Chain (most-specific first):
//   1. opts.FlagPath          (--contract)
//   2. BURROW_CONTRACT_PATH   (env)
//   3. opts.ConfigDir + "/contract.json"  (config)
//   4. embedded               (bundled fallback — emits one-time notice)
func Resolve(opts ResolveOpts) (Contract, Source, error) {
    var searched []string

    if p := strings.TrimSpace(opts.FlagPath); p != "" {
        c, err := Load(p)
        if err != nil { return Contract{}, "", fmt.Errorf("--contract %s: %w", p, err) }
        return c, SourceFlag, nil
    }

    envFn := opts.Env
    if envFn == nil { envFn = os.Getenv }
    if p := strings.TrimSpace(envFn("BURROW_CONTRACT_PATH")); p != "" {
        // Env is intentional, treat missing as error (not fallback).
        c, err := Load(p)
        if err != nil { return Contract{}, "", fmt.Errorf("BURROW_CONTRACT_PATH=%s: %w", p, err) }
        return c, SourceEnv, nil
    }

    if opts.ConfigDir != "" {
        p := filepath.Join(opts.ConfigDir, "contract.json")
        searched = append(searched, p)
        if _, err := os.Stat(p); err == nil {
            c, err := Load(p)
            if err != nil { return Contract{}, "", fmt.Errorf("%s: %w", p, err) }
            return c, SourceConfig, nil
        }
    }

    // Embedded fallback — fire one-time notice on stderr, then return.
    bundledNoticeOnce.Do(func() {
        if opts.Stderr != nil {
            paths := strings.Join(searched, ", ")
            if paths == "" { paths = "(no config dir set)" }
            fmt.Fprintf(opts.Stderr,
                "Note: using bundled contract (no on-disk contract found at %s). "+
                "Run `burrow contracts sync` to fetch latest.\n", paths)
        }
    })
    c, err := Bundled()
    if err != nil { return Contract{}, "", err }
    return c, SourceEmbedded, nil
}
```

**Test note on `sync.Once`:** Package-level `sync.Once` persists across tests in the same process. For tests that need to assert the notice fires, either (a) wrap the whole notice in a function-level helper that takes a `*sync.Once` parameter (recommended), or (b) accept that the notice tests can only run under their own `t.Run` with a fresh package state. **Recommend (a)** — pass `*sync.Once` as a field on `ResolveOpts` so each test gets its own.

### Pattern 3: Merge with conflict report

**What:** Pure function that returns the merged contract plus a separate report struct describing conflicts. Caller decides what to do with the report (warn to stderr, write to log, etc.).
**When to use:** Operations whose primary output is data but whose side-information (warnings) should not be printed by the function itself — keeps the function pure and testable.
**Example:**

```go
// MergeOpts controls how Merge handles conflicts.
type MergeOpts struct {
    PreserveDeprecated bool // if true, removed-upstream entries kept with deprecated=true
}

// MergeReport describes what happened during a merge.
type MergeReport struct {
    Added              []EndpointRef // present in upstream, not in local
    UpstreamReplaced   []EndpointRef // upstream-vs-upstream conflict (replaced; warn)
    UserDefinedKept    []EndpointRef // user_defined=true wins; no warning
    Deprecated         []EndpointRef // present locally, removed upstream — kept with deprecated=true
    UndeprecatedAgain  []EndpointRef // re-appeared upstream after being deprecated locally
}

// EndpointRef is the identity tuple for log/warn messages.
type EndpointRef struct {
    Method, Path, BaseURL string
}

// Merge returns the merged contract and a report describing what changed.
// The merge identity key is (method, path, base_url) — distinguishes
// /zone on stream vs storage.
//
// Rules:
//   - user_defined=true entries in `local` always win, no warning.
//   - upstream-vs-local-non-user conflicts: upstream wins, recorded in
//     UpstreamReplaced (caller emits warning).
//   - entries present in `local` but absent from `upstream` are kept with
//     deprecated=true (and deprecated_reason="not present in upstream sync").
//   - entries that re-appear upstream get their deprecated flag CLEARED.
func Merge(local, upstream Contract, opts MergeOpts) (Contract, MergeReport) {
    // ...implementation
}
```

**Caller pattern (in `contracts_cmd.go`):**

```go
merged, report := contracts.Merge(local, fetched, contracts.MergeOpts{PreserveDeprecated: true})
for _, ref := range report.UpstreamReplaced {
    fmt.Fprintf(a.Err, "Warning: %s %s @ %s changed upstream — local entry replaced\n",
        ref.Method, ref.Path, ref.BaseURL)
}
for _, ref := range report.Deprecated {
    fmt.Fprintf(a.Err, "Warning: %s %s @ %s no longer in upstream — marked deprecated\n",
        ref.Method, ref.Path, ref.BaseURL)
}
```

### Pattern 4: Per-service base URL resolver

**What:** Pure function with documented precedence chain. No interface, no mock — just inputs and a string output.
**When to use:** A multi-input lookup with a fixed precedence; testable as a table-driven test with no setup.
**Example:**

```go
// internal/bunny/baseurl.go (NEW)
package bunny

import (
    "strings"

    "github.com/sandwich/burrow/internal/contracts"
)

// KeyScope is the credential-scope annotation on a Contract endpoint.
// Mirrors what's stored in the JSON contract under "key_scope".
type KeyScope string

const (
    ScopeAccount KeyScope = "account"
    ScopeStorage KeyScope = "storage"
    ScopeStream  KeyScope = "stream"
)

// Default base URLs per service. Used as the LAST resort in BaseURLFor.
const (
    DefaultAccountBaseURL = "https://api.bunny.net"
    DefaultStorageBaseURL = "https://storage.bunnycdn.com"
    DefaultStreamBaseURL  = "https://video.bunnycdn.com"
)

// BaseURLFor returns the resolved base URL for an endpoint call.
//
// Precedence (most specific first):
//   1. flag (--base-url <url>)             — explicit per-call override
//   2. service-specific env                 — BURROW_STREAM_BASE_URL or BURROW_STORAGE_BASE_URL
//   3. endpoint.BaseURL field               — what's stored in the contract
//   4. global env (BURROW_BASE_URL)         — for backwards compatibility
//   5. hardcoded default per scope          — DefaultStreamBaseURL etc.
func BaseURLFor(flagBaseURL string, ep contracts.Endpoint, env func(string) string, configBaseURL string) string {
    if v := strings.TrimSpace(flagBaseURL); v != "" {
        return v
    }
    scope := KeyScope(strings.ToLower(strings.TrimSpace(ep.KeyScope)))
    if envVar := scopeEnvVar(scope); envVar != "" {
        if v := strings.TrimSpace(env(envVar)); v != "" {
            return v
        }
    }
    if v := strings.TrimSpace(ep.BaseURL); v != "" {
        return v
    }
    if v := strings.TrimSpace(env("BURROW_BASE_URL")); v != "" {
        return v
    }
    if v := strings.TrimSpace(configBaseURL); v != "" {
        return v
    }
    switch scope {
    case ScopeStorage: return DefaultStorageBaseURL
    case ScopeStream:  return DefaultStreamBaseURL
    default:           return DefaultAccountBaseURL
    }
}

func scopeEnvVar(s KeyScope) string {
    switch s {
    case ScopeStream:  return "BURROW_STREAM_BASE_URL"
    case ScopeStorage: return "BURROW_STORAGE_BASE_URL"
    default:           return ""
    }
}
```

### Pattern 5: Concurrent connectivity probes (stdlib only)

**What:** Bounded fan-out using `sync.WaitGroup` and a buffered channel as a semaphore.
**When to use:** Need parallelism with a concurrency cap and stdlib-only constraint.
**Example:**

```go
// internal/burrow/doctor_cmd.go (probe helper, stdlib only)
type probeResult struct {
    BaseURL string
    Status  int    // 0 if no response (timeout / DNS failure)
    Err     error  // non-nil on timeout / network error
    Elapsed time.Duration
}

func probeBaseURLs(ctx context.Context, httpClient *http.Client, urls []string) []probeResult {
    const maxInFlight = 4
    sem := make(chan struct{}, maxInFlight)
    results := make([]probeResult, len(urls))
    var wg sync.WaitGroup

    for i, u := range urls {
        wg.Add(1)
        go func(i int, u string) {
            defer wg.Done()
            sem <- struct{}{}
            defer func() { <-sem }()

            probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
            defer cancel()

            req, err := http.NewRequestWithContext(probeCtx, http.MethodHead, u, nil)
            if err != nil {
                results[i] = probeResult{BaseURL: u, Err: err}
                return
            }
            start := time.Now()
            resp, err := httpClient.Do(req)
            elapsed := time.Since(start)
            if err != nil {
                results[i] = probeResult{BaseURL: u, Err: err, Elapsed: elapsed}
                return
            }
            defer resp.Body.Close()
            // Drain so connection can be reused.
            _, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
            results[i] = probeResult{BaseURL: u, Status: resp.StatusCode, Elapsed: elapsed}
        }(i, u)
    }
    wg.Wait()
    return results
}

// Classification: 2xx or 4xx = up; 5xx, network error, timeout = down.
func (p probeResult) OK() bool {
    if p.Err != nil { return false }
    return p.Status >= 200 && p.Status < 500
}
```

**Doctor output format (suggested):**

```
Connectivity:
  ✓ https://api.bunny.net           200 (143ms)
  ✓ https://video.bunnycdn.com      200 (192ms)
  ✓ https://storage.bunnycdn.com    400 (87ms — root path is unauthenticated; OK)
  ✗ https://example.broken          timeout
```

### Anti-Patterns to Avoid

- **Don't use a build-time `go generate` to fetch the contract.** Breaks `go install`, blocks offline builds, defeats the embedded-binary value prop. Maintainer-curated commit is the locked decision.
- **Don't add new fields to `Contract` (top-level) — only to `Endpoint`.** The merge identity is per-endpoint; top-level shape stays stable.
- **Don't compute `key_scope` at runtime from the base URL.** Annotate it explicitly in the JSON. Heuristic detection from URL hostnames will silently break when Bunny adds new services.
- **Don't emit the bundled-fallback notice from inside `Bundled()`.** That makes the notice fire on every test that calls `Bundled()` directly. Notice belongs in `Resolve()` only.
- **Don't put the connectivity probe in `internal/bunny/transport.go`.** Transport stays service-agnostic per locked decision. Probes live in `internal/burrow/doctor_cmd.go` (or a thin `internal/burrow/probe.go` helper).
- **Don't use `errgroup` even though it's idiomatic.** Adds a runtime dep — violates stdlib invariant. `WaitGroup` + buffered channel is the stdlib-only pattern.
- **Don't infer the active credential scope from the credential value (e.g., key length).** Bunny doesn't document a key-format distinction. The mismatch warning compares **endpoint.key_scope vs the user's _intent_**; in single-credential v1 the only signal is whether the active credential came from `BUNNY_API_KEY` env (treat as `account` by default) — see "Key-Scope Mismatch Detection" below.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Embed JSON in binary | Custom `init()` that reads a file | `//go:embed data/contract.json` (stdlib) | The stdlib mechanism. Works with `go build`, `go test`, `go install`. No file-system dependency at runtime. |
| One-time process notice | Counter + mutex | `sync.Once` | Designed exactly for this. ~3 LoC vs 20. |
| Bounded concurrent fan-out | Goroutine pool library | `sync.WaitGroup` + buffered channel | Stdlib pattern, ~15 LoC. errgroup is the only common alternative and it's a dep. |
| OpenAPI 3.0 / Swagger 2.0 parse | Hand-rolled JSON walker | Existing `internal/openapi/openapi.go` | Already handles all 5 Bunny spec formats verified live (Core 90 ops, Stream 28, Shield 57, Compute 23, Storage 4). |
| Atomic file write | `os.WriteFile` direct | Existing `contracts.Save` (writes `.tmp` + rename) | Already correct; preserve. |
| Conflict-free contract merge | Diff library | Pure `Merge(local, upstream, opts) (Contract, MergeReport)` function returning report | Caller decides on warning policy. Function is testable without mocks. |
| HTTP retry on probe | Build into probe helper | Already wrapped by `httputil.NewTransport` on `App.HTTP` | Phase 1 outcome — `App.HTTP` is the safe default; HEAD probes inherit retry/rate-limit/bounded reads automatically. |
| Spec download with bounded read | `io.ReadAll(resp.Body)` | `httputil.BoundedRead(resp.Body, httputil.MaxBodySize(env))` | Phase 1 enforced this everywhere; `import-openapi` already uses it (line 196 of `contracts_cmd.go`). |
| CI environment detection | Custom env-var checks | `credentials.IsCI(a.Env)` (Phase 1) | Already implemented; doctor uses it for the CI-mode notice. |

**Key insight:** Phase 2 is a "wire existing primitives together" phase. The Phase 1 outcomes (bounded reads, NewTransport, Diagnostics, IsCI) provide every plumbing primitive needed; Phase 2 adds **policy** (resolution chain, merge semantics, key-scope warnings, probe orchestration) on top. Plans should explicitly call out reuse of Phase 1 helpers — any new HTTP client construction is a smell that the planner should reject.

## Runtime State Inventory

> Phase 2 is primarily greenfield code addition + struct extension, not rename/refactor. Only one category has runtime-state risk:

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| Stored data | Existing on-disk `contract.json` files do NOT have `key_scope`/`deprecated`/`deprecated_reason` fields | None — `json.Unmarshal` defaults missing fields to zero values. New fields are additive. Old contracts load cleanly; sync will fill in `key_scope` for upstream-managed endpoints, leave it empty for user-defined ones (acceptable). |
| Live service config | None — no external service holds burrow state | None — verified by reviewing INTEGRATIONS.md. |
| OS-registered state | None — burrow is a CLI, no OS registration | None. |
| Secrets/env vars | New env vars introduced: `BURROW_STREAM_BASE_URL`, `BURROW_STORAGE_BASE_URL`. Existing `BURROW_BASE_URL` and `BURROW_CONTRACT_PATH` semantics unchanged. | Document new env vars in `doctor` output (already covered by CONT-07) and in README (Phase 5). No migration required. |
| Build artifacts / installed packages | None — Go binary is rebuilt per `go install` | None. New `internal/contracts/data/contract.json` ships embedded, not as a separate install artifact. |

**Backwards compatibility note:** Existing user contracts (created via `burrow contracts init` or `import-openapi` before Phase 2) will load with `key_scope=""` on every endpoint. The mismatch warning logic must treat `key_scope=""` as "unknown — don't warn". Tests must include a fixture with no `key_scope` field to verify this.

## Common Pitfalls

### Pitfall 1: `//go:embed` of a missing file fails compilation silently in IDE
**What goes wrong:** During `data/contract.json` authoring, if the file is committed to git but accidentally `.gitignore`d, `go build` fails with `pattern data/contract.json: no matching files found` — but only at build time, not in `gopls`-driven IDE diagnostics.
**Why it happens:** `embed` resolves at compile time; IDE may cache; `.gitignore` is independent of build inclusion.
**How to avoid:** (1) Verify `data/contract.json` is committed (`git ls-files internal/contracts/data/`). (2) Add a CI step `git diff --exit-code internal/contracts/data/contract.json` after maintainer regen to catch unstaged regenerations. (3) The Phase 2 Wave-0 plan should write `data/contract.json` (even with stub content) BEFORE `embedded.go`, so the embed succeeds on first build.
**Warning signs:** `go build ./...` fails; `go test ./internal/contracts/...` fails immediately on collection.

### Pitfall 2: `sync.Once` is package-level state that leaks between tests
**What goes wrong:** Test A triggers the bundled-fallback notice (Once consumed). Test B calls `Resolve` expecting the notice to fire — silent test failure (no notice emitted).
**Why it happens:** `var bundledNoticeOnce sync.Once` is process-global; each test in the same package shares it.
**How to avoid:** (1) Take `*sync.Once` as a `ResolveOpts` field (planner's discretion item from CONTEXT.md effectively becomes a recommendation). (2) Each test allocates a fresh `&sync.Once{}` in setup. (3) For convenience, package-level `Resolve` constructs `&bundledNoticeOnce` if not provided. **Strongly recommend pattern (1).**
**Warning signs:** Notice tests flake based on `-shuffle` order; `go test -run TestNotice -count=2` second pass fails.

### Pitfall 3: `embed` directive comment placement
**What goes wrong:** `//go:embed` must be on the line **immediately above** the variable declaration. A blank line between them silently fails (the directive is ignored, variable is uninitialized).
**Why it happens:** Go directive parser is positional.
**How to avoid:** Add a unit test that asserts `len(BundledRaw()) > 0`. If embed silently fails, this test fails immediately. (TEST-05 already covers this.)
**Warning signs:** `len(bundledContractRaw) == 0` at runtime despite the file existing.

### Pitfall 4: Storage Zone passwords are NOT account API keys
**What goes wrong:** User runs `burrow endpoints call PUT /{storageZoneName}/{path}/{fileName}` with their account API key. Bunny returns 401. User assumes burrow is broken.
**Why it happens:** Bunny's three-key model: account API keys can ONLY hit `api.bunny.net`. Storage Zone passwords can ONLY hit `storage.bunnycdn.com`. Stream Library keys can ONLY hit `video.bunnycdn.com`. This is documented but not enforced at the API gateway with a useful error.
**How to avoid:** Annotate every Storage endpoint in the bundled contract with `key_scope: "storage"` and every Stream endpoint with `key_scope: "stream"`. The mismatch warning at call time tells the user "your account key won't work here — you need a Storage Zone password" before sending the doomed request.
**Warning signs:** Silent 401 from Bunny with no body explanation; user reports "burrow auth is broken".

### Pitfall 5: `--ignore-scope` flag must apply only to a single call
**What goes wrong:** Flag is implemented as a process-level variable shared between subcommands; setting it on `endpoints call` persists across multiple calls in the same shell.
**Why it happens:** Closure capture of a package-level `var` instead of per-invocation flag scope.
**How to avoid:** Declare `callIgnoreScope bool` inside `endpointsCommand(a, deps)` (already the convention — see `callBaseURL`, `callNoAuth`). The flag is reset per invocation by the `cli.Command.Flags` callback. Verify with a test that runs `endpoints call` twice in the same `App` and asserts the warning fires on the second call.
**Warning signs:** Test that runs two consecutive calls fails on the second.

### Pitfall 6: Connectivity probe uses authenticated request and surfaces credential
**What goes wrong:** Probe accidentally uses `bunny.Client.NewRequest`, which adds `AccessKey` header. Doctor output (or a debug log) leaks the key.
**Why it happens:** Reusing `bunny.Client` for probes — convenient, but the client is auth-aware.
**How to avoid:** Build the HEAD request directly with `http.NewRequestWithContext`, NOT via `bunny.Client`. Send through `App.HTTP` (which has retry/rate-limit but no auth header injection). Add a regression test that captures the outgoing request and asserts `req.Header.Get("AccessKey") == ""`.
**Warning signs:** Probe trace shows AccessKey header sent.

### Pitfall 7: Per-service env var spelling drift
**What goes wrong:** Code reads `BURROW_STORAGE_BASE_URL` but doctor and README document `BURROW_STORAGE_URL` (or vice versa).
**Why it happens:** Multiple touchpoints (resolver, doctor, README, CHANGELOG) each spell the var separately.
**How to avoid:** Define the var names as `const` in `internal/bunny/baseurl.go` (`EnvStreamBaseURL = "BURROW_STREAM_BASE_URL"`, `EnvStorageBaseURL = "BURROW_STORAGE_BASE_URL"`). Doctor and resolver both reference the const. README citation can be in a separate phase but the const is the source of truth.
**Warning signs:** `grep -rn 'BURROW_STORAGE' --include='*.go'` returns mismatched literals.

### Pitfall 8: Merge function silently drops `Source` records on conflict
**What goes wrong:** When upstream replaces a local entry, the local `Source` (provenance: "this came from a manual edit at time T") is lost.
**Why it happens:** Merge focuses on endpoints; sources are an afterthought.
**How to avoid:** Specify in the Merge contract: "sources from both contracts are union-merged by URL (existing `UpsertSource` behavior); endpoints follow the documented identity-key rules". Add a test fixture that has a local source not present upstream and asserts it survives.

### Pitfall 9: Storage spec has only 4 ops — bundled contract Storage coverage looks anemic
**What goes wrong:** Maintainer runs the regen pipeline, looks at `contract.json`, sees 4 Storage endpoints, assumes the spec import broke.
**Why it happens:** The Edge Storage API genuinely only has 4 operations (download file, upload file, delete file, list directory). That's the complete documented surface.
**How to avoid:** Document this explicitly in the maintainer regen script comments and in `storage_fallback.json` — both should state "Edge Storage API has 4 documented operations; regional hostnames are 5 (Falkenstein/NY/LA/SG/SYD) but they share the same endpoint paths". The "12 known endpoints" figure in CONTEXT.md should be revised — see Open Question 1.
**Warning signs:** Maintainer asks "is the Storage spec broken?" — answer: no, it's that small.

### Pitfall 10: `key_scope` on user-defined endpoints is an awkward UX
**What goes wrong:** User runs `burrow contracts add-endpoint POST /my/custom/path` (or hand-edits the JSON) without specifying `key_scope`. Mismatch logic warns or doesn't, depending on implementation.
**Why it happens:** Phase 2 doesn't add an explicit `add-endpoint` command (out of scope), but users will hand-edit.
**How to avoid:** Treat `key_scope=""` as "unknown — never warn". Document in `--help` and in the warning message itself: "Note: this endpoint has no key_scope; mismatch detection is skipped". Tests cover the unknown-scope path.

## Code Examples

Verified patterns from official Go documentation.

### Embedding a JSON file
```go
// Source: https://pkg.go.dev/embed (verified 2026-05-04)
package contracts

import _ "embed"

//go:embed data/contract.json
var bundledContractRaw []byte
```

### sync.Once for one-time initialization
```go
// Source: https://pkg.go.dev/sync#Once (verified standard pattern)
var once sync.Once
once.Do(func() {
    // runs at most once across all callers
    fmt.Fprintln(stderr, "Note: ...")
})
```

### sync.WaitGroup + semaphore for bounded fan-out
```go
// Source: https://pkg.go.dev/sync#WaitGroup + standard concurrency pattern
const maxInFlight = 4
sem := make(chan struct{}, maxInFlight)
var wg sync.WaitGroup
for _, item := range items {
    wg.Add(1)
    go func(item Item) {
        defer wg.Done()
        sem <- struct{}{}
        defer func() { <-sem }()
        // ... work ...
    }(item)
}
wg.Wait()
```

### Mock RoundTripper for HTTP tests (existing pattern)
```go
// Source: internal/burrow/http_mock_test.go (in-tree)
type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
    return f(r)
}

app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
    if r.Method == http.MethodHead && r.URL.String() == "https://api.bunny.net" {
        return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(""))}, nil
    }
    return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader(""))}, nil
})}
```

## Bunny.net Spec Inventory (verified live 2026-05-04)

All five OpenAPI specs were fetched live during research; counts and base URLs are exact.

| API | Spec URL | Status | Size | Servers (base URL) | Paths | Operations | Notes |
|-----|----------|--------|------|-------------------|-------|------------|-------|
| Core | `https://core-api-public-docs.b-cdn.net/docs/v3/public.json` | 200 | 387 KB | `https://api.bunny.net` | 73 | 90 | Top-level groups: pullzone (26), videolibrary (14), dnszone (12), storagezone (7), billing (6), apikey, country, purge, region, search, statistics, user |
| Stream | `https://video.bunnycdn.com/openapi/bunnynet-video-api.public.json` | 200 | 134 KB | `https://video.bunnycdn.com` | 20 | 28 | Library/video CRUD, captions, statistics, reencode, repackage, thumbnails |
| Shield | `https://api.bunny.net/shield/docs/v1/swagger.json` | 200 | 246 KB | `https://api.bunny.net` | 41 | 57 | OpenAPI 3.0.4. Access lists, API guardian, bot detection, custom pages, DDoS enums, event logs |
| Compute (Edge Scripting) | `https://core-api-public-docs.b-cdn.net/docs/v3/compute.json` | 200 | 68 KB | `https://api.bunny.net` | 14 | 23 | Script CRUD, deployment keys, variables/secrets, releases |
| Storage | `https://docs.bunny.net/api-reference/storage/openapi.json` | 200 | 13 KB | `https://storage.bunnycdn.com/` | 2 | 4 | **ONLY 4 OPS — that's the complete API.** GET/PUT/DELETE for files, GET for directory list. CONTEXT.md "~12 endpoints" estimate is wrong; the genuine surface is 4 × 5 regional hostnames = 4 paths × 1 contract entry per path. |

**Per-service base URL hostnames (verified):**
| Scope | Production hostname(s) | Notes |
|-------|------------------------|-------|
| `account` | `https://api.bunny.net` | Core, Shield, Compute all share this |
| `stream` | `https://video.bunnycdn.com` | Single global hostname |
| `storage` | `https://storage.bunnycdn.com` (default; Falkenstein region) — also `la.storage.bunnycdn.com`, `ny.storage.bunnycdn.com`, `sg.storage.bunnycdn.com`, `syd.storage.bunnycdn.com` per documented regions | OpenAPI spec hardcodes `storage.bunnycdn.com`; regional hostnames are user-zone-specific; `BURROW_STORAGE_BASE_URL` env var is the right knob for users in non-Falkenstein regions |

**Statistics + DNS coverage:** Both already present in the Core spec (Statistics has 1 path with multiple query options; DNS has 12 paths). No separate spec needed.

**Total bundled contract size estimate:** 90 + 28 + 57 + 23 + 4 = **202 endpoints** if every spec endpoint is included. CONTEXT.md target of "≥80 endpoints" is comfortably exceeded. JSON file size estimate: ~150-250 KB (manageable for `go:embed`; binary size impact negligible).

## Storage Fallback Contract

**Decision: keep the fallback mechanism but adjust the count.** Per CONTEXT.md, fallback exists "in case the Storage spec URL breaks". Today the spec is healthy (HTTP 200 verified), so fallback is purely defensive. Recommend:

```json
// internal/contracts/data/storage_fallback.json
{
  "version": 1,
  "endpoints": [
    {"method": "GET",    "path": "/{storageZoneName}/{path}/{fileName}", "base_url": "https://storage.bunnycdn.com", "key_scope": "storage", "description": "Download file"},
    {"method": "PUT",    "path": "/{storageZoneName}/{path}/{fileName}", "base_url": "https://storage.bunnycdn.com", "key_scope": "storage", "description": "Upload file (Checksum header optional, SHA256 hex uppercase)"},
    {"method": "DELETE", "path": "/{storageZoneName}/{path}/{fileName}", "base_url": "https://storage.bunnycdn.com", "key_scope": "storage", "description": "Delete file"},
    {"method": "GET",    "path": "/{storageZoneName}/{path}/",            "base_url": "https://storage.bunnycdn.com", "key_scope": "storage", "description": "List directory"}
  ]
}
```

Optionally include the regional aliases as additional endpoints (same paths, different base URLs) — but better UX is to leave them as `BURROW_STORAGE_BASE_URL` overrides, otherwise `endpoints list` explodes with duplicates.

**Maintainer pipeline behavior:**
1. Try `https://docs.bunny.net/api-reference/storage/openapi.json`. Success → import into bundled contract.
2. On 4xx/5xx/network failure → load `storage_fallback.json` from disk and merge instead.
3. Either way, all Storage endpoints carry `key_scope: "storage"` (set in the maintainer's curation step, not by the OpenAPI parser — the parser doesn't know about scopes).

## Endpoint struct extension

**Recommended: extend `Endpoint` in place** (not a wrapper). Three new fields, all `omitempty`:

```go
// internal/contracts/contracts.go (modified — additions only)
type Endpoint struct {
    ID          string `json:"id,omitempty"`
    Method      string `json:"method"`
    Path        string `json:"path"`
    BaseURL     string `json:"base_url,omitempty"`
    DocsURL     string `json:"docs_url,omitempty"`
    Description string `json:"description,omitempty"`

    // Phase 2 additions:
    KeyScope         string `json:"key_scope,omitempty"`         // "account" | "storage" | "stream" | ""
    UserDefined      bool   `json:"user_defined,omitempty"`      // true → survives sync without warning
    Deprecated       bool   `json:"deprecated,omitempty"`        // true → was removed upstream; warn on call
    DeprecatedReason string `json:"deprecated_reason,omitempty"` // optional human note
}
```

**Migration:** Loading an old contract (no Phase 2 fields) yields `KeyScope=""`, `UserDefined=false`, `Deprecated=false`. Downstream code MUST treat all three as "unknown" / "default" — already the natural Go zero-value semantics.

**`mergeEndpoint` semantics need updating:** the existing function (line 180 of contracts.go) preserves existing non-empty fields. With Phase 2 it must also preserve `KeyScope`, `UserDefined`, `Deprecated`, `DeprecatedReason` from the incoming endpoint when local was empty. Add to the function body in step.

## Contract Resolution API surface (precise spec)

```go
// internal/contracts/resolution.go (NEW, full surface)

type Source string
const (
    SourceFlag     Source = "flag"
    SourceEnv      Source = "env"
    SourceConfig   Source = "config"
    SourceEmbedded Source = "embedded"
)

type ResolveOpts struct {
    FlagPath    string
    Env         func(string) string  // nil → os.Getenv
    ConfigDir   string
    Stderr      io.Writer            // nil → os.Stderr
    NoticeOnce  *sync.Once           // nil → use package-level once (production); tests pass &sync.Once{}
}

func Resolve(opts ResolveOpts) (Contract, Source, error)

// SearchedPaths returns the on-disk paths that Resolve would consult,
// in order, without actually loading. Useful for doctor output.
func SearchedPaths(opts ResolveOpts) []string
```

**Used by:** `endpoints list/resolve/call`, `contracts show/validate/sync`, `doctor`. Every command that today calls `contracts.Load(defaultContractPath(...))` becomes `contracts.Resolve(...)`.

## Key-Scope Mismatch Detection

**The hard part of CONT-05:** v1 has only one credential (account key). How does `endpoints call` know if the active credential's scope matches the endpoint's scope?

**Recommended approach (simplest workable):**
1. Treat the active credential as `account` scope by default (it's the Bunny "account API key").
2. If `endpoint.KeyScope != "" && endpoint.KeyScope != "account"`, emit the warning unless `--ignore-scope` is set.
3. Warning text:
   ```
   Warning: this endpoint requires a `<scope>` credential, but burrow's active
   credential is your Bunny account API key. The request will likely fail with 401.
   See https://docs.bunny.net/reference/storage-api for storage zone passwords.
   Use --ignore-scope to suppress this warning.
   ```
4. If `endpoint.KeyScope == ""` (empty/unknown — old contract, user-defined entry), **never warn**.
5. If `--no-auth` was set on the call, skip the warning (no credential is being sent — scope is irrelevant).

**Why this works:** It defers the multi-credential-storage problem (CRED-01, v2) without adding scaffolding that would need to be torn out. The warning provides correct guidance for the common case (user with account key tries to upload to storage). When CRED-01 lands in v2, the logic upgrades to "compare endpoint.KeyScope with the resolved credential's scope" and the warning becomes more accurate; today's behavior remains a strict subset of the future behavior.

**Unit test:** Pass an Endpoint with `KeyScope="storage"`, an account-style credential, and assert the warning is on stderr; with `--ignore-scope=true`, assert it isn't.

## Doctor Connectivity Probe Set

| Base URL | Reason |
|----------|--------|
| `https://api.bunny.net` | Default for `account` scope (Core, Shield, Compute) |
| `https://video.bunnycdn.com` | Default for `stream` scope |
| `https://storage.bunnycdn.com` | Default for `storage` scope (Falkenstein region) |

**Optional fourth probe:** if `BURROW_STORAGE_BASE_URL` is set to a regional override (e.g., `la.storage.bunnycdn.com`), also probe that hostname. Implement as: collect the URL set as `[default API, default stream, default storage] + [overrides from env vars if set and distinct]`, dedupe, probe.

**Probe accepts as "up":** any HTTP response with status 200-499. (5xx, network error, timeout = down.)
- `https://api.bunny.net` will likely return 401 on HEAD `/` — that's still "up" by this definition.
- `https://video.bunnycdn.com` will return 404 on `/` — "up".
- `https://storage.bunnycdn.com` returns 400 on `/` — "up".

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | Build + test | ✓ | go 1.21 (per go.mod) | — |
| `git` | Maintainer regen workflow (commit `data/contract.json`) | ✓ (assumed; Phase 1 used it) | — | — |
| `curl` (or any HTTP client) | Maintainer regen of bundled contract | ✓ | — | `wget` or `burrow contracts import-openapi --url ...` itself |
| Network access to `core-api-public-docs.b-cdn.net`, `video.bunnycdn.com`, `api.bunny.net`, `docs.bunny.net` | Maintainer regen ONLY (not user runtime) | ✓ (verified live 2026-05-04) | — | `storage_fallback.json` for Storage spec specifically |

**Missing dependencies with no fallback:** None.

**Missing dependencies with fallback:** Storage spec network failure → `storage_fallback.json` in repo.

**End-user runtime dependencies:** None beyond the binary itself. `go:embed` ships everything. Zero network required for `burrow endpoints list` or `burrow doctor` (without connectivity probe). Connectivity probe needs network — but is opt-out-able if a `--no-network` flag is added (planner's discretion; not a CONT-07 requirement).

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go `testing` package (stdlib, version pinned to Go 1.21) |
| Config file | None — tests configured via `go test ./...` |
| Quick run command | `go test ./internal/contracts/... ./internal/bunny/...` |
| Full suite command | `go test -count=1 -race ./...` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| CONT-01 | Bundled contract embedded; non-empty; covers PullZone, Storage, Stream, Statistics, Purge, DNS | unit | `go test -run TestBundled_HasExpectedGroups ./internal/contracts/...` | ❌ Wave 0 |
| CONT-02 | Bundled contract authored from OpenAPI specs (provenance recorded in `Sources`) | fixture | `go test -run TestBundled_HasOpenAPIProvenance ./internal/contracts/...` | ❌ Wave 0 |
| CONT-03 | Layered resolution: flag → env → config → embedded; one-time stderr notice | unit + integration | `go test -run TestResolve_ ./internal/contracts/...` (5+ subtests for chain ordering, fallback notice, Once semantics) | ❌ Wave 0 |
| CONT-04 | Sync MERGES (never replaces); user_defined preserved; conflicts warn; deprecated marker on removed-upstream | unit + integration | `go test -run TestMerge_ ./internal/contracts/...` + `go test -run TestContracts_Sync_ ./internal/burrow/...` | ❌ Wave 0 |
| CONT-05 | Bundled endpoint has `key_scope`; mismatch warns at call; `--ignore-scope` suppresses | unit + integration | `go test -run TestEndpoints_Call_KeyScopeMismatch ./internal/burrow/...` (3 subtests: warn-default, suppress-with-flag, no-warn-when-empty-scope) | ❌ Wave 0 |
| CONT-06 | Per-service env vars override; full precedence chain | unit | `go test -run TestBaseURLFor_ ./internal/bunny/...` (table-driven, 8+ rows for chain combinations) | ❌ Wave 0 |
| CONT-07 | Doctor reports contract source, connectivity per base URL, validation status | integration | `go test -run TestDoctor_ContractSource\|TestDoctor_Connectivity\|TestDoctor_ContractValidation ./internal/burrow/...` (3 tests) | ❌ Wave 0 |
| TEST-05 | embedded.go: bundled contract non-empty, parses, has expected groups | unit | `go test -run TestBundled_ ./internal/contracts/...` (4 subtests: non-empty, parses, groups, BundledRaw round-trip) | ❌ Wave 0 |
| TEST-09 | sync preserves user_defined: true through a sync that would otherwise rewrite | integration | `go test -run TestContracts_Sync_PreservesUserDefined ./internal/burrow/...` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `go test -count=1 -race ./internal/contracts/... ./internal/bunny/... ./internal/burrow/... ./internal/openapi/...` — touches every Phase 2 surface; ~3-5s on a modern machine.
- **Per wave merge:** `go test -count=1 -race ./...` — full repo, ~10s.
- **Phase gate:** `go test -count=1 -race ./...` PASS + `go vet ./...` clean + `gofmt -l .` empty + `go build ./...` clean before `/gsd:verify-work`.

### Wave 0 Gaps

Test scaffolds that must be created before implementation begins (RED tests pinning the Phase 2 contract):

- [ ] `internal/contracts/embedded_test.go` — covers TEST-05 (bundled non-empty, parses, has expected groups: PullZone, StorageZone, Stream, Statistics, Purge, DNS)
- [ ] `internal/contracts/resolution_test.go` — covers CONT-03 (4-step chain + sync.Once notice — recommended pattern uses per-test `&sync.Once{}` to avoid cross-test leakage)
- [ ] `internal/contracts/contracts_test.go` (extend) — adds TestMerge_* tables for CONT-04 + tests for new Endpoint fields' JSON round-trip (omitempty behavior)
- [ ] `internal/bunny/baseurl_test.go` — covers CONT-06 (table-driven precedence chain, 8+ rows)
- [ ] `internal/burrow/endpoints_cmd_test.go` (extend) — adds TestEndpoints_Call_KeyScopeMismatch (3 subtests) for CONT-05
- [ ] `internal/burrow/contracts_sync_test.go` (extend) — adds TestContracts_Sync_PreservesUserDefined for TEST-09; adds TestContracts_Sync_DeprecatedMarker for CONT-04 deprecation behavior
- [ ] `internal/burrow/doctor_cmd_test.go` (extend) — adds TestDoctor_ContractSource, TestDoctor_Connectivity (mock RoundTripper returning mixed 200/400/timeout/5xx), TestDoctor_ContractValidationFailure for CONT-07
- [ ] `internal/contracts/testdata/test_contract.json` — small fixture (4-6 endpoints, all 3 scopes); avoids depending on bundled file in unit tests
- [ ] `internal/contracts/testdata/contract_with_user_defined.json` — fixture for TEST-09
- [ ] `internal/contracts/testdata/openapi_spec_pullzone.json` — small spec fixture (3-4 ops) for `import-openapi --merge` test
- [ ] `internal/contracts/data/contract.json` — placeholder content (1-2 stub endpoints) so `//go:embed` succeeds before the maintainer regen step in a later wave
- [ ] `internal/contracts/data/storage_fallback.json` — the 4-endpoint Storage fallback; commit early so the maintainer regen pipeline can use it

**Framework install:** None — Go testing is already in use.

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Single-credential model with no scope awareness | `key_scope` annotations + warning on mismatch (Phase 2) | This phase | Closes silent-401 trap; sets up CRED-01 (v2) |
| `contracts sync` REPLACES contract | `contracts sync` MERGES contract; deprecated markers | This phase (CONT-04) | User edits survive sync; backward-compatible for old contracts |
| `endpoints call` uses single global base URL | Per-service base URL with 5-step precedence chain | This phase (CONT-06) | Stream/Storage callable without overriding global config |
| Bunny's HTML-scrape-only sync (Phase 1's `contracts sync` walks ReadMe SSR + delegates to `import-openapi`) | OpenAPI specs as primary input; HTML scrape kept as supplemental | This phase | Authoring is reproducible from official Bunny specs (Jan 2026) |
| No bundled contract — fresh install requires `contracts sync` to be useful | Embedded `data/contract.json` works immediately (CONT-01/03) | This phase | First-run UX dramatically improved |

**Deprecated/outdated:**
- The "12 known Storage endpoints" estimate in CONTEXT.md — Storage actually has 4 documented operations; revise.
- The relative-path Storage spec URL in STACK.md — no longer a concern; the URL `https://docs.bunny.net/api-reference/storage/openapi.json` resolves cleanly.

## Open Questions

1. **CONTEXT.md Storage count drift — "manually-curated set of ~12 known Storage Zone endpoints"**
   - What we know: Edge Storage API has exactly 4 documented operations (download/upload/delete file + list directory). The OpenAPI spec at the documented URL contains exactly these 4 ops. Verified live.
   - What's unclear: Whether the "12" figure was meant to include regional hostnames (4 ops × 5 regions = 20), variant-with-checksum-header pseudo-operations, or simply an over-estimate from project planning.
   - Recommendation: **Plan for 4 endpoints in `storage_fallback.json`**, with optional regional aliases via `BURROW_STORAGE_BASE_URL` env var (no need to multiply contract entries). Update CONTEXT.md (or note in plan) that the actual surface is 4. Total bundled endpoint count remains comfortably above CONT-01's "≥80" target (~200 from all 5 specs combined).

2. **Maintainer regen workflow location**
   - What we know: Locked decision says maintainer commits `internal/contracts/data/contract.json` directly.
   - What's unclear: Whether the regen pipeline (download 5 specs → import-openapi each → curate scopes → write JSON) lives as (a) a Makefile target (`make regen-contract`), (b) a separate script in `scripts/`, or (c) is fully manual.
   - Recommendation: Planner picks. **Suggest: a small `Makefile` target `regen-bundled-contract` invoking a `scripts/regen_bundled_contract.sh` that runs `burrow contracts import-openapi --merge` for each spec, then `jq` annotates `key_scope` from a static map.** Reproducible by any maintainer, reviewable in PRs, no commit-hook magic. Document in CONTRIBUTING.md (Phase 5).

3. **Should `--stream-base-url`/`--storage-base-url` flags be added?**
   - What we know: CONTEXT.md lists this as Claude's discretion ("recommended yes for symmetry, but planner may scope to env-only if the flag surface bloats").
   - What's unclear: Whether the planner finds the additional 2 flags + their tests cost-justified.
   - Recommendation: **Skip the per-service flags for Phase 2.** Reasoning: (a) `--base-url` already exists and overrides everything; (b) env vars are CI-friendly and shell-friendly; (c) in practice users rarely flip per-call between Stream and Storage in the same shell session — they tend to set the env var once. Add the flags in Phase 3 if real usage shows demand.

4. **`bundledNoticeOnce` reset for tests — package-level vs per-call**
   - What we know: `sync.Once` is package-global by nature.
   - What's unclear: Best ergonomics for tests that need to verify the notice fires.
   - Recommendation: **Take `*sync.Once` as a `ResolveOpts` field** so tests pass `&sync.Once{}` per case. Production code passes a package-level `sync.Once` (or nil — `Resolve` defaults). Documented in pitfall #2.

## Sources

### Primary (HIGH confidence)
- `https://docs.bunny.net/openapi` — Bunny's published index of OpenAPI spec URLs (verified 2026-05-04)
- `https://docs.bunny.net/api-reference/storage/openapi.json` — Storage spec, HTTP 200, 13 KB (verified 2026-05-04)
- `https://core-api-public-docs.b-cdn.net/docs/v3/public.json` — Core spec, HTTP 200, 387 KB (verified 2026-05-04)
- `https://core-api-public-docs.b-cdn.net/docs/v3/compute.json` — Compute spec, HTTP 200, 68 KB (verified 2026-05-04)
- `https://api.bunny.net/shield/docs/v1/swagger.json` — Shield spec, HTTP 200, 246 KB (verified 2026-05-04)
- `https://video.bunnycdn.com/openapi/bunnynet-video-api.public.json` — Stream spec, HTTP 200, 134 KB (verified 2026-05-04)
- `https://pkg.go.dev/embed` — `//go:embed` directive semantics, Go 1.16+
- `https://pkg.go.dev/sync#Once` — sync.Once semantics
- `https://pkg.go.dev/sync#WaitGroup` — sync.WaitGroup semantics
- In-tree: `/home/sandwich/Develop/burrow/internal/contracts/contracts.go` — `Contract`/`Endpoint`/`UpsertEndpoints`/`Save`/`Load` (read directly)
- In-tree: `/home/sandwich/Develop/burrow/internal/openapi/openapi.go` — verified handles all 5 Bunny spec formats (read directly)
- In-tree: `/home/sandwich/Develop/burrow/internal/burrow/contracts_cmd.go` — existing `contracts sync` calls `UpsertEndpoints` not a merge function (read directly; line 379)
- In-tree: `/home/sandwich/Develop/burrow/internal/burrow/endpoints_cmd.go` — existing `endpoints call` flag set, base URL resolution at line 200-231 (read directly)
- In-tree: `/home/sandwich/Develop/burrow/internal/burrow/doctor_cmd.go` — existing doctor format, Phase 1 already wired (read directly)
- In-tree: `/home/sandwich/Develop/burrow/internal/bunny/client.go` — `NewRequest` signature, `AccessKey` header injection (read directly)
- In-tree: `/home/sandwich/Develop/burrow/internal/burrow/app.go` — `App.HTTP` wired through `httputil.NewTransport` (read directly; Phase 1 outcome)

### Secondary (MEDIUM confidence)
- `https://docs.bunny.net/reference/storage-api` — narrative overview of Storage API; confirms 4-op surface
- Storage spec `info.description` field — explicitly lists 5 regional storage hostnames (Falkenstein/NY/LA/SG/SYD)
- Bunny three-key model — confirmed in earlier project research (`.planning/research/SUMMARY.md`); consistent with verified spec base URLs

### Tertiary (LOW confidence — not load-bearing)
- None — all critical claims are verified by direct file reads or live HTTP fetches.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — every choice is stdlib, every spec URL verified live
- Architecture: HIGH — code surfaces read directly; existing patterns (`UpsertEndpoints`, mock RoundTripper, atomic save) are well-documented and battle-tested in tree
- Pitfalls: HIGH — most pitfalls verified by direct code reads or known Go idioms; pitfall #4 (Bunny three-key) was already a project-research finding now reconfirmed against current spec base URLs

**Research date:** 2026-05-04
**Valid until:** 2026-06-04 (30 days for stable surface; specs are versioned and Bunny rarely breaks URLs without redirects, but re-verify spec URLs if regen happens after this date)
