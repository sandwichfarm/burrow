---
gsd_state_version: 1.0
milestone: v1.0.0
milestone_name: milestone
status: completed
stopped_at: Completed 05-10-PLAN.md (REL-08, CICD-03, TEST-10 closed — Phase 5 mechanically complete)
last_updated: "2026-05-05T11:14:25.224Z"
last_activity: 2026-05-05
progress:
  total_phases: 5
  completed_phases: 5
  total_plans: 39
  completed_plans: 39
  percent: 100
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-05-03)

**Core value:** A trustworthy, scriptable Bunny.net CLI that anyone can install in one command and use safely in CI.
**Current focus:** Phase 05 — oss-hygiene-release-cicd

## Current Position

Phase: 05
Plan: Not started
Status: Milestone complete
Last activity: 2026-05-05

Progress: [██████████] 100%

## Performance Metrics

**Velocity:**

- Total plans completed: 31
- Average duration: — min
- Total execution time: 0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 02 | 8 | - | - |
| 03 | 9 | - | - |
| 04 | 3 | - | - |
| 05 | 11 | - | - |

**Recent Trend:**

- Last 5 plans: —
- Trend: —

*Updated after each plan completion*
| Phase 01-http-stability-credential-hardening P00 | 8 | 3 tasks | 14 files |
| Phase 01-http-stability-credential-hardening P01 | 2min | 1 tasks | 1 files |
| Phase 01-http-stability-credential-hardening P03 | 3min | 2 tasks | 5 files |
| Phase 01 P02 | 2min | 2 tasks | 2 files |
| Phase 01 P04 | 9min | 2 tasks | 2 files |
| Phase 01-http-stability-credential-hardening P05 | 4min | 3 tasks | 4 files |
| Phase 01-http-stability-credential-hardening P06 | 5min | 3 tasks | 5 files |
| Phase 01-http-stability-credential-hardening P07 | 4min | 3 tasks | 6 files |
| Phase 02-contract-bundling-key-scope P00 | 6min | 3 tasks | 15 files |
| Phase 02-contract-bundling-key-scope P01 | 5min | 3 tasks | 3 files |
| Phase 02-contract-bundling-key-scope P04 | 3min | 2 tasks | 2 files |
| Phase 02-contract-bundling-key-scope P02 | 5min | 2 tasks | 6 files |
| Phase 02-contract-bundling-key-scope P06 | 5min | 3 tasks | 4 files |
| Phase 02 P07 | 5min | 3 tasks | 3 files |
| Phase 03-output-formatter-ux-polish P00 | 6min | 3 tasks | 19 files |
| Phase 03-output-formatter-ux-polish P01 | 4min | 3 tasks | 10 files |
| Phase 03 P02 | 8m14s | 1 tasks | 2 files |
| Phase 03-output-formatter-ux-polish P03 | 7min | 2 tasks | 5 files |
| Phase 03-output-formatter-ux-polish P05 | 4min | 1 tasks | 3 files |
| Phase 03 P04 | 3min | 1 tasks | 2 files |
| Phase 03-output-formatter-ux-polish P06 | 2min | 1 tasks | 4 files |
| Phase 03-output-formatter-ux-polish P07 | 4min | 2 tasks | 10 files |
| Phase 03-output-formatter-ux-polish P08 | 13min | 3 tasks | 8 files |
| Phase 04-shell-completions P00 | 2min | 2 tasks | 2 files |
| Phase 04-shell-completions P01 | 4min | 3 tasks | 10 files |
| Phase 04-shell-completions P02 | 1min | 2 tasks | 1 files |
| Phase 05-oss-hygiene-release-cicd P00 | <1 min | 1 tasks | 1 files |
| Phase 05-oss-hygiene-release-cicd P02 | 1m13s | 2 tasks | 4 files |
| Phase 05-oss-hygiene-release-cicd P03 | 1m22s | 1 tasks | 1 files |
| Phase 05-oss-hygiene-release-cicd P04 | 54s | 1 tasks | 1 files |
| Phase 05-oss-hygiene-release-cicd P05 | 34s | 1 tasks | 1 files |
| Phase 05-oss-hygiene-release-cicd P06 | 4 min | 1 tasks | 3 files |
| Phase 05-oss-hygiene-release-cicd P07 | <1 min | 1 tasks | 1 files |
| Phase 05-oss-hygiene-release-cicd P08 | 3 min | 2 tasks | 4 files |
| Phase 05-oss-hygiene-release-cicd P09 | 1 min | 1 tasks | 1 files |
| Phase 05-oss-hygiene-release-cicd P10 | 55s | 1 tasks | 1 files |

## Accumulated Context

### Decisions

Decisions are logged in PROJECT.md Key Decisions table.
Recent decisions affecting current work:

- Roadmap: Tests folded into producing phases (not a standalone Phase 6) — each phase is self-verifying
- Roadmap: OSS hygiene + release + CI/CD merged into single Phase 5 (all share the same v1-tag gate)
- Roadmap: HYG-01 (LICENSE choice: MIT vs Apache-2.0) is a requirements gate — must be resolved before Phase 5 planning begins
- [Phase 01-http-stability-credential-hardening]: 01-00 used Approach B (t.Skip+godoc) for credentials/burrow tests vs Approach A (compile-RED) for httputil/readme — preserved existing PASS state per orchestrator note while still pinning future-symbol contracts
- [Phase 01-http-stability-credential-hardening]: wellformed.html SSR fixture is synthetic — Bunny docs page is fully CSR (live curl returned 0 ssr-props matches in 760KB); used plan's documented synthesis fallback
- [Phase 01-http-stability-credential-hardening]: BoundedRead uses io.LimitReader(r, cap+1) overflow-detection idiom; truncated slice is exactly cap bytes; ErrTruncated sentinel checkable via errors.Is
- [Phase 01-http-stability-credential-hardening]: BURROW_MAX_RESPONSE_SIZE env override: positive int64 only; invalid/zero/negative silently fall back to DefaultMaxBodySize (100 MB) — same shape applies to BURROW_RATE_LIMIT/BURROW_RATE_BURST in 01-03
- [Phase 01-http-stability-credential-hardening]: Reason strings in Diagnostics are verbatim and consumer-ready; 01-07 renders directly to stderr without interpolation
- [Phase 01-http-stability-credential-hardening]: Forced BURROW_CREDENTIAL_STORE returns zero Diagnostics (user choice, not fallback); 01-07 must NOT warn in this case
- [Phase 01-http-stability-credential-hardening]: IsCI duplicated intentionally in internal/credentials/ci.go and internal/httputil/ci.go; promotion to internal/util/ deferred until third caller
- [Phase 01]: Plan 01-02: TokenBucket exported (NewTokenBucket constructor); RateLimitedTransport uses flat fields; RateLimitOptions.Burst is int matching EnvBurst; in-house token bucket (no x/time/rate)
- [Phase 01]: Plan 01-02: IsCI duplicated in internal/httputil/ci.go and (per 01-06) internal/credentials/ci.go to avoid cross-package import; ~5 LOC each. Promote to internal/envutil if a third consumer emerges
- [Phase 01]: 01-04: ParseRetryAfter and FullJitter exported (capital P/F) per RED test contract; plan code-block was lowercase
- [Phase 01]: 01-04: Options struct exposes Base http.RoundTripper field (not in plan) for test injection of mock RoundTripper; production callers leave nil and NewTransport clones DefaultTransport
- [Phase 01]: 01-04: Defensive body-replay guard (req.Body!=nil && req.GetBody==nil disables retry) added beyond plan; protects forward-looking callers since today only retryable methods reach the gate
- [Phase 01-http-stability-credential-hardening]: Plan 01-05: golang.org/x/net pinned to v0.34.0 (not @latest=v0.53.0) — v0.35.0+ require Go 1.23+, would force project go directive bump from 1.21
- [Phase 01-http-stability-credential-hardening]: Plan 01-05: Walker is primary, regex is fallback (extractDataInitialPropsHTML first; extractDataInitialPropsRegex on walker error); walker error returned on total dispatcher failure for clearer diagnostic
- [Phase 01-http-stability-credential-hardening]: Plan 01-05: ShapeHash = SHA-256 over alphabetically-sorted top-level keys (NULL-byte separated); baked baseline 8cd1a0ba36f5f29ed7795b68961bc15e4ad9150d9e5b14e8e4bdcd4f3bc8822d covers 5 keys (apiDefinitions, document, oasPublicUrl, reqUrl, sidebar); shape drift = warn-and-continue, not hard error
- [Phase 01-http-stability-credential-hardening]: Plan 01-05: ExtractRawProps exported on internal/readme so 01-06 contracts_cmd.go can call CheckShape on raw SSR JSON without re-marshalling HubProps
- [Phase 01-http-stability-credential-hardening]: Kept bare-client fallbacks in command code with NewTransport installed (not deleted) to prevent regressions if any test path bypasses NewApp.
- [Phase 01-http-stability-credential-hardening]: Retained fetchURL as a thin httpClient.Do + BoundedRead wrapper (not inlined) to keep header injection and 4xx branching DRY across the 3 sync call sites.
- [Phase 01-http-stability-credential-hardening]: ErrTruncated raised to ExitCodeError with %w wrapping so errors.Is still works for callers and CI scripts can detect via non-zero exit code.
- [Phase 01-http-stability-credential-hardening]: Plan 01-07: Tri-state auth-login warning (Warning on AutoFellBackToFile / soft Note on forced file / silent on native); doctor file-store predicate uses OR (storeName==file || AutoFellBackToFile) so forced-file users still see the WARNING; CI notice placed before Tools section.
- [Phase 02-contract-bundling-key-scope]: Plan 02-00: Used Approach B (t.Skip + godoc-as-active-code) for all 36 RED stubs — Approach A would block 'go build ./...' and freeze every other test in the project
- [Phase 02-contract-bundling-key-scope]: Plan 02-00: storage_fallback.json holds exactly 4 ops (file PUT/GET/DELETE + dir-list GET) per RESEARCH.md correction — original CONTEXT estimated ~12 but Edge Storage's documented surface is 4
- [Phase 02-contract-bundling-key-scope]: Plan 02-00: data/contract.json committed as 2-endpoint stub (account+storage) so 02-01's //go:embed compiles on first try — replaced with maintainer regen output in 02-01
- [Phase 02-contract-bundling-key-scope]: Plan 02-00: doctor RED stubs use substring assertions (host names, 'ok', 'fail') rather than exact phrasing so 02-06 implementer picks final wording while contract stays pinned
- [Phase 02-contract-bundling-key-scope]: 02-01: Live Storage spec used (4 ops); storage_fallback.json not exercised. All 5 Source URLs are canonical (rewrote file:/tmp/... to canonical spec URLs to fix CONT-02 traceability gap in import-openapi --file).
- [Phase 02-contract-bundling-key-scope]: 02-04: --ignore-scope flag suppresses scope warning only; deprecated warning fires regardless and is not suppressible (hard signal). Lean approach — did not refactor !explicitBaseURL gate; 02-05 owns BaseURLFor unification.
- [Phase 02-contract-bundling-key-scope]: Renamed contracts.Source struct to SourceSpec to free 'Source' name for the resolution-chain enum (per plan 02-02 must_haves locked 'type Source string')
- [Phase 02-contract-bundling-key-scope]: ResolveOpts.NoticeOnce *sync.Once field (vs package-level Reset helper) — tests pass &sync.Once{} per case so the package-level bundledNoticeOnce never leaks across t.Run blocks
- [Phase 02-contract-bundling-key-scope]: Explicit os.Stat pre-check on flag/env Resolve branches because contracts.Load() returns (Default(), nil) on os.ErrNotExist by design — without the pre-check, missing --contract path would silently return empty contract instead of erroring per CONT-03
- [Phase 02-contract-bundling-key-scope]: Plan 02-06: probeBaseURLs uses sync.WaitGroup + buffered-channel semaphore (stdlib only, no errgroup); probeMaxInFlight=4, probeTimeout=5s; OK() = status in [200, 500); never sets AccessKey (built via http.NewRequestWithContext directly, NOT bunny.Client.NewRequest)
- [Phase 02-contract-bundling-key-scope]: Plan 02-06: doctor uses aggregate-report mode (exits 0 even on probe/validation failures); Connectivity section placed AFTER Tools (env-vars → CI notice → Tools → Connectivity); Phase 1 output preserved verbatim — all 3 Phase 1 doctor tests still PASS
- [Phase 02-contract-bundling-key-scope]: Plan 02-06: per-service env vars (BURROW_STREAM_BASE_URL, BURROW_STORAGE_BASE_URL) reported via bunny.EnvStreamBaseURL/EnvStorageBaseURL constants — no literal-string drift (RESEARCH.md Pitfall 7); Phase 2 mechanically complete (all CONT-01..07, TEST-05, TEST-09 RED tests are GREEN)
- [Phase 02]: Plan 02-07: Closed Phase 2 user-visible gap by wiring 5 contracts.Load callsites in endpoints list/resolve/call and contracts show/validate to contracts.Resolve. Read-command flag defaults changed to '' so the env -> config -> bundled chain is preserved. Sync/init/import-openapi keep Load (write-path).
- [Phase 03-output-formatter-ux-polish]: Used Approach B (t.Skip + godoc-as-active-code) for 72 Phase 3 RED stubs to keep go build ./... clean throughout the phase
- [Phase 03-output-formatter-ux-polish]: Pinned gopkg.in/yaml.v3 v3.0.1 as TEST-ONLY dep — kept alive by yaml_test.go import; verified zero non-test imports via grep invariant
- [Phase 03-output-formatter-ux-polish]: Single placeholder file per package (format.go + phase3_placeholders.go) declaring all Phase 3 symbols so test files compile against locked interfaces today
- [Phase 03-output-formatter-ux-polish]: Value-typed Formatter receivers: For returns jsonFormatter{} / tsvFormatter{} / yamlFormatter{} / tableFormatter{} by value, not pointer; zero-size structs cost nothing to copy and reflect.TypeOf comparison is unambiguous
- [Phase 03-output-formatter-ux-polish]: ErrUnknownFormat sentinel wrapped via fmt.Errorf %w: callers can errors.Is-check while error message still surfaces offending name and supported list
- [Phase 03-output-formatter-ux-polish]: tsvFormatter on empty []Tabler emits a single newline (the natural fmt.Fprintln join-empty result); avoids special-case branching, documented in TestTSV_EmptyData
- [Phase 03-output-formatter-ux-polish]: yaml/table skeleton structs return package-private not-implemented sentinels (errYAMLNotImplemented, errTableNotImplemented) instead of panicking; misuse fails loudly without taking the process down
- [Phase 03]: Context-sensitive needsQuoting: : and # ambiguity per YAML 1.2 spec rules (URLs stay plain) — single deviation from RESEARCH Pattern 3 reference code
- [Phase 03]: JSON round-trip pre-pass as canonical normalizer for YAML emitter (yaml.go) and table reflection fallback (03-03) — same idiom for any future format
- [Phase 03-output-formatter-ux-polish]: DebugTransport AccessKey check uses strings.EqualFold (not exact-case) to handle Go's net/http canonicalization that turns Set('AccessKey',...) into 'Accesskey' — strict-case match would silently leak the production AccessKey value via --debug.
- [Phase 03-output-formatter-ux-polish]: DebugTransport sits OUTERMOST in the middleware stack so each retry attempt logs separately (RESEARCH Pattern 7); composition is App.Run's responsibility (lands in 03-08).
- [Phase 03]: ColorEnabled three-gate order: --no-color flag → NO_COLOR env (presence-not-value, no-color.org) → IsTTY (via os.File.Stat().Mode()&os.ModeCharDevice). Stdlib-only, no golang.org/x/term.
- [Phase 03]: Use os.Pipe() write end (not /dev/null) as deterministic non-TTY *os.File in TTY-detection tests. /dev/null IS a character device on Linux so ModeCharDevice is set; pipes are FIFOs and reliably fail the check.
- [Phase 03]: Structured-formats-never-colored regression test in color_test.go iterates json|yaml|tsv and asserts !bytes.Contains(output, []byte{0x1b}). Locks UX-06's CONTEXT lock as a runtime invariant rather than convention.
- [Phase 03-output-formatter-ux-polish]: version --json wire shape locked: {version, commit, date, go_version} exactly 4 keys, snake_case, single-line JSON + \n
- [Phase 03-output-formatter-ux-polish]: Examples field omitted from versionCommand cli.Command literal (cli.Command lacks Examples field today; plan 03-07 introduces it)
- [Phase 03-output-formatter-ux-polish]: Static rootHelpGroups slice + 'Other:' fallback section: declarative grouping with grep-friendly mapping; future commands without group registration still render under 'Other:' rather than disappearing.
- [Phase 03-output-formatter-ux-polish]: Examples []string (not Examples Example struct): simplest possible shape; aligns with curl/git/docker --help; per-leaf literals co-located with command definitions for navigability.
- [Phase 03]: Plan 03-08: extractGlobalFlags preprocessor recognizes --debug/--no-color in any position; '--' switches to passthrough; avoids reworking cli.Runner.parseGlobal
- [Phase 03]: Plan 03-08: DebugTransport re-wrap happens in App.Run AFTER global parse, BEFORE initDeps (so deps.HTTP captures wrapped client). Avoids threading --debug through httputil.Options
- [Phase 03]: Plan 03-08: api --output table|tsv politely errors with hint pointing at json|yaml; passthrough remains default (no flag) for binary payloads
- [Phase 03]: Plan 03-08: doctor build-once-render-twice — DoctorReport populated unconditionally; --output decides whether to dispatch to formatter or run existing human render block (reuses same locals)
- [Phase 03]: Plan 03-08: empty endpoints list/resolve emit '[]' (json) or empty table; '(none)' / '(no matches)' courtesy on stderr only when --output table; resolve no-match retains ExitError code
- [Phase 04-shell-completions]: Plan 04-00: Approach B (t.Skip + godoc-as-active-code) used for 9 Phase 4 RED stubs — same precedent as 02-00 / 03-00. Build & test stay GREEN through Wave 0; Wave 1 has a mechanical RED→GREEN target.
- [Phase 04-shell-completions]: Plan 04-00: completion_test_contract.json is hand-authored (5 endpoints exactly: 3 with {param} placeholders, 1 each scope). Minimal shape (method/path/key_scope only) forces __complete endpoints to read only Endpoint.Path.
- [Phase 04-shell-completions]: Plan 04-00: completion_cmd_test.go imports only the testing package — godoc bodies (referencing context/strings/http/filepath/sync) document Wave 1 imports without committing today; avoids unused-import build breaks if Wave 1 reshapes helpers.
- [Phase 04-shell-completions]: Plan 04-01: cli.Command.Hidden field as render-only filter (printRootHelp grouped+Other) — routing untouched; subcommand-level help suppression deferred to future plan if needed (D-07 minimum)
- [Phase 04-shell-completions]: Plan 04-01: panicTransport http.RoundTripper test seam proves D-06 offline-by-construction without elaborate Store stubbing — App.HTTP swap is sufficient because handler must never call a.HTTP.Do or deps.Creds.ResolveAPIKey
- [Phase 04-shell-completions]: Plan 04-01: caller-private &sync.Once{} + Stderr=io.Discard on every contracts.Resolve call from completion handler — defense-in-depth ensuring D-04 holds even if a future Resolve change adds a new notice path
- [Phase 04-shell-completions]: Plan 04-01: alphabetical sort of __complete endpoints output via sort.Strings — stable across runs, helps users browse, no perceptible cost on 202 strings
- [Phase 04-shell-completions]: Plan 04-01: PowerShell template subcommand+flag only (no __complete endpoints invocation) — D-08 enforced by literal !strings.Contains in TestCompletion_PowerShellScriptEmitted; bash/zsh/fish wire dynamic paths
- [Phase 04-shell-completions]: Plan 04-02: Probe-then-skip protocol with 2s unshare -rn true probe → t.Skip with verbose underlying-error message; robust against hardened kernels (kernel.unprivileged_userns_clone=0), Docker without --cap-add, and sandboxed CI
- [Phase 04-shell-completions]: Plan 04-02: 200ms latency budget assertion wraps only cmd.Run() — not the go build into t.TempDir(); build cost excluded so the assertion measures production behavior, not toolchain state
- [Phase 04-shell-completions]: Plan 04-02: COMP-03 satisfied by belt-and-suspenders pair — 04-01 panicTransport unit test (in-process, every CI run) + 04-02 //go:build linux unshare -rn process test (kernel-level, defense-in-depth) — together blocking accidental network sneak-ins from merging unnoticed
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-00: Used SPDX-canonical MIT text (USE OR OTHER DEALINGS), not the plan-body paraphrase, so goreleaser/Homebrew/AUR/Scoop license parsers read MIT cleanly per HYG-01 must-haves.
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-02: GitHub Issue Forms (YAML) chosen over legacy markdown — required-field gates and OS dropdown unavailable in markdown variant
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-02: contact_links route security disclosures to /security/advisories/new and questions to /discussions — keeps Issues focused on bugs/features only; blank_issues_enabled=false enforces form usage
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-02: PR template checklist gates make test / gofmt / go vet / CHANGELOG / Conventional Commits / no-new-runtime-deps — single source of truth for review criteria; links to CONTRIBUTING.md from plan 05-01
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-03: Reproduced CONTEXT.md 'specifics' Phase 1-5 highlights verbatim into [1.0.0] entry — pinning bullet wording 1:1 keeps SUMMARY traceability tight
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-03: YYYY-MM-DD placeholder retained on [1.0.0] heading (maintainer fills at tag time); footer compare/release link refs included pre-tag — they're inert today and resolve once v1.0.0 is tagged
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-04: README install pattern: H2 Install -> per-channel H3 (Homebrew, AUR, Scoop, Pre-built binary, From source); source-build path demoted to last H3 with H4 sub-sections; cosign verify-blob recipe uses --certificate-identity-regexp (regexp, not exact) so verify recipe stays valid across release tags
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-05: golangci-lint v2 schema chosen — formatters block (gofmt, goimports) split from linters block per v2 spec; default: none + explicit enable list ensures only the 7 CONTEXT.md-locked linters run
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-05: max-issues-per-linter: 0 and max-same-issues: 0 set explicitly to override golangci-lint default 3-same-issue cap — CI surfaces every violation
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-06: Corrected mango import paths — github.com/muesli/mango/mcobra and /mpkg do not exist as packages under mango v0.2.0; cobra adapter is the standalone github.com/muesli/mango-cobra v1.3.0 module, mpkg has no upstream module. Used go mod tidy -tags=tools to keep build-tagged blank imports as direct requires rather than indirect.
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-06: //go:build tools constraint verified to keep mango ecosystem out of cmd/burrow runtime closure — go list -deps ./cmd/burrow | grep muesli returns 0; v1 binary remains stdlib + golang.org/x/net only.
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-07: ci.yml replaces 3-cell placeholder (Go 1.21.x only) with full 6-cell matrix (Go 1.21+1.22 × ubuntu/macos/windows) + lint + vuln jobs in single overwrite — placeholder lacked Go 1.22, lint job, vuln job, concurrency, and permissions scoping
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-07: golangci-lint-action@v6 + version pin v2.0 (matches .golangci.yml schema from Plan 05-05); govulncheck@latest acceptable for vuln scanner (DB updates daily); race detector Linux-only per CONTEXT lock; CI triggers narrowed to push.branches=[main] + pull_request.branches=[main] for clean merge-gate semantics
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-08: Used mango.NewManPage + mango.NewCommand + custom fixedTimeBuilder wrapper (intercepts Heading() to substitute pinned timestamp) instead of hand-rolling roff. mango handles synopsis/options/commands section ordering for free; wrapper makes output byte-deterministic.
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-08: Added (*App).Commands() public accessor and refactored Run() command-tree construction into (*App).buildCommands(deps) — generator reads static metadata via zero appDeps{} because Run/Flags closures don't deref deps until invoked. Keeps the manpage in sync with the actual CLI without duplicating the command list.
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-08: Pinned fixedDate=2026-05-05 / fixedVersion=1.0.0 as compile-time constants (manpage timestamp is the manpage author date, not the build date — pinning beats reading $(shell date) which would re-break idempotency). Stale dates harmless.
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-08: Gitignored /man/ rather than committing burrow.1 — generated artifact regenerated on every `make manpages` invocation and bundled into release archives by goreleaser (Plan 09); committing creates dirty diffs whenever a maintainer regenerates locally.
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-09: homebrew_casks (not formulas) chosen — Casks supports manpages: + completions: blocks natively and matches the existing sandwich/homebrew-tap repo per CONTEXT.md
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-09: skip_upload: auto on every distribution channel (homebrew/aurs/scoops) — snapshot/dry-run goreleaser invocations don't pollute external tap/AUR/scoop-bucket repos; only real v* tag releases publish
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-09: AUR package name burrow-bin (Arch binary-package convention for Go projects); maintainer email sandwich.farm@protonmail.com; private_key reads from {{ .Env.AUR_KEY }} so secret stays in GitHub Actions, never repo
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-09: pre-build hook runs make manpages (not direct go run ./cmd/burrow-manpages) — keeps Plan 08's Makefile as the single source of truth for the manpage generator path; no drift risk
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-09: ldflags use .Version/.ShortCommit/.CommitDate (not .Date) — .CommitDate is the deterministic commit timestamp goreleaser computes; ensures reproducible builds when paired with -trimpath + mod_timestamp
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-10: Workflow-level permissions block (id-token: write + contents: write) — declarative top-of-file scoping for OIDC + GitHub release publishing per CONTEXT.md lock
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-10: TEST-10 version-drift assertion implemented as dedicated workflow step BEFORE goreleaser — failing exits with ::error:: annotation so no archives upload and no Homebrew/AUR/Scoop pushes happen on a drifted tag
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-10: cosign v2.4.1 + syft v1.18.1 explicitly pinned (not @latest) for reproducibility; future bumps are deliberate diff-able events
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-10: Pre-flight make manpages step kept BEFORE goreleaser despite goreleaser before-hook redundancy — surfaces manpage-generator failures as their own step in the run UI rather than buried in goreleaser stdout
- [Phase 05-oss-hygiene-release-cicd]: Plan 05-10: No matrix in release job — cross-compilation happens INSIDE goreleaser via Go native cross-compile on single ubuntu runner; matrix would multiply runner time without value

### Pending Todos

None yet.

### Blockers/Concerns

- **Phase 1 risk**: Bunny rate-limit thresholds are LOW confidence (official docs 404'd). Implement conservative defaults; validate empirically against real Bunny endpoints before Phase 1 ships.
- **Phase 2 risk**: Storage API OpenAPI spec URL listed as relative path — verify it resolves before building the import pipeline.
- **Phase 4 risk**: goreleaser `generate_completions_from_executable` compatibility with non-Cobra CLI needs a test run during Phase 4.
- **Phase 5 gate**: LICENSE decision (MIT vs Apache-2.0) must be made before Phase 5 begins.

## Session Continuity

Last session: 2026-05-05T10:23:15.861Z
Stopped at: Completed 05-10-PLAN.md (REL-08, CICD-03, TEST-10 closed — Phase 5 mechanically complete)
Resume file: None

## Deferred Items

Items acknowledged and deferred at v1.0.0 milestone close on 2026-05-05:

| Category | Phase | Item | Status |
|----------|-------|------|--------|
| HUMAN-UAT | 01 | 100MB stream truncation manual test | partial |
| HUMAN-UAT | 01 | Per-host rate-limit live test against real API | partial |
| HUMAN-UAT | 01 | Each credential-store backend failure-mode walkthrough | partial |
| HUMAN-UAT | 02 | Maintainer regen pipeline gap-3 | partial |
| HUMAN-UAT | 02 | CONT-02 re-author from 5 official OpenAPI specs only | partial |
| HUMAN-UAT | 02 | CONT-04 sync merge-with-user_defined CI exercise | partial |
| HUMAN-UAT | 05 | Create sandwich/homebrew-tap repo + HOMEBREW_TAP_GITHUB_TOKEN | partial |
| HUMAN-UAT | 05 | AUR account, SSH key, AUR_KEY secret | partial |
| HUMAN-UAT | 05 | sandwich/scoop-bucket repo + SCOOP_GITHUB_TOKEN | partial |
| HUMAN-UAT | 05 | Branch protection on main per CONTRIBUTING.md | partial |
| HUMAN-UAT | 05 | Goreleaser snapshot dry-run before tagging v1.0.0 | partial |
| HUMAN-UAT | 05 | Tag v1.0.0 and observe end-to-end release pipeline | partial |
| HUMAN-UAT | 05 | Cosign verify-blob on a published archive | partial |
| HUMAN-UAT | 05 | Substitute YYYY-MM-DD placeholder in CHANGELOG.md | partial |
| Verification | 01 | 01-VERIFICATION.md status | human_needed |
| Verification | 02 | 02-VERIFICATION.md status | human_needed |
| Verification | 05 | 05-VERIFICATION.md status | human_needed |
