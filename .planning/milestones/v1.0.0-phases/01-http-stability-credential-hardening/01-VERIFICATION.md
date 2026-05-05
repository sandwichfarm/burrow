---
phase: 01-http-stability-credential-hardening
verified: 2026-05-03T22:00:00Z
status: human_needed
score: 5/5 success-criteria mechanically supported (manual verification still required for 3 environmental scenarios)
human_verification:
  - test: "100 MB stream truncation against an arbitrary server"
    expected: "burrow api GET /large.bin against a localhost server serving a 200 MB random file exits non-zero with stderr message containing 'response too large' / 'response body exceeded size limit'; no OOM."
    why_human: "Requires standing up a real http.Server with a multi-hundred-MB body and observing wall-clock memory; the unit suite covers the BoundedRead helper in isolation but never exercises it through the full network/transport stack against an arbitrary upstream."
  - test: "GitHub Actions macOS runner CI auto-skip of Keychain"
    expected: "On a macOS GitHub Actions runner with security on PATH, burrow doctor reports 'Credential store: file' (NOT keychain) and prints the CI-mode notice; no Keychain prompt or Allow dialog appears."
    why_human: "Requires a real macOS GitHub Actions runner — local Linux verification cannot reproduce darwin+CI codepath end-to-end. Phase 5 (CI infrastructure) will provide the workflow; verifier should re-run after Phase 5 wires the matrix."
  - test: "Empirical Bunny rate-limit threshold validation"
    expected: "Sustained burst of 30+ concurrent burrow api GET /pullzone calls against a real Bunny test account triggers smooth backoff via Retry-After/jitter without account warnings, bans, or hung connections."
    why_human: "Requires a live Bunny.net account and willingness to risk account-level throttling; CI cannot legally do this. Maintainer must run the burst test against a test account before v1 ships and adjust DefaultRate downward if needed; outcome documented in CHANGELOG. Flagged as Risk in ROADMAP.md Phase 1."
---

# Phase 1: HTTP Stability + Credential Hardening — Verification Report

**Phase Goal:** The CLI is safe to run against arbitrary servers — responses are bounded, outbound calls are rate-limited with smart retry, HTML extraction is robust, and credential store fallback is explicit.

**Verified:** 2026-05-03
**Status:** human_needed (all automated checks pass; 3 items require live-environment human verification)
**Re-verification:** No — initial verification

---

## Goal Achievement

### Observable Truths (Mapped from ROADMAP Success Criteria)

| #  | Truth (from ROADMAP success criteria)                                                                                                                                              | Status     | Evidence                                                                                                                                                                                                                              |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | `burrow api GET /` against a server streaming 100 MB exits with a clear truncation error instead of exhausting memory                                                              | ? UNCERTAIN | Mechanically supported: BoundedRead with cap+1 LimitReader, ErrTruncated sentinel, callsites in api_cmd.go:146 wrap with ExitCodeError("response too large: %w"); but never exercised end-to-end against a real 100 MB stream. Needs human verification. |
| 2  | `burrow contracts sync` on 429 backs off with jitter; POST endpoint call hitting 500 surfaces error immediately without retrying                                                    | ✓ VERIFIED  | RetryTransport.RoundTrip gates on retryableMethods (GET/HEAD/OPTIONS only); TestRetryTransport_POSTNoRetry + TestRetryTransport_PUTPATCHDELETENoRetry assert exactly 1 RoundTrip for non-idempotent methods; full-jitter formula in FullJitter; transport composed in NewTransport and installed in App.HTTP. |
| 3  | `burrow auth login` in headless environment prints explicit stderr warning that credentials are stored in plaintext                                                                  | ✓ VERIFIED  | Behavioral spot-check: forced `BURROW_CREDENTIAL_STORE=file` produces "Note: file credential storage selected (plaintext, BURROW_CREDENTIAL_STORE=file)." on stderr. SelectStoreWithDiagnostics auto-fallback path tested by TestAuthLogin_FileStoreWarning ("Warning: ... — no native credential store available on linux ..."). |
| 4  | `burrow doctor` in GitHub Actions macOS runner uses BUNNY_API_KEY and never invokes the Keychain                                                                                    | ? UNCERTAIN | Mechanically supported: SelectStoreWithDiagnostics darwin branch checks IsCI(env) BEFORE hasExe("security"); TestSelectStore_CISkipsKeychain confirms; doctor prints "CI mode detected" + "BUNNY_API_KEY env var" notice. End-to-end on a real GHA macOS runner is the human-verification step. |
| 5  | `burrow contracts sync` against a page whose HTML structure has changed prints a warning before user-visible failure                                                                | ✓ VERIFIED  | contracts_cmd.go:309-313 calls readme.ExtractRawProps + readme.CheckShape after ParseInitialProps; on changed=true emits "Warning: Bunny docs SSR shape changed (got X, expected Y) — sync may be incomplete" to a.Err; TestSSR_ShapeChangeWarning + TestShapeHash_DetectsKeyAddRemove cover the detection logic. |

**Score:** 3/5 truths fully verified, 2/5 mechanically supported but require live-environment human testing.

### Required Artifacts

| Artifact                                          | Expected                                                                                | Status     | Details                                                                                                                                                                                       |
| ------------------------------------------------- | --------------------------------------------------------------------------------------- | ---------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/httputil/bounded.go`                    | BoundedRead, ErrTruncated, MaxBodySize, DefaultMaxBodySize                              | ✓ VERIFIED | All four symbols present; cap+1 overflow detection; sentinel error wraps with bytes-read context; env override BURROW_MAX_RESPONSE_SIZE.                                                      |
| `internal/httputil/ratelimit.go`                  | TokenBucket, RateLimitedTransport, EnvRate, EnvBurst, DefaultRate, DefaultBurst         | ✓ VERIFIED | TokenBucket exported (Wait, mu-guarded refill); RateLimitedTransport with per-host map keyed on req.URL.Host; defaults 5 req/sec, burst 10; env overrides.                                    |
| `internal/httputil/retry.go`                      | RetryTransport, RetryOptions, ParseRetryAfter, FullJitter, retryableMethods, retryableStatuses | ✓ VERIFIED | All present; method gate via retryableMethods map; status gate via retryableStatuses map; Retry-After parser handles integer + http.ParseTime; full-jitter formula matches AWS spec.       |
| `internal/httputil/transport.go`                  | Options, NewTransport composing rate→retry→cloned base                                  | ✓ VERIFIED | NewTransport clones http.DefaultTransport (does not mutate global); wraps with RetryTransport then RateLimitedTransport. Plan added Base override field for tests; not a deviation.            |
| `internal/httputil/ci.go`                         | IsCI(env) returning literal "true" match                                                | ✓ VERIFIED | Exact spec; nil env → false.                                                                                                                                                                  |
| `internal/readme/ssr.go`                          | x/net/html walker, regex fallback, ExtractRawProps wrapper, ParseInitialProps preserved | ✓ VERIFIED | extractDataInitialPropsHTML uses html.NewTokenizer; extractDataInitialPropsRegex preserved as fallback; dispatcher tries HTML first; ExtractRawProps exported; signatures preserved.          |
| `internal/readme/shape.go`                        | ShapeHash, CheckShape, ExpectedShapeHash with baked baseline                            | ✓ VERIFIED | Baked hash `8cd1a0ba36f5f29ed7795b68961bc15e4ad9150d9e5b14e8e4bdcd4f3bc8822d` (real SHA-256 hex; placeholder gone); hash logic uses sorted key set + null separators.                          |
| `internal/credentials/ci.go`                      | IsCI(env) (duplicate of httputil.IsCI to avoid cross-package dep)                       | ✓ VERIFIED | Identical truth-table; documented duplication.                                                                                                                                                 |
| `internal/credentials/diagnostics.go`             | Diagnostics struct with AutoFellBackToFile, Reason                                      | ✓ VERIFIED | Both fields present; documented user-forced vs auto-fallback distinction.                                                                                                                      |
| `internal/credentials/select.go`                  | SelectStore (preserved), SelectStoreWithDiagnostics (new), darwin CI gate               | ✓ VERIFIED | SelectStore is now a thin wrapper; SelectStoreWithDiagnostics returns (Store, Diagnostics); darwin branch checks IsCI(env) BEFORE hasExe("security"); reason strings populated.                |
| `internal/burrow/app.go`                          | httputil.NewTransport installed on App.HTTP; appDeps.Diagnostics field                  | ✓ VERIFIED | App.HTTP construction at line 57-66 wraps `&http.Client{Timeout: 30s, Transport: httputil.NewTransport(...)}`; appDeps has Diagnostics; initDeps populates from SelectStoreWithDiagnostics.    |
| `internal/burrow/api_cmd.go`                      | BoundedRead at response read; transport on bare-client fallback                         | ✓ VERIFIED | Line 146 BoundedRead with MaxBodySize(a.Env); ErrTruncated wraps as ExitCodeError; bare-client fallback at line 101 installs httputil.NewTransport.                                            |
| `internal/burrow/contracts_cmd.go`                | BoundedRead at all 4 sites; CheckShape wired; legacy retry deleted                      | ✓ VERIFIED | 4 BoundedRead calls (lines 193, 196, 428, 431); ExtractRawProps + CheckShape wired at lines 309-313; fetchURLOnce/shouldRetryFetch/backoff/sleepWithContext deleted (grep confirms zero matches). |
| `internal/burrow/endpoints_cmd.go`                | BoundedRead; transport on bare-client fallback                                          | ✓ VERIFIED | Line 303 BoundedRead; transport installed on bare-client fallback at line 250.                                                                                                                 |
| `internal/burrow/scrape_cmd.go`                   | BoundedRead at 4 sites; transport on bare-client fallback                               | ⚠️ PARTIAL  | All 4 BoundedRead sites present (lines 418, 421, 451, 454). HOWEVER: bare-client fallbacks at lines 115 and 219 use `&http.Client{Timeout: 30 * time.Second}` WITHOUT httputil.NewTransport. See Decisions section. |
| `internal/burrow/doctor_cmd.go`                   | File-store WARNING; CI mode notice                                                      | ✓ VERIFIED | Line 46-51 emits WARNING + remediation hint when storeName=="file" OR AutoFellBackToFile; line 79-82 emits "CI mode detected" + "BUNNY_API_KEY" when credentials.IsCI(a.Env) is true.          |
| `internal/burrow/commands.go` (auth login)        | Diagnostics-driven warning emission                                                     | ✓ VERIFIED | Line 65-71 emits "Warning: using file credential storage fallback (plaintext) — <Reason>" on AutoFellBackToFile, soft Note on user-forced file.                                                |
| `go.mod` / `go.sum`                               | golang.org/x/net dep added; Go 1.21 baseline preserved                                  | ✓ VERIFIED | go.mod declares `require golang.org/x/net v0.34.0`; `go 1.21` directive unchanged; no other runtime deps.                                                                                      |
| `internal/readme/testdata/*.html`                 | 4 fixtures (wellformed, missing_ssr, malformed, shape_changed)                          | ✓ VERIFIED | All present and non-empty.                                                                                                                                                                     |

### Key Link Verification

| From                                  | To                                          | Via                                                                              | Status     | Details                                                                                                                                              |
| ------------------------------------- | ------------------------------------------- | -------------------------------------------------------------------------------- | ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| internal/burrow/app.go                | internal/httputil/transport.go              | `a.HTTP = &http.Client{Transport: httputil.NewTransport(...)}` in NewApp         | ✓ WIRED    | grep confirms; production path always equipped with retry + rate-limit middleware.                                                                   |
| internal/burrow/contracts_cmd.go      | internal/readme/shape.go                    | `if changed, got, _ := readme.CheckShape(rawSSR); changed { fmt.Fprintf(a.Err, ...) }` | ✓ WIRED | Line 310; warning text matches plan-prescribed format.                                                                                                |
| internal/burrow/contracts_cmd.go      | internal/readme/ssr.go                      | `readme.ExtractRawProps(rootHTML)`                                               | ✓ WIRED    | Line 309; precedes CheckShape call.                                                                                                                  |
| internal/burrow/doctor_cmd.go         | internal/credentials/ci.go                  | `if credentials.IsCI(a.Env) { ... }`                                             | ✓ WIRED    | Line 79; uses credentials package's IsCI (intentional duplication of httputil.IsCI).                                                                  |
| internal/burrow/app.go                | internal/credentials/select.go              | `store, diag := credentials.SelectStoreWithDiagnostics(...)`                     | ✓ WIRED    | Line 121; populates appDeps.Diagnostics from initDeps.                                                                                                |
| internal/burrow/commands.go (auth)    | appDeps.Diagnostics                         | `if deps.Diagnostics.AutoFellBackToFile { ... }`                                 | ✓ WIRED    | Line 65; consumes Diagnostics directly.                                                                                                              |
| All burrow command files              | internal/httputil/bounded.go                | `httputil.BoundedRead(resp.Body, httputil.MaxBodySize(...))`                     | ✓ WIRED    | 9 callsites total (api_cmd:1, contracts_cmd:4, endpoints_cmd:1, scrape_cmd:4); all success-path reads use MaxBodySize cap, all error-path reads use 4 KB cap. |
| RetryTransport                        | RateLimitedTransport (composition)          | `NewTransport`: rate (outer) → retry (inner) → cloned base                       | ✓ WIRED    | transport.go:35-42 composes in correct order; tested by TestNewTransport_Composed.                                                                    |

### Data-Flow Trace (Level 4)

| Artifact                              | Data Variable        | Source                                                                          | Produces Real Data | Status     |
| ------------------------------------- | -------------------- | ------------------------------------------------------------------------------- | ------------------ | ---------- |
| RetryTransport.RoundTrip              | resp                 | base.RoundTrip(req) (real http.Transport.Clone()) gated by method/status        | Yes (live network) | ✓ FLOWING  |
| RateLimitedTransport.RoundTrip        | bucket               | per-host TokenBucket map keyed on req.URL.Host (lazy creation)                  | Yes                | ✓ FLOWING  |
| BoundedRead                           | b                    | io.LimitReader(r, cap+1) → io.ReadAll                                           | Yes                | ✓ FLOWING  |
| Doctor CI-mode notice                 | a.Env value          | `credentials.IsCI(a.Env)` reads CI/GITHUB_ACTIONS at runtime                    | Yes                | ✓ FLOWING  |
| Auth login Diagnostics                | deps.Diagnostics     | populated by SelectStoreWithDiagnostics in initDeps; auto-fallback signals true | Yes                | ✓ FLOWING  |
| readme.CheckShape                     | rawSSR               | ExtractRawProps(rootHTML) on live-fetched Bunny docs HTML                       | Yes                | ✓ FLOWING  |

### Behavioral Spot-Checks

| Behavior                                                            | Command                                                                              | Result                                                                                                          | Status |
| ------------------------------------------------------------------- | ------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------- | ------ |
| Build succeeds                                                       | `go build ./...`                                                                     | exit 0                                                                                                          | ✓ PASS |
| Full test suite passes with -race                                    | `go test -count=1 -race ./...`                                                       | All 9 packages PASS (bunny, burrow, cli, config, contracts, credentials, httputil, openapi, readme, scrape)     | ✓ PASS |
| go vet clean                                                         | `go vet ./...`                                                                       | exit 0, no output                                                                                               | ✓ PASS |
| Zero unbounded resp.Body reads in internal/burrow                    | `! grep -rn "io\.ReadAll(resp\.Body)" internal/burrow/`                              | exit 0 (no matches)                                                                                             | ✓ PASS |
| Zero shouldRetryFetch references                                     | `! grep -rn "shouldRetryFetch" internal/burrow/`                                     | exit 0 (no matches)                                                                                             | ✓ PASS |
| Stdlib-only invariant (no x/time/rate)                               | `! grep -rn "golang.org/x/time/rate" .` (in source code; docs/plans excluded)        | No source matches                                                                                               | ✓ PASS |
| NewTransport installed on App.HTTP                                   | `grep -q "httputil.NewTransport" internal/burrow/app.go`                             | Match present                                                                                                   | ✓ PASS |
| CheckShape wired                                                     | `grep -q "readme.CheckShape" internal/burrow/contracts_cmd.go`                       | Match present                                                                                                   | ✓ PASS |
| ErrTruncated sentinel exists                                         | `grep -q "var ErrTruncated" internal/httputil/bounded.go`                            | Match present                                                                                                   | ✓ PASS |
| Doctor CI notice fires (CI=true)                                     | `CI=true ... burrow doctor`                                                          | "CI mode detected (CI=true or GITHUB_ACTIONS=true)" + "For headless auth, set BUNNY_API_KEY env var." emitted   | ✓ PASS |
| Doctor file-store WARNING fires (BURROW_CREDENTIAL_STORE=file)       | `BURROW_CREDENTIAL_STORE=file ... burrow doctor`                                     | "  WARNING: plaintext storage — install secret-tool, keyring, or pass for OS-native storage" emitted            | ✓ PASS |
| Auth login forced-file Note fires                                    | `BURROW_CREDENTIAL_STORE=file ... burrow auth login --key X`                         | "Note: file credential storage selected (plaintext, BURROW_CREDENTIAL_STORE=file)." on stderr                   | ✓ PASS |
| Go version 1.21 unchanged                                            | `grep -E "^go " go.mod`                                                              | "go 1.21"                                                                                                       | ✓ PASS |
| math/rand/v2 (Go 1.22+) not used                                     | `! grep -rn "math/rand/v2" internal/`                                                | exit 0 (no matches)                                                                                             | ✓ PASS |

### Requirements Coverage

| Requirement | Source Plan(s)              | Description                                                                                                                          | Status        | Evidence                                                                                                                                                                                              |
| ----------- | --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ | ------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| STAB-01     | 01-01, 01-06                | All HTTP response bodies via bounded helper; no io.ReadAll on arbitrary servers                                                      | ✓ SATISFIED   | BoundedRead in httputil; 9 callsites migrated; grep confirms zero `io.ReadAll(resp.Body)` in internal/burrow.                                                                                          |
| STAB-02     | 01-02, 01-04, 01-06         | RateLimitedTransport per-host token bucket, full-jitter, Retry-After (int + HTTP-date), conservative defaults                        | ✓ SATISFIED   | TokenBucket + RateLimitedTransport (in-house, stdlib-only); RetryTransport with FullJitter + ParseRetryAfter; defaults 500ms/60s/5 retries; installed on App.HTTP.                                     |
| STAB-03     | 01-04                       | Method-gated retry: GET/HEAD/OPTIONS retry on 429/5xx; POST/PUT/PATCH/DELETE never auto-retry                                        | ✓ SATISFIED   | retryableMethods map gates entry to retry loop; TestRetryTransport_POSTNoRetry / PUTPATCHDELETENoRetry assert single RoundTrip.                                                                       |
| STAB-04     | 01-05, 01-06                | contracts sync uses x/net/html walker with regex fallback; shape-change detection emits warning                                      | ✓ SATISFIED   | extractDataInitialPropsHTML (walker) + extractDataInitialPropsRegex (fallback); ShapeHash + CheckShape; baked baseline; warning wired in contracts_cmd.go.                                              |
| STAB-05     | 01-03, 01-07                | Plaintext fallback warning at auth login + doctor; doctor flags file as security concern                                              | ✓ SATISFIED   | Diagnostics propagated via appDeps; auth login emits Warning/Note; doctor emits WARNING + remediation hint; TestAuthLogin_FileStoreWarning + TestDoctor_FileStoreFlag pass.                            |
| STAB-06     | 01-02, 01-03, 01-07         | macOS Keychain skipped in CI; doctor documents BUNNY_API_KEY                                                                          | ✓ SATISFIED (mech) | SelectStoreWithDiagnostics darwin branch checks IsCI(env) FIRST; doctor emits CI-mode notice + BUNNY_API_KEY recommendation; TestSelectStore_CISkipsKeychain + TestDoctor_CINotice pass. End-to-end on real GHA macOS runner is human verification. |
| TEST-01     | 01-00, 01-01                | internal/httputil tests: under cap, at cap, zero-length, ctx-cancelled                                                               | ✓ SATISFIED   | TestBoundedRead_UnderCap/AtCap/ZeroLength/ContextCancelled all PASS.                                                                                                                                  |
| TEST-02     | 01-00, 01-04                | Mock-RoundTripper transport tests: Retry-After int/HTTP-date, 5xx jitter, per-host iso, method gating                                | ✓ SATISFIED   | TestRetryTransport_RetryAfterInt/HTTPDate/FullJitter/MethodGating/POSTNoRetry/PUTPATCHDELETENoRetry/MaxAttempts/NetworkErrorIdempotent/ContextCancel + TestRateLimitedTransport_PerHost all PASS.        |
| TEST-06     | 01-00, 01-05                | Fixture-driven SSR parser tests: well-formed, regex fallback, missing tag, shape-change                                              | ✓ SATISFIED   | TestSSR_WellFormed/RegexFallback/MissingTag/MalformedHTML/ShapeChangeWarning + TestShapeHash_StableAcrossContent/DetectsKeyAddRemove/BakedHashMatchesFixture all PASS.                                  |
| TEST-07     | 01-00, 01-03, 01-07         | Per-backend credential failure-mode tests; file fallback warning emitted                                                              | ✓ SATISFIED   | TestSelectStore_CISkipsKeychain/FileFallbackWarning/FailureModes + TestAuthLogin_FileStoreWarning + TestDoctor_FileStoreFlag/CINotice + TestIsCI_TruthTable all PASS.                                  |

REQUIREMENTS.md traceability table marks all 10 requirements (STAB-01..06, TEST-01/02/06/07) as **Complete** for Phase 1 — consistent with verification findings.

No orphaned requirements detected for Phase 1.

### Anti-Patterns Found

| File                                          | Line(s) | Pattern                                                                                                | Severity   | Impact                                                                                                                                                                                          |
| --------------------------------------------- | ------- | ------------------------------------------------------------------------------------------------------ | ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/burrow/scrape_cmd.go`               | 115     | Bare `httpClient = &http.Client{Timeout: 30 * time.Second}` fallback WITHOUT httputil.NewTransport     | ⚠️ Warning | Defense-in-depth gap: if `deps.HTTP == nil` (only happens in unusual constructions / tests), the sitemap-fetch path bypasses STAB-01..03 protection. Production path via NewApp always provides deps.HTTP, so users do not hit this. The 01-06 SUMMARY claims "Defensively re-installed NewTransport on every bare-client fallback" — this is FALSE for these two scrape sites. |
| `internal/burrow/scrape_cmd.go`               | 219     | Same as above (run subcommand)                                                                          | ⚠️ Warning | Same impact; same justification (test path only).                                                                                                                                                |
| Pre-existing gofmt drift across 14 files      | various | Trailing blank lines, struct alignment in some test files                                              | ℹ️ Info    | Documented in deferred-items.md as pre-existing PRIOR TO Phase 1 (verified via `git stash`). 01-06 and 01-07 opportunistically fixed 4 files (commands.go, doctor_cmd.go, scrape_cmd.go, doctor_cmd.go); remaining drift is out of scope per SCOPE BOUNDARY rule. CI gate `gofmt -l .` would currently fail — needs a hygiene sweep before v1 ships. |

No 🛑 Blockers found. The bare-client fallback warning is defense-in-depth and does not affect production goal achievement.

### Human Verification Required

#### 1. End-to-end 100 MB streaming truncation (STAB-01 / Success Criterion 1)

**Test:**
1. From a directory containing a 200 MB random file (`dd if=/dev/urandom of=/tmp/large.bin bs=1M count=200`), start `python3 -m http.server 8000`.
2. Build burrow: `go build -o /tmp/burrow ./cmd/burrow`.
3. Run: `BURROW_BASE_URL=http://localhost:8000 /tmp/burrow api GET /large.bin -o /dev/null`.

**Expected:** Exit code non-zero; stderr contains "response too large" or "response body exceeded size limit"; no OOM (RSS stays well under 200 MB).

**Why human:** Requires standing up a real HTTP server with a multi-hundred-MB body and observing wall-clock memory. Unit tests cover BoundedRead in isolation but never exercise the full network/transport stack against an arbitrary upstream.

#### 2. GitHub Actions macOS runner CI auto-skip of Keychain (STAB-06 / Success Criterion 4)

**Test:**
1. After Phase 5 wires the GitHub Actions matrix, inspect a workflow run on a macOS runner.
2. In the job log, confirm `burrow doctor` (or any auth-relevant command) prints `Credential store: file` (NOT `keychain`) and the `CI mode detected` notice.
3. Confirm no Keychain Allow dialog or `security` prompt appears.

**Expected:** Doctor reports file store + CI notice; no Keychain interaction.

**Why human:** Cannot reproduce darwin+CI codepath on local Linux. Phase 5 (CI infrastructure) provides the runner; verifier should re-run after Phase 5 wires the matrix.

#### 3. Empirical Bunny rate-limit threshold validation (STAB-02 risk)

**Test:**
1. With a real Bunny.net test account configured, run a sustained burst:
   `for i in {1..30}; do burrow api GET /pullzone & done; wait`
2. Observe stderr for backoff messages.
3. Check the test account dashboard for any rate-limit warnings, bans, or anomalous activity.

**Expected:** Smooth backoff via Retry-After/jitter; no account warnings; all requests eventually complete.

**Why human:** Requires a live Bunny.net account and willingness to risk account-level throttling; CI cannot legally do this. Maintainer must run the burst test against a test account before v1 ships and adjust DefaultRate downward if needed; outcome documented in CHANGELOG. Flagged as Risk in ROADMAP.md Phase 1.

### Gaps Summary

**No goal-blocking gaps.** All 5 ROADMAP success criteria are mechanically supported by code and tests. All 10 phase requirements (STAB-01..06 + TEST-01/02/06/07) are satisfied. The full test suite (`go test -race ./...`) is green across 9 packages. The build is clean (`go build ./...`), `go vet ./...` is clean, and the stdlib-only invariant is preserved (zero `golang.org/x/time/rate` source imports; only authorized exception is `golang.org/x/net` for STAB-04).

**One defense-in-depth gap (warning-level, not goal-blocking):** scrape_cmd.go has two bare-client fallbacks (sitemap subcommand line 115, run subcommand line 219) that construct `&http.Client{Timeout: 30 * time.Second}` WITHOUT installing `httputil.NewTransport`. The 01-06 SUMMARY claims these were re-installed; verification finds they were not. Production codepath via `NewApp` always equips `deps.HTTP` with the proper transport, so users never exercise this fallback. Tests do not exercise the nil-deps.HTTP path for scrape commands either. The fix is a 5-line change matching the pattern already used in api_cmd.go / endpoints_cmd.go / contracts_cmd.go. Recommend filing as a Phase 5 hygiene cleanup along with the deferred gofmt drift.

**Pre-existing gofmt drift (deferred):** `gofmt -l .` returns 14 files with trailing-blank-line / alignment drift that pre-dated Phase 1. Documented in `deferred-items.md` and verified out of scope per SCOPE BOUNDARY. CI gate would currently fail; recommend hygiene sweep before v1 ships.

**Three items require human verification** (live 100 MB stream, real GHA macOS runner, real Bunny burst) — see Human Verification Required section above. None of these can be automated without external infrastructure.

---

_Verified: 2026-05-03_
_Verifier: Claude (gsd-verifier)_
