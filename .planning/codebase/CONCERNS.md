# Codebase Concerns

**Analysis Date:** 2026-05-03

## Tech Debt

**Ignored ReadAll errors in error paths:**
- Issue: Multiple places call `io.ReadAll(resp.Body)` on error responses and discard errors with `_, _` blank identifiers
- Files: `internal/burrow/contracts_cmd.go` (line 187), `internal/burrow/scrape_cmd.go` (lines 417, 450)
- Impact: Errors during error message construction are silently ignored, potentially losing diagnostic info if response body read fails
- Fix approach: Capture and log the error or pass it to the error chain

**Unbounded response body reads:**
- Issue: All HTTP responses are read entirely with `io.ReadAll()` without size limits. Large API responses or malicious responses could cause memory exhaustion
- Files: `internal/burrow/api_cmd.go` (line 137), `internal/burrow/contracts_cmd.go` (line 419), `internal/burrow/scrape_cmd.go` (lines 420, 453), `internal/burrow/endpoints_cmd.go` (line 294)
- Impact: DoS vector if a remote server sends gigabytes of data; memory exhaustion on resource-constrained systems
- Fix approach: Wrap response bodies with `io.LimitReader` (e.g., 100MB limit) before calling `ReadAll`; set `http.MaxHeaderBytes` on client Transport

**No input validation on regex pattern:**
- Issue: `internal/scrape/extract.go` line 10 defines a regex pattern that is compiled at module init time but never validated for correctness
- Files: `internal/scrape/extract.go`
- Impact: If the regex pattern is incorrect (which it isn't currently), errors would surface at runtime during first use
- Fix approach: Add unit tests that verify the regex matches expected patterns; consider `Must` variant if pattern is hardcoded

**Unsafe HTML parsing in ReadMe SSR extraction:**
- Issue: `internal/readme/ssr.go` line 80-82 searches for `id="ssr-props"` or `id='ssr-props'` using string search, then extracts JSON from `data-initial-props` attribute. This approach doesn't validate HTML structure and assumes attribute order/format
- Files: `internal/readme/ssr.go` (lines 73-116)
- Impact: Fragile to minor HTML changes; could extract wrong data if attribute appears elsewhere in page or if HTML is malformed
- Fix approach: Use an HTML parser (golang.org/x/net/html) to find the script tag and extract attributes properly

**Contract sync has no pagination/depth limits:**
- Issue: `internal/burrow/contracts_cmd.go` line 309 iterates through all sidebar sections and fetches pages without limit on recursion depth or number of requests
- Files: `internal/burrow/contracts_cmd.go` (lines 230-380)
- Impact: Could make hundreds of requests to Bunny docs if sidebar is deeply nested; no protection against infinite loops
- Fix approach: Add configurable max request count, max sidebar depth; track visited URLs to prevent cycles

---

## Known Bugs

**Retryable fetch errors may mask real errors:**
- Symptoms: Network timeouts and temporary errors are retried up to 3 times, but permanent errors (e.g., 401 Unauthorized) are also retried, wasting requests
- Files: `internal/burrow/contracts_cmd.go` (lines 390-403, specifically `shouldRetryFetch`)
- Trigger: Call `burrow contracts sync` when docs server returns 401 or other 4xx errors
- Workaround: None - will retry 3 times before failing

---

## Security Considerations

**HTTP client with no certificate validation bypass:**
- Risk: Code does not explicitly set InsecureSkipVerify, which is good, but also does not validate or pin certificates
- Files: `internal/burrow/app.go` (line 55), `internal/burrow/api_cmd.go` (line 99)
- Current mitigation: System CA bundle validation is enabled by default
- Recommendations: If docs are ever fetched from self-signed servers, allow opt-in with env var (e.g., `BURROW_INSECURE_SKIP_VERIFY`)

**Credentials stored unencrypted on Linux fallback:**
- Risk: When no credential store (secret-tool, pass, keychain, registry) is available, credentials fall back to plaintext file
- Files: `internal/credentials/file_store.go` (implied by README line 49 "else file fallback")
- Current mitigation: File is created with 0o600 permissions
- Recommendations: Add warning when file store is used; document in help text

**External analyzer subprocess receives full contract JSON:**
- Risk: The LLM analyzer subprocess can be exploited if untrusted; receives sensitive data (contract with all endpoints)
- Files: `internal/burrow/scrape_cmd.go` (line 471-480)
- Current mitigation: Only runs if `BURROW_LLM_ANALYZER` env var is explicitly set
- Recommendations: Validate analyzer output is valid JSON and matches schema before saving; document that analyzer is trusted code

---

## Performance Bottlenecks

**Contract sync fetches every reference page serially:**
- Problem: Line 321 in `contracts_cmd.go` fetches pages one at a time in a loop; for large doc sites with 100+ endpoints, this means 100+ sequential HTTP requests
- Files: `internal/burrow/contracts_cmd.go` (line 309-340)
- Cause: Simple sequential loop with no concurrency
- Improvement path: Add concurrent fetching with bounded goroutine pool (e.g., max 5 concurrent requests); add progress output

**No caching of fetched pages during sync:**
- Problem: If sync fails partway through and is rerun, all previously-fetched pages are re-fetched
- Files: `internal/burrow/contracts_cmd.go` (line 282-340)
- Cause: Pages are not cached to disk; entire operation is re-run on retry
- Improvement path: Cache HTML snapshots with their SHA256 hash; skip re-fetch if hash matches

---

## Fragile Areas

**ReadMe SSR prop extraction is brittle:**
- Files: `internal/readme/ssr.go` (lines 73-116)
- Why fragile: Uses string search and manual quote/index tracking to extract JSON from HTML attributes. No HTML parsing means it fails if:
  - Document structure changes slightly
  - Attribute order changes
  - Quotes change
  - Extra whitespace is added
- Safe modification: Use `golang.org/x/net/html` to parse the script tag and attributes properly
- Test coverage: `internal/readme/ssr.go` has no unit tests visible

**Endpoint regex pattern relies on specific spacing:**
- Files: `internal/scrape/extract.go` (line 10)
- Why fragile: Pattern `(?i)\b(get|post|...)\b\s+(?:https?://...)?(/[^\s"'<>/]+)` requires whitespace between method and path. Will miss `POST/api/users` (no space)
- Safe modification: Make whitespace pattern more flexible `\s+` → `\s*` (but test carefully for false positives)
- Test coverage: `internal/scrape/extract_test.go` exists; should verify edge cases

**Contracts sync references undocumented ReadMe structure:**
- Files: `internal/burrow/contracts_cmd.go` (lines 286-330)
- Why fragile: Assumes `rootProps.APIDefinitions` exists, assumes specific structure of `sidebar`, assumes `Document.API.URI` is present and matches an API definition. If ReadMe changes their SSR props shape, sync breaks silently
- Safe modification: Add verbose error messages when expected props are missing; validate structure before using
- Test coverage: `internal/burrow/contracts_sync_test.go` mocks HTTP responses; should add tests for various malformed responses

**HTTP client timeout applies to entire request/response:**
- Files: `internal/burrow/app.go` (line 55), `internal/burrow/api_cmd.go` (line 101-104)
- Why fragile: A 30-second timeout is total time including reading the full response body. On slow networks, large responses will timeout even though the server responded in time
- Safe modification: Use separate dial timeout, write timeout, and read timeout via Transport config
- Test coverage: No timeout tests visible

---

## Scaling Limits

**No limit on contract endpoint count:**
- Current capacity: Can load and save arbitrarily large contracts (tested up to ~500 endpoints)
- Limit: JSON parsing and in-memory operations become slow > 10,000 endpoints
- Scaling path: Implement streaming contract parser; split into multiple contract files; add index for fast lookups

**Scrape queue stored as single JSON file:**
- Current capacity: Queue loads/saves entire file on each operation; 10,000 jobs ~ 5MB
- Limit: No issues until ~100,000 jobs (50MB); then file I/O becomes noticeable
- Scaling path: Switch to database (sqlite) or implement append-only log with periodic compaction

---

## Dependencies at Risk

**No explicit dependency lock file visible:**
- Risk: go.mod exists but behavior with go.sum unclear; if go.sum is missing, builds could be non-reproducible
- Impact: Future maintainers might pull different versions
- Migration plan: Ensure both go.mod and go.sum are committed; run `go mod tidy` in CI

**No runtime version constraint:**
- Risk: README says Go 1.21+ but code uses features available since Go 1.16 (context, errors.Is)
- Impact: Misleading; could try to build on unsupported Go versions
- Migration plan: Verify minimum Go version; update README and go.mod to reflect it

---

## Missing Critical Features

**No rate limiting on HTTP requests:**
- Problem: Contract sync can fire 100+ requests in rapid succession to Bunny docs, which could trigger rate limits or IP blocks
- Blocks: Cannot safely use `burrow contracts sync` against aggressively rate-limited APIs
- Improvements: Add `--rate-limit` flag (e.g., max 5 req/sec); add backoff strategy

**No dry-run mode for contracts import:**
- Problem: `burrow contracts import-openapi` and `burrow contracts sync` immediately write to the contract file. No way to preview changes before committing
- Blocks: Users cannot safely import questionable contracts for review
- Improvements: Add `--dry-run` flag; output diff instead of writing

**No validation of imported endpoint descriptions:**
- Problem: Descriptions are imported as-is from OpenAPI/ReadMe without sanitization. Could contain HTML, newlines, or control characters
- Blocks: Cannot guarantee imported contracts are safe to display in downstream tools
- Improvements: Add sanitization; strip HTML; normalize whitespace

---

## Test Coverage Gaps

**Untested: Network error retry logic**
- What's not tested: `shouldRetryFetch` function (line 451 in contracts_cmd.go) and the retry loop (lines 384-403)
- Files: `internal/burrow/contracts_cmd.go`
- Risk: Retry behavior could change silently; no tests enforce max 3 retries or specific error categories
- Priority: **Medium** - Core sync feature depends on correct retry behavior

**Untested: ReadMe SSR parsing with malformed HTML**
- What's not tested: Behavior when `ssr-props` tag is missing, attribute is malformed, or data is truncated
- Files: `internal/readme/ssr.go`
- Risk: Parser could panic or silently extract wrong data if HTML is unexpected
- Priority: **High** - Parsing untrusted HTML from the web

**Untested: Large response handling**
- What's not tested: Behavior when HTTP responses exceed expected size (e.g., 100MB HTML page)
- Files: All files doing `io.ReadAll(resp.Body)`
- Risk: Could exhaust memory or cause OOM kills
- Priority: **High** - All network-facing code affected

**Untested: Endpoint regex edge cases**
- What's not tested: Methods without space after them, paths with query strings, Unicode in paths
- Files: `internal/scrape/extract.go`
- Risk: Missed endpoints or false positives
- Priority: **Low** - Lower-impact feature, tests exist but coverage unclear

**Untested: Concurrent command execution**
- What's not tested: Running multiple CLI commands simultaneously (e.g., two `burrow api` calls in parallel writing to same config)
- Files: `internal/config/config.go`, `internal/burrow/scrape_cmd.go` (queue reads/writes)
- Risk: Race conditions; corrupted files
- Priority: **Medium** - Rare but possible in shell scripts

---

## Incomplete Scaffolding

**No CHANGELOG:**
- Project is at v0.x (dev version); no changelog to track breaking changes
- Impact: Users cannot see what changed between versions
- Recommendation: Add CHANGELOG.md; use semver

**No CI/CD configuration:**
- No GitHub Actions, GitLab CI, or similar visible
- Impact: Tests and builds are manual; risk of releasing broken code
- Recommendation: Add `.github/workflows/test.yml` to run tests on PR

**No GitHub issue template:**
- No `.github/ISSUE_TEMPLATE/bug.md` or similar
- Impact: Bug reports may lack necessary details
- Recommendation: Add templates for bugs, features, questions

---

*Concerns audit: 2026-05-03*
