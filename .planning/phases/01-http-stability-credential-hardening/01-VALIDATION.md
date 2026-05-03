---
phase: 1
slug: http-stability-credential-hardening
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-05-03
---

# Phase 1 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (Go 1.21+) — stdlib `testing` package, table-driven idioms, mock RoundTripper pattern already established |
| **Config file** | none — Go has no per-package config; `go.mod` declares minimum Go version |
| **Quick run command** | `go test ./internal/httputil/... ./internal/bunny/... ./internal/readme/... ./internal/credentials/...` |
| **Full suite command** | `go test ./...` |
| **Estimated runtime** | ~3–8 seconds (small unit suite; no external network) |

---

## Sampling Rate

- **After every task commit:** Run quick command for the affected package(s) (e.g. `go test ./internal/httputil/...`)
- **After every plan wave:** Run full suite (`go test ./...`)
- **Before `/gsd:verify-work`:** Full suite must be green AND `gofmt -l .` returns empty
- **Max feedback latency:** 10 seconds

---

## Per-Task Verification Map

> Wave/task ordering is finalized by the planner; this table is a starting allocation that the planner refines. Task IDs follow `{phase}-{plan}-{task}` convention.

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 1-01-01 | 01-httputil | 1 | STAB-01 | unit | `go test ./internal/httputil/... -run TestBoundedRead` | ❌ W0 | ⬜ pending |
| 1-01-02 | 01-httputil | 1 | TEST-01 | unit (read under cap) | `go test ./internal/httputil/... -run TestBoundedRead_UnderCap` | ❌ W0 | ⬜ pending |
| 1-01-03 | 01-httputil | 1 | TEST-01 | unit (truncation) | `go test ./internal/httputil/... -run TestBoundedRead_AtCap` | ❌ W0 | ⬜ pending |
| 1-01-04 | 01-httputil | 1 | TEST-01 | unit (zero-length) | `go test ./internal/httputil/... -run TestBoundedRead_ZeroLength` | ❌ W0 | ⬜ pending |
| 1-01-05 | 01-httputil | 1 | TEST-01 | unit (ctx cancel) | `go test ./internal/httputil/... -run TestBoundedRead_ContextCancelled` | ❌ W0 | ⬜ pending |
| 1-02-01 | 02-callsite-migration | 2 | STAB-01 | grep + integration | `! grep -rn 'io.ReadAll(resp.Body)' internal/burrow/` | ✅ | ⬜ pending |
| 1-03-01 | 03-rate-limiter | 1 | STAB-02 | unit (token bucket) | `go test ./internal/httputil/... -run TestTokenBucket` | ❌ W0 | ⬜ pending |
| 1-03-02 | 03-rate-limiter | 1 | STAB-02 | unit (per-host iso) | `go test ./internal/bunny/... -run TestRateLimitedTransport_PerHost` | ❌ W0 | ⬜ pending |
| 1-03-03 | 03-rate-limiter | 1 | TEST-02 | unit (env override) | `go test ./internal/httputil/... -run TestRateLimit_EnvOverride` | ❌ W0 | ⬜ pending |
| 1-04-01 | 04-retry-transport | 2 | STAB-02 | unit (Retry-After int) | `go test ./internal/bunny/... -run TestRetry_RetryAfterInt` | ❌ W0 | ⬜ pending |
| 1-04-02 | 04-retry-transport | 2 | STAB-02 | unit (Retry-After date) | `go test ./internal/bunny/... -run TestRetry_RetryAfterHTTPDate` | ❌ W0 | ⬜ pending |
| 1-04-03 | 04-retry-transport | 2 | STAB-02 | unit (jitter math) | `go test ./internal/bunny/... -run TestRetry_FullJitter` | ❌ W0 | ⬜ pending |
| 1-04-04 | 04-retry-transport | 2 | STAB-03 | unit (method gating) | `go test ./internal/bunny/... -run TestRetry_MethodGating` | ❌ W0 | ⬜ pending |
| 1-04-05 | 04-retry-transport | 2 | STAB-03 | unit (POST never retries) | `go test ./internal/bunny/... -run TestRetry_POSTNoRetry` | ❌ W0 | ⬜ pending |
| 1-04-06 | 04-retry-transport | 2 | TEST-02 | unit (≤5 retries cap) | `go test ./internal/bunny/... -run TestRetry_MaxAttempts` | ❌ W0 | ⬜ pending |
| 1-05-01 | 05-html-walker | 2 | STAB-04 | unit (well-formed) | `go test ./internal/readme/... -run TestSSR_WellFormed` | ❌ W0 | ⬜ pending |
| 1-05-02 | 05-html-walker | 2 | STAB-04 | unit (regex fallback) | `go test ./internal/readme/... -run TestSSR_RegexFallback` | ❌ W0 | ⬜ pending |
| 1-05-03 | 05-html-walker | 2 | STAB-04 | unit (DOM walker missing tag) | `go test ./internal/readme/... -run TestSSR_MissingTag` | ❌ W0 | ⬜ pending |
| 1-05-04 | 05-html-walker | 2 | STAB-04 | unit (shape change warning) | `go test ./internal/readme/... -run TestSSR_ShapeChangeWarning` | ❌ W0 | ⬜ pending |
| 1-05-05 | 05-html-walker | 2 | TEST-06 | fixture-driven full pass (existing scrape suite stays green; no NEW scrape tests this phase — see 01-05 "Deferred from Phase 1" note) | `go test ./internal/readme/... ./internal/scrape/...` | ❌ W0 | ⬜ pending |
| 1-06-01 | 06-credential-warnings | 1 | STAB-05 | unit (file-store warns) | `go test ./internal/credentials/... -run TestSelectStore_FileFallbackWarning` | ❌ W0 | ⬜ pending |
| 1-06-02 | 06-credential-warnings | 1 | STAB-06 | unit (CI skips Keychain) | `go test ./internal/credentials/... -run TestSelectStore_CISkipsKeychain` | ❌ W0 | ⬜ pending |
| 1-06-03 | 06-credential-warnings | 1 | TEST-07 | unit (each backend failure mode) | `go test ./internal/credentials/... -run TestStore_FailureModes` | ❌ W0 | ⬜ pending |
| 1-06-04 | 06-credential-warnings | 2 | STAB-05 | integration (auth login warns) | `go test ./internal/burrow/... -run TestAuthLogin_FileStoreWarning` | ❌ W0 | ⬜ pending |
| 1-06-05 | 06-credential-warnings | 2 | STAB-06 | integration (doctor flags file) | `go test ./internal/burrow/... -run TestDoctor_FileStoreFlag` | ❌ W0 | ⬜ pending |
| 1-07-01 | 07-transport-wireup | 3 | STAB-01..03 | integration | `go test ./internal/burrow/... -run TestApp_TransportInstalled` | ❌ W0 | ⬜ pending |
| 1-07-02 | 07-transport-wireup | 3 | STAB-02 | grep (no leftover fetch retry) | `! grep -rn 'shouldRetryFetch' internal/burrow/` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/httputil/bounded_test.go` — stubs for STAB-01 / TEST-01
- [ ] `internal/httputil/ratelimit_test.go` — stubs for STAB-02 token-bucket math
- [ ] `internal/bunny/transport_test.go` — stubs for STAB-02/03 / TEST-02 (mock RoundTripper)
- [ ] `internal/readme/ssr_test.go` — fixture-driven stubs for STAB-04 / TEST-06
- [ ] `internal/readme/testdata/wellformed.html` — captured Bunny docs page (full SSR props)
- [ ] `internal/readme/testdata/missing_ssr.html` — page with `ssr-props` tag absent
- [ ] `internal/readme/testdata/malformed.html` — page with broken JSON in `data-initial-props`
- [ ] `internal/readme/testdata/shape_changed.html` — page where SSR top-level keys diverge from baseline
- [ ] `internal/credentials/select_test.go` — stubs for STAB-05/06 / TEST-07 covering each backend's failure mode
- [ ] `internal/credentials/ci_test.go` — stubs for `IsCI()` truth table (CI=true, GITHUB_ACTIONS=true, both unset, both garbage)
- [ ] `internal/burrow/auth_cmd_test.go` — extension for plaintext-fallback warning assertion
- [ ] `internal/burrow/doctor_cmd_test.go` — extension for credential-store severity output

*Note: `internal/bunny/client_test.go` already exists with `roundTripperFunc` helper — reuse, don't recreate.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Empirical Bunny rate-limit threshold validation | STAB-02 (Risk) | Requires live Bunny.net account + sustained traffic burst against real endpoints; CI cannot legally do this | Maintainer runs `for i in {1..30}; do burrow api GET /pullzone & done; wait` against a test account; observe whether 429s trigger smooth backoff vs. account warnings/bans. Adjust default rate downward if needed. Document outcome in CHANGELOG. |
| End-to-end 100 MB streaming truncation | STAB-01 / Success Criterion 1 | Needs an arbitrary-server fixture serving 100 MB+; integration with real `http.Client` is more credible than mocked | Run `python3 -m http.server 8000` from a directory containing a 200 MB random file; `BURROW_BASE_URL=http://localhost:8000 burrow api GET /large.bin`; expect clear stderr error referencing truncation, exit code non-zero, no OOM. |
| GitHub Actions macOS runner CI detection | STAB-06 / Success Criterion 4 | Requires actual GitHub Actions environment to confirm Keychain prompts are skipped — can't be fully proven in local unit tests | After Phase 5 wires up CI, manually inspect a workflow run log to confirm no Keychain prompts/dialogs appear and `BUNNY_API_KEY` env path is used. |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 10s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
