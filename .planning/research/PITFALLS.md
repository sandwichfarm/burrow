# Pitfalls Research

**Domain:** Public-OSS Go CLI v1 — Bunny.net integration
**Researched:** 2026-05-03
**Confidence:** MEDIUM-HIGH (Bunny quirks: MEDIUM; Go/goreleaser patterns: HIGH; credential store: HIGH)

> **Scope note:** This document extends `.planning/codebase/CONCERNS.md`. Concerns already catalogued there
> (unbounded ReadAll, brittle SSR parsing, contract sync depth, retry-on-4xx, race conditions on queue
> file) are not repeated here. This file covers the public-OSS launch surface, Bunny.net integration
> specifics, release infrastructure, credential portability, output contracts, and OSS hygiene — topics
> the codebase audit did not address.

---

## Critical Pitfalls

### Pitfall 1: Bunny.net Three-Key Confusion — Wrong Key Sent to Wrong Endpoint

**What goes wrong:**
Bunny.net has three distinct API key types that all use the same HTTP header name (`AccessKey`) but
have completely different scopes and are not interchangeable:
- **Account API key** — authenticates the main REST API at `api.bunny.net`
- **Storage zone password** — authenticates the Edge Storage HTTP API for a specific zone; using the
  account key here results in silent 401s or 403s with confusing error messages
- **Stream library key** — authenticates the Stream API at `video.bunnycdn.com`; it is
  per-library, not per-account

The CLI currently stores exactly one credential (`bunny_api_key`) and uses it for every request
regardless of the target host. A user who stores their account key will get auth failures on
storage-zone and stream endpoints with no diagnostic explaining which key is needed.

**Why it happens:**
The Bunny.net documentation uses "AccessKey" and "password" interchangeably across products. The
header name is identical across all three; the only difference is the value. Developers testing
against the main API never hit the discrepancy until they try a storage or stream call.

**How to avoid:**
- In `burrow doctor --check-auth`, distinguish which key type is being tested and which endpoint it
  applies to — print a clear note that storage and stream operations require separate credentials.
- In the bundled `contracts/contract.json`, annotate each endpoint's `base_url` with a
  `key_scope` field (e.g., `"account"`, `"storage-zone"`, `"stream-library"`) so the CLI can warn
  when the stored key type does not match the target endpoint scope.
- `burrow auth login` should accept a `--key-type` flag and store multiple named credentials
  (post-v1 enhancement path), or at minimum emit a documented warning at login time.

**Warning signs:**
- `401 Unauthorized` from `storage.bunnycdn.com` or `video.bunnycdn.com` when the account key is
  configured — but no error from `api.bunny.net` calls
- User reports of "it works for pullzone but not storage"
- `burrow api GET /storage/...` succeeds locally (wrong test endpoint) but fails against real zone

**Phase to address:** Stability / contract bundling phase
**Severity:** Release-blocker

---

### Pitfall 2: Retry on Non-Idempotent Verbs

**What goes wrong:**
The existing `shouldRetryFetch` function in `contracts_cmd.go` (lines 390–403) retries on network
errors without checking the HTTP method. When the same pattern is used (or copy-pasted) for the
generic `api` command, a POST or DELETE that partially succeeded will be retried, causing duplicate
resource creation or double-deletion. This is especially dangerous for:
- `POST /pullzone` — creates a new zone on every retry
- `DELETE /pullzone/{id}` — deletes an already-deleted resource (returns a 404 that may then itself
  trigger a retry)
- `POST /purge` — mostly idempotent in effect but still fires redundant CDN invalidations

**Why it happens:**
Retry logic written for document-fetching (where GET is the only verb) gets generalized to all HTTP
calls without auditing idempotency. Go's `http.Client` does not auto-retry by design; developers
who add retry wrappers often forget to gate on method.

**How to avoid:**
In any retry wrapper, gate retries on: `method == GET || method == HEAD || method == OPTIONS`.
For PUT (idempotent by spec), allow retries but log a warning. For POST and DELETE, do not retry
automatically — surface the error and let the user re-run explicitly.
```go
func isRetryable(method string, statusCode int) bool {
    switch strings.ToUpper(method) {
    case http.MethodGet, http.MethodHead, http.MethodOptions:
        return statusCode >= 500 || statusCode == 429
    default:
        return false // POST, DELETE, PATCH: never auto-retry
    }
}
```

**Warning signs:**
- Duplicate pull zones appearing after a flaky network run
- `burrow api DELETE ...` returning 404 after a timeout (silent double-delete)
- CI pipelines showing successful runs that created extra resources

**Phase to address:** Stability phase (rate-limit + retry work)
**Severity:** Release-blocker

---

### Pitfall 3: 429 Without Retry-After Handling — Retry Storm

**What goes wrong:**
If `contracts sync` (or future `burrow api` bulk operations) receives a `429 Too Many Requests`
without a `Retry-After` header, and the retry code uses fixed or random backoff, all concurrent CLI
instances (e.g., in CI) will retry at similar times, producing a thundering herd. Conversely, if
the `Retry-After` header IS present and is ignored, the client may retry before the server is
ready, consuming its quota again immediately.

Bunny.net's Edge Storage API applies limits per-server and per-IP (100 concurrent connections).
The main API rate-limit specifics are not fully documented, but 429 responses have been observed by
community users.

**Why it happens:**
Developers implement fixed-delay retry ("wait 1 second, try again") or pure exponential backoff
without jitter. Neither correctly handles `Retry-After`. Multiple simultaneous invocations (CI
matrix runs) all hit the limit at the same time and all back off by the same computed amount.

**How to avoid:**
```go
func retryDelay(resp *http.Response, attempt int) time.Duration {
    if resp != nil {
        if ra := resp.Header.Get("Retry-After"); ra != "" {
            if secs, err := strconv.Atoi(ra); err == nil {
                return time.Duration(secs) * time.Second
            }
        }
    }
    // Full jitter: sleep = random(0, min(cap, base * 2^attempt))
    cap := 60 * time.Second
    base := 500 * time.Millisecond
    ceiling := min(cap, base * (1 << attempt))
    return time.Duration(rand.Int63n(int64(ceiling)))
}
```
Apply this in `contracts_cmd.go`'s retry loop and in any future generic retry wrapper used by
`burrow api`.

**Warning signs:**
- `429` errors appear in rapid succession during `contracts sync` on a fresh run
- CI logs show retry attempts all sleeping the same duration
- Bunny docs return `429` without a `Retry-After` header (confirmed in community reports)

**Phase to address:** Stability phase (rate-limit + retry work)
**Severity:** Release-blocker

---

### Pitfall 4: Credential Store Silent Fallback to Plaintext File in Headless Environments

**What goes wrong:**
On headless Linux (CI, Docker containers, server installs without a D-Bus session), `secret-tool`
fails with `GDBus.Error:org.freedesktop.DBus.Error.ServiceUnknown: The name is not activatable`.
The current code silently falls back to the plaintext file store (`credentials.json` with 0o600
permissions). The user never sees a warning, believes they're using secure storage, and their API
key is on disk in cleartext.

This is a known confirmed bug in libsecret (`Bug #1420914`) and is not fixable by the CLI — it is
a system-level limitation. The fallback itself is correct behavior; the silent failure is not.

**Why it happens:**
The credential manager waterfall tries each backend and moves to the next on error. The final
fallback (file) always succeeds, so no error is surfaced. Users running in Docker or on a remote
server have no desktop environment and will always hit this path.

**How to avoid:**
- When the file store is selected as the active backend (not as the forced choice via
  `BURROW_CREDENTIAL_STORE=file`), emit a warning to stderr:
  ```
  Warning: no system credential store available (secret-tool not accessible). API key stored
  in plaintext at ~/.config/burrow/credentials.json. Set BURROW_API_KEY env var in CI to
  avoid this.
  ```
- `burrow doctor` should explicitly report which credential backend is active and flag file-store
  as a security warning with a non-zero exit code when `--check-auth` is used.
- Document the correct CI pattern prominently: use `BUNNY_API_KEY` env var in CI; never rely on
  credential stores in automated environments.

**Warning signs:**
- `burrow auth status` shows "file" store without user having set `BURROW_CREDENTIAL_STORE=file`
- User runs `burrow auth login` in a Docker container and does not see a warning
- `ls -la ~/.config/burrow/credentials.json` exists with readable content after login

**Phase to address:** Stability / credential hardening phase
**Severity:** Release-blocker

---

### Pitfall 5: macOS Keychain Blocking in CI (macos runner in GitHub Actions)

**What goes wrong:**
When `burrow auth login` or any credential resolution runs on a macOS GitHub Actions runner,
the macOS Keychain requires an interactive session to unlock. Without it, the `security` CLI
command blocks or returns `errSecInteractionNotAllowed`. The CI job hangs or fails with a
cryptic Keychain error rather than a clear "use env var instead" message.

The GitHub Actions `macos-latest` runner's default Keychain is locked; `security unlock-keychain`
requires the password, which is not available in standard CI setup.

**Why it happens:**
macOS Keychain is designed for interactive desktop sessions. The `security` binary used by the
current `keychain_store.go` implementation does not detect non-interactive context before
attempting the operation.

**How to avoid:**
- Before invoking the `security` command, check for an interactive session:
  ```go
  // If running in CI (detected via CI=true, GITHUB_ACTIONS=true, or similar),
  // skip keychain and use env var path immediately.
  if os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true" {
      return "", ErrNoInteractiveSession
  }
  ```
- The CI guidance in README and `burrow doctor` output must explicitly state: "In CI, always use
  `BUNNY_API_KEY` environment variable. Never run `burrow auth login` in a CI job."

**Warning signs:**
- macOS CI jobs hang for 30+ seconds then time out with no useful error
- `security: SecKeychainCopySearchList` errors in CI logs

**Phase to address:** Stability / credential hardening phase
**Severity:** Release-blocker (for macOS CI users)

---

### Pitfall 6: goreleaser `--version` Output Doesn't Match Git Tag

**What goes wrong:**
The binary reports a version string that does not match the GitHub release tag. This happens when:
1. The `main.version` `ldflags` variable path changes (e.g., package refactor moves the `Version`
   variable) without updating `.goreleaser.yaml`
2. The binary is built locally without goreleaser (`go build`) — it reports `dev` or empty string
3. The Homebrew formula caches the binary hash for an old tag and the formula isn't updated

Result: `burrow --version` outputs `dev` or a stale version; users can't verify what they installed.

**Why it happens:**
goreleaser injects version via `-ldflags "-X main.version={{.Version}}"`. If the symbol path is
wrong (e.g., the variable moved to `cmd/burrow/version.go` under package `main` vs `internal/`),
injection silently fails — no build error, just empty string at runtime.

**How to avoid:**
- Define the version variable in exactly one place in `package main` (`cmd/burrow/main.go` or a
  sibling `version.go`) and never move it without updating `.goreleaser.yaml` simultaneously.
- Add a CI check: build the binary via goreleaser and assert `./burrow --version` matches
  `$GITHUB_REF_NAME` (or whatever tag triggered the run).
- Add `dist/` to `.gitignore` — goreleaser's git-state check fails if `dist/` is untracked.
- The Homebrew tap formula must be auto-updated by goreleaser (via `brews:` stanza) rather than
  manually maintained, to prevent formula/binary hash drift.

**Warning signs:**
- `burrow --version` outputs empty string or `dev` in a release binary
- goreleaser exits with "git is in a dirty state" because `dist/` is untracked
- Homebrew `brew upgrade burrow` installs a binary whose `--version` does not match the formula
  version field

**Phase to address:** Release infrastructure phase
**Severity:** Release-blocker

---

### Pitfall 7: Supply Chain Risk — Missing Checksums or Unsigned Releases

**What goes wrong:**
A GitHub release without a `checksums.txt` file (SHA256) allows a compromised CDN or MITM to
swap the binary. Without cosign signatures or GitHub attestations, there is no way for a user to
verify the binary came from the CI build that produced it. Homebrew formulas that reference a
direct binary URL (not the checksum-verified archive) are silently vulnerable.

**Why it happens:**
The default goreleaser config generates a checksum file but developers either disable it for
simplicity or forget to include it in the release asset list. SBOM generation is off by default.

**How to avoid:**
Minimum v1 bar:
```yaml
# .goreleaser.yaml
checksum:
  name_template: "checksums.txt"
  algorithm: sha256

signs:
  - artifacts: checksum
    cmd: cosign
    args:
      - "sign-blob"
      - "--oidc-issuer=https://token.actions.githubusercontent.com"
      - "--output-certificate=${certificate}"
      - "--output-signature=${signature}"
      - "${artifact}"
      - "--yes"
```
The Homebrew formula generated by goreleaser's `brews:` stanza automatically embeds the SHA256
of the archive; do not override this with a manually specified URL.

**Warning signs:**
- GitHub release page shows no `checksums.txt` asset
- `cosign verify-blob` has no certificate to verify against
- Homebrew formula has `sha256 "abc..."` that was manually copy-pasted

**Phase to address:** Release infrastructure phase
**Severity:** Important

---

### Pitfall 8: Shell Completions That Trigger Network Calls on Tab-Press

**What goes wrong:**
Dynamic completions for `burrow endpoints call <TAB>` (completing endpoint paths from the local
contract) or `burrow api <METHOD> <TAB>` (completing paths) may be implemented by invoking the
binary with `__complete` — which is fine. But if the completion handler resolves credentials
(e.g., calls the credential store to verify auth) or makes any network call to discover endpoints,
every tab-press incurs that latency. Users on flaky networks see 2–5 second hangs on tab.

**Why it happens:**
Cobra's `ValidArgsFunction` is called with the full CLI context, which may trigger initialization
logic (credential resolution, config file loading, HTTP client setup) that was not designed to be
fast or offline-capable. Dynamic completion from a live API call ("show me current pull zones") is
particularly tempting but always wrong at tab-press time.

**How to avoid:**
- Completions for endpoint paths MUST read only the local contract file — no network, no credential
  resolution.
- Add a guard at the top of any `ValidArgsFunction`:
  ```go
  func completeEndpointPaths(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
      // NEVER make network calls here. Read local contract only.
      contract, err := contracts.LoadLocal()
      if err != nil {
          return nil, cobra.ShellCompDirectiveError
      }
      // filter contract.Endpoints by toComplete prefix
      ...
  }
  ```
- If credential errors happen during `__complete` invocation, they must be suppressed (return
  `cobra.ShellCompDirectiveError`) rather than printed to stderr — stderr during completion
  appears as garbled text in the user's terminal prompt.

**Warning signs:**
- Tab-completion takes more than 200ms (benchmark: `time burrow __complete endpoints call ""`)
- Credential error messages appear as garbage in the shell prompt after pressing tab
- Users report "burrow completion breaks my shell" — almost always stderr leaking from `__complete`

**Phase to address:** UX polish / shell completions phase
**Severity:** Important

---

### Pitfall 9: `--output json` Mixing JSON on stdout with Diagnostic Text on stderr

**What goes wrong:**
When `--output json` is specified, any diagnostic messages written to stderr (warnings, progress,
deprecation notices) are fine — they go to a different fd. But if ANY non-JSON text is written
to stdout (e.g., a "Done." line at the end, a progress spinner that wasn't suppressed, or a
`fmt.Println` debug line left in) the output is no longer valid JSON. Scripts that pipe to `jq`
fail with `parse error: Invalid numeric literal at EOF`.

A related issue: table output that calls `tabwriter.Writer.Flush()` and then `fmt.Println()`
afterward writes the flush to one buffer and the trailing newline to raw stdout, sometimes
producing interleaved output when the terminal is narrow.

**Why it happens:**
Diagnostic output is added incrementally during development — each individual addition seems
harmless — until combined they corrupt the structured output. Go's `tabwriter` computes column
widths based on Unicode code point count, not display width, so CJK characters (2-column wide)
break alignment on terminals and in piped output.

**How to avoid:**
- Define a strict output contract early: in `--output json` mode, stdout contains ONLY the JSON
  document (one object or array) terminated by exactly one newline. All diagnostics go to stderr.
- Add a test that pipes `burrow <command> --output json` through `json.Valid()` for every read
  command with `--output json`.
- For table output, use a library that correctly handles Unicode display widths (e.g.,
  `github.com/mattn/go-runewidth`) rather than relying on `tabwriter` alone.
- TSV output (for piping) must never include header rows when `--no-headers` is set; make this
  the default for TSV mode.

**Warning signs:**
- `burrow endpoints list --output json | jq .` exits non-zero
- Table columns misalign when endpoint paths contain Unicode characters
- A `fmt.Println` call exists anywhere in a code path gated behind `--output json`

**Phase to address:** UX polish / output format phase
**Severity:** Important

---

### Pitfall 10: Bundled Contract Clobbering User-Added Entries on Sync

**What goes wrong:**
`contracts sync` fetches the Bunny docs, rebuilds the contract, and writes it. If a user has
added custom endpoints to their local `contract.json` (e.g., for a private API zone), those
entries are overwritten by the next sync. The user has no warning and no diff — their additions
are gone.

Additionally, if the embedded `contracts/contract.json` (compiled into the binary via `go:embed`)
is auto-synced at startup or on first run, users who have already run a custom sync against their
own docs URL lose their version silently.

**Why it happens:**
The sync code replaces the `endpoints` array wholesale rather than merging. The embedded contract
is intended as a "starter" but the upgrade path from embedded to user-managed is not defined.

**How to avoid:**
- Sync MUST perform a merge, not a replace. Strategy:
  - Endpoints from the live sync with an `id` that matches an existing user entry: update only
    fields that differ and were not user-modified (e.g., update `description` but not `path` if
    user changed it).
  - Endpoints in the live sync that are NEW: add.
  - Endpoints that exist locally but NOT in the live sync: keep (user-added), emit a warning.
- Add a `"user_defined": true` field to contract endpoints to distinguish user-added entries.
- `contracts sync --dry-run` (already tracked as missing feature in CONCERNS.md) becomes critical
  for this merge strategy — users must be able to see what will change.
- The embedded contract must never be silently synced at runtime. It is a bootstrap-only default;
  `contracts sync` is always an explicit user action.

**Warning signs:**
- User reports "my custom endpoints disappeared after upgrading"
- `contracts sync` overwrites a modified `contract.json` with no diff shown
- `burrow endpoints list` returns fewer endpoints than expected after sync

**Phase to address:** Contract / embedded bundling phase
**Severity:** Release-blocker (for any user who customizes their contract)

---

### Pitfall 11: Missing SECURITY.md Leads to Public CVE Disclosure Without Coordination

**What goes wrong:**
Without a `SECURITY.md` file, security researchers who find a vulnerability in burrow have no
private disclosure channel. They report it publicly via a GitHub issue (or via a CVE request
directly to Mitre). The result: a public CVE referencing the tool before a patch is available,
users on the pre-patch version are exposed, and the maintainer is in reactive mode.

For a CLI that handles API keys, the attack surface is real: credential store bypass, response body
injection, SSRF via user-supplied URLs in `contracts import-openapi --url`.

**Why it happens:**
SECURITY.md is overlooked in the OSS hygiene checklist because it feels like a future problem.
GitHub's "Security" tab remains incomplete until explicitly configured.

**How to avoid:**
- Add `SECURITY.md` before the first public tag. Minimum content:
  ```markdown
  ## Reporting a Vulnerability
  Email security@<domain> or use GitHub's private vulnerability reporting:
  https://github.com/sandwich/burrow/security/advisories/new
  Do not file public issues for security vulnerabilities.
  Response time: best effort within 7 days.
  ```
- Enable GitHub private security advisory reporting in repo settings.
- Add `govulncheck` to CI (`go install golang.org/x/vuln/cmd/govulncheck@latest &&
  govulncheck ./...`) — catches known CVEs in the dependency tree before release.

**Warning signs:**
- A public GitHub issue titled "Security:" or "Vulnerability:" is opened
- `govulncheck` is not in CI
- `SECURITY.md` does not exist at time of first tagged release

**Phase to address:** OSS hygiene phase (before first public tag)
**Severity:** Important

---

### Pitfall 12: License Omission or Copyleft Contamination

**What goes wrong:**
Two failure modes:
1. No `LICENSE` file at time of first tagged release — GitHub shows "No license" which causes
   enterprise users to immediately skip the project (their legal teams block unlicensed deps).
2. A build-time dependency (even a tool, not a runtime dep) that uses a copyleft license (GPL,
   AGPL) contaminates the release if the tool's output is included in the binary. Example:
   generating code with a GPL-licensed tool whose generated output is considered a derivative work.

burrow currently has zero runtime deps (pure stdlib). Build deps (goreleaser itself, golangci-lint)
are Apache-2.0 and are not linked into the binary, so contamination risk is LOW for the current
setup. Risk increases if any future dep uses CGo or includes generated code.

**Why it happens:**
License selection is deferred as "not urgent." Build tooling licenses are not checked because
"it's just a tool, not a runtime dep."

**How to avoid:**
- Choose and commit `LICENSE` (MIT or Apache-2.0 recommended for a Go CLI) before pushing the
  first public tag.
- Run `go-licenses check ./...` in CI to detect any future dep with incompatible license.
  ```bash
  go install github.com/google/go-licenses@latest
  go-licenses check ./... --allowed_licenses=MIT,Apache-2.0,BSD-2-Clause,BSD-3-Clause,ISC
  ```
- The `go.sum` file must be committed — required for reproducible builds and supply-chain
  verification.

**Warning signs:**
- GitHub repo shows "No license" badge on the repository page
- A future `go.mod` `require` line adds a dep without checking its license
- `go-licenses` is not in CI

**Phase to address:** OSS hygiene phase (before first public tag)
**Severity:** Release-blocker

---

### Pitfall 13: Stream API Base URL Hardcoded in Contract vs Configurable

**What goes wrong:**
The Stream API at `video.bunnycdn.com` is a different service from `api.bunny.net`. The contract
format already supports per-endpoint `base_url`, but if the bundled contract hard-codes
`video.bunnycdn.com` without a mechanism to override it via `BURROW_BASE_URL`, users with
custom stream API configurations (e.g., private label setups, regional endpoints) can't override it.
Conversely, if `BURROW_BASE_URL` overrides ALL base URLs including stream endpoints, setting it to
`api.bunny.net` will break all stream calls.

**Why it happens:**
`BURROW_BASE_URL` was designed for the main API and is applied globally. Multi-service CLIs need
per-service base URL overrides, not a single global override.

**How to avoid:**
- Introduce per-service base URL env vars before v1 ships:
  `BURROW_STREAM_BASE_URL` (default: `https://video.bunnycdn.com`)
  `BURROW_STORAGE_BASE_URL` (default: derived from storage zone hostname)
- The contract's `base_url` field per endpoint serves as the override source; env vars override
  the contract value.
- `BURROW_BASE_URL` should override ONLY endpoints with `base_url == "https://api.bunny.net"`.

**Warning signs:**
- `burrow endpoints call stream-upload-video` fails because it hits `api.bunny.net/library/...`
  instead of `video.bunnycdn.com/library/...`
- Setting `BURROW_BASE_URL` to point at a proxy breaks all stream operations

**Phase to address:** Contract / embedded bundling phase
**Severity:** Important

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Single `bunny_api_key` credential | Simple auth model | Auth failures on storage/stream endpoints; user confusion about which key to use | Never for v1 — must at minimum warn at login |
| Global `BURROW_BASE_URL` override | Easy testing against staging | Breaks multi-service contracts (stream, storage use different bases) | Testing only, document the limitation |
| Wholesale contract replace on sync | Simple implementation | User-added entries silently deleted | Never — must merge |
| Fixed retry delay (no jitter) | Trivial to implement | Retry storm in CI environments with multiple runners | Never for any HTTP retry |
| Skip SECURITY.md until "later" | Saves 10 minutes | Public CVE disclosure with no coordination channel | Never for public OSS |
| Completions that call `burrow doctor` to validate state | Rich completion context | 500ms+ tab latency; credential errors leaked to shell prompt | Never |

---

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| Bunny.net auth | Use account API key for storage zone operations | Use storage zone password (also called `AccessKey`) for `storage.bunnycdn.com` requests |
| Bunny.net auth | Use account API key for Stream API | Use per-library Stream API key for `video.bunnycdn.com` requests |
| Bunny.net cache purge | Retry `POST /purge` on failure | Do not auto-retry; purge is eventually idempotent but fires redundant CDN invalidations |
| Bunny.net Stream API | Use `BURROW_BASE_URL` to override stream endpoint | Stream API needs its own base URL override separate from main API |
| Bunny.net rate limits | Assume no rate limits on main API | Rate limits exist; Edge Storage: 100 concurrent connections/IP; main API: unspecified but observed 429s |
| macOS Keychain | Run `burrow auth login` in GitHub Actions macOS runner | Set `BUNNY_API_KEY` env var; never invoke Keychain in CI |
| Linux secret-tool | Assume it works in Docker or SSH sessions | Always falls back to file store in headless Linux; warn user explicitly |
| goreleaser ldflags | Move the `version` var during refactor | Keep version variable in `package main` at a stable path; test `--version` output in release CI |

---

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| Shell completions calling credential store | Tab-press hangs 1–2 seconds | Never invoke credential resolution in `ValidArgsFunction` | Immediately, on every tab |
| Contract sync without bounded concurrency + rate limit | 100+ rapid requests to docs.bunny.net triggers IP block | Add rate limiter (5 req/sec max) and concurrency limit (5 goroutines) | Bunny docs sites with >50 pages |
| Retry without jitter against Bunny 429 | All CI runners retry simultaneously, prolonging the outage | Full-jitter backoff respecting `Retry-After` header | Any CI matrix with 3+ parallel jobs |
| `io.ReadAll` on large API responses | OOM on resource-constrained runners | `io.LimitReader` at 100MB (already in CONCERNS.md — verified prevention needed) | Any response > available RAM |

---

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| File-store fallback without warning | API key in plaintext on disk; user unaware | Emit stderr warning when file store is auto-selected; document CI pattern |
| `burrow api` with user-supplied URL | SSRF — user or script could point CLI at internal metadata service (e.g., 169.254.169.254) | Validate that target URL matches configured base URL or is explicitly opted out with `--allow-any-url` flag |
| External analyzer subprocess receives full contract | Malicious analyzer binary exfiltrates all endpoint auth context | Already documented in CONCERNS.md; validate analyzer output schema before saving |
| Credential in shell history via `--key` flag | Credential exposed in `~/.zsh_history` | Never accept API key as a CLI flag value; use only env var or stdin (`--stdin`) |
| BURROW_API_KEY in CI debug output | Key appears in CI logs if CI echoes env | Document: never use `--debug` in production CI; `BUNNY_API_KEY` should be masked in CI settings |

---

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| `burrow endpoints call` without dry-run on a DELETE endpoint | Accidental deletion in production | Require `--confirm` for any endpoint mapped to DELETE method; show parsed request before executing |
| `--output json` with a trailing "Done.\n" on stdout | Breaks all downstream `jq` pipelines | Strict rule: stdout in JSON mode is ONLY the JSON document |
| Table column widths computed from code-point count (not display width) | Misaligned tables with CJK or emoji in endpoint descriptions | Use `go-runewidth` for display-width-aware column sizing |
| Credential error printed during tab completion | Garbled shell prompt | Suppress all stderr in `__complete` paths; return `ShellCompDirectiveError` silently |
| `burrow --version` outputs empty string when built without goreleaser | Users can't report their version for bug reports | Set a fallback: `var version = "dev"` always; goreleaser overrides it at release time |
| No `--quiet` flag for scripting | Scripts must parse and discard progress messages | Add `--quiet` / `-q` flag early; bake it into the output system before v1 |

---

## "Looks Done But Isn't" Checklist

- [ ] **Shell completions:** Verify completion runs offline — `unshare -n burrow __complete endpoints call ""` must succeed without network.
- [ ] **`--output json`:** Pipe every read command through `python3 -c "import sys,json;json.load(sys.stdin)"` in CI — confirms stdout is clean JSON.
- [ ] **`burrow --version`:** Assert `$(./burrow --version)` matches `$GITHUB_REF_NAME` in release CI job.
- [ ] **File store warning:** Run `burrow auth login` in a Docker container with no secret service — confirm warning appears on stderr.
- [ ] **Contract merge:** Add a user-defined endpoint, run `contracts sync`, verify the user endpoint survives.
- [ ] **Retry idempotency:** Verify `burrow api POST /pullzone` does NOT retry on 500 — only GET paths retry.
- [ ] **SECURITY.md:** `curl -s https://api.github.com/repos/sandwich/burrow/community/profile | jq .files.security.url` must be non-null at first tag.
- [ ] **LICENSE:** `ls LICENSE` exists and is MIT or Apache-2.0 at first commit of v1 branch.
- [ ] **Checksums.txt in release:** GitHub release assets list must include `checksums.txt` after goreleaser run.
- [ ] **Storage key warning:** `burrow endpoints call <any-storage-endpoint>` with account key — confirm diagnostic message explains wrong key type.

---

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| Wrong API key type sent to storage endpoint | LOW | Document the three key types; add `burrow doctor --check-auth --endpoint storage` sub-check |
| User contract clobbered by sync | MEDIUM | Add contract backup before each sync (`contract.json.bak`); post-v1: versioned contract history |
| Retry storm causing IP block on docs.bunny.net | MEDIUM | Add rate limiter; implement `--skip-sync` flag for offline use; cached snapshot fallback |
| Double-delete from non-idempotent retry | HIGH | No auto-recovery — resource is gone. Prevention is the only mitigation. |
| `--version` mismatch in release | LOW | Hotfix: rebuild with corrected ldflags path; re-tag; re-release |
| Plaintext key discovered in credentials.json | HIGH | Rotate the Bunny.net API key immediately; enable OS-native store or switch to env-var flow |

---

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| Bunny three-key confusion | Contract / bundling phase | `burrow doctor --check-auth` distinguishes key types; contract has `key_scope` annotations |
| Retry on non-idempotent verbs | Stability phase | Unit test: mock POST endpoint, verify zero retries on 500 |
| 429 without Retry-After / retry storm | Stability phase | Integration test: mock 429 with and without `Retry-After`; verify full-jitter sleep |
| Credential store silent file fallback | Stability / credential phase | Run `burrow auth login` in Docker; assert warning on stderr |
| macOS Keychain blocking CI | Stability / credential phase | GitHub Actions macOS job: `BUNNY_API_KEY` set, no `security` invocation in log |
| goreleaser version drift | Release infra phase | Release CI asserts `./burrow --version` == git tag |
| Missing checksums / supply chain | Release infra phase | Release checklist: `checksums.txt` in GitHub assets |
| Completions hit network | UX / completions phase | `time burrow __complete endpoints call ""` < 200ms; `unshare -n` test passes |
| JSON/stderr mixing | UX / output format phase | CI: `burrow <cmd> --output json | python3 -mjson.tool` exits 0 for all read commands |
| Contract clobber on sync | Contract / bundling phase | Test: user-defined endpoint survives sync; dry-run shows diff |
| Missing SECURITY.md | OSS hygiene phase (pre-tag) | `SECURITY.md` exists and GitHub advisory reporting is enabled |
| License missing or contaminated | OSS hygiene phase (pre-tag) | `LICENSE` committed; `go-licenses check` passes in CI |
| Stream API base URL confusion | Contract / bundling phase | `BURROW_STREAM_BASE_URL` override works; stream endpoints are not affected by `BURROW_BASE_URL` |

---

## Sources

- Bunny.net Stream API authentication: https://docs.bunny.net/reference/stream-api-overview
- Bunny.net API key types (three distinct keys): https://support.bunny.net/hc/en-us/articles/360012168840-Where-do-I-find-my-API-key
- Bunny.net Edge Storage limits (100 concurrent/IP): https://docs.bunny.net/reference/edge-storage-api-limits (404 at time of research — referenced from community sources)
- libsecret headless Linux bug: https://bugs.launchpad.net/ubuntu/+source/libsecret/+bug/1420914
- macOS Keychain CI blocking (Go credential helper `ErrInteractionNotAllowed`): https://github.com/go-gitea/gitea/pull/32813
- goreleaser dirty-state / dist/ pitfall: https://goreleaser.com/errors/dirty/
- goreleaser supply chain security: https://goreleaser.com/blog/supply-chain-security/
- goreleaser ldflags versioning: https://goreleaser.com/cookbooks/using-main.version/
- Cobra completions and `__complete` hidden command: https://github.com/spf13/cobra/blob/main/site/content/completions/_index.md
- Go tabwriter unicode width issue: https://github.com/golang/go/issues/8273
- Retry-After with full-jitter backoff in Go: https://pkg.go.dev/github.com/cenkalti/backoff/v5
- Go vulnerability management: https://go.dev/doc/security/vuln/
- Copyleft contamination risk: https://opensource.guide/legal/

---

*Pitfalls research for: public-OSS Go CLI v1 — Bunny.net integration (burrow)*
*Researched: 2026-05-03*
