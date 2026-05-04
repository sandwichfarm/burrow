# Phase 4: Shell Completions - Context

**Gathered:** 2026-05-04
**Status:** Ready for planning

<domain>
## Phase Boundary

Users can tab-complete `burrow` subcommands, flags, and known endpoint paths in bash, zsh, fish, and PowerShell without any network activity. Adds a `burrow completion <shell>` subcommand emitting a static script per shell + a hidden `burrow __complete endpoints` callback that prints contract endpoint paths offline (uses `contracts.Resolve()` from Phase 2 — disk + bundled fallback only, no network, no credential access).

**In scope:** COMP-01..03, TEST-08.
**Out of scope:** Resource-aware subcommands and their completion (post-v1); release/distribution wiring of completion scripts in goreleaser (Phase 5).

</domain>

<decisions>
## Implementation Decisions

### Completion Script Strategy
- **Static + dynamic hybrid:** scripts hardcode subcommands + common flags; endpoint paths come from a dynamic callback `burrow __complete endpoints` invoked at TAB-time by the shell. Cheap, offline, accurate.
- **`burrow __complete` is a hidden internal subcommand** (not in main help; documented as "internal use only"). Subcommand `endpoints` prints one path per line to stdout. Future: `__complete contract-paths` etc. as needed.
- **Implementation lives in `internal/burrow/completion_cmd.go`** (single file with embedded templates per shell via `//go:embed`).
- **Contract resolution:** uses existing `contracts.Resolve()` (Phase 2). It's already disk-only with bundled fallback — guaranteed offline. NO additional code path for completion.

### Endpoint Path Completion Surface
- **Suggest list:** all endpoint path strings from the contract (no method filter; user's freedom to call any endpoint).
- **Path placeholders:** preserved as `{paramName}` in suggestions. Users edit inline. Don't expand or strip.
- **`endpoints call` and `endpoints resolve` share the suggestion list.**
- **Flag completions per command:**
  - Global: `--output json|yaml|table|tsv`, `--debug`, `--no-color`, `--contract`, `--base-url`, `--config-dir`
  - `endpoints call`: + `--ignore-scope`, `--json`, `--file`, `--stdin`, `--no-auth`, `--pretty`
  - `version`: + `--json`
  - `auth login`: + `--key`, `--key-stdin`, `--store`
  - Other commands: their existing flag set

### Offline Test (TEST-08)
- **Mechanism:** Linux user-namespace via `unshare -n burrow completion bash > /dev/null` and `unshare -n burrow __complete endpoints > /dev/null`. Assert exit 0 AND duration <200ms.
- **Platform scope:** Linux only for the offline-isolation test. CI matrix runs the rest of Phase 4 tests on macOS + Windows (no network-isolation assertion needed there — completion is offline by construction).
- **Test location:** `internal/burrow/completion_offline_test.go` with `//go:build linux` constraint.
- **Skip in CI:** if `unshare -n` is unavailable (no permissions, sandboxed CI, etc.), `t.Skip` with a clear message. Mainline maintainer machine + GitHub Actions Linux runners should have the capability.

### goreleaser Compatibility (Risk)
- **Phase 4 includes a manual smoke test (documented in the plan SUMMARY):** build the binary, run `burrow completion bash > /tmp/burrow.bash`, source it in a fresh shell, tab-complete a real `burrow endpoints call <TAB>`. Document outcome.
- **Phase 5 references this smoke test** when configuring goreleaser's Homebrew Casks `bash_completion`/`zsh_completion`/`fish_completion` blocks.

### PowerShell Support
- **Functional but minimal:** subcommands + flags suggested via PowerShell's `Register-ArgumentCompleter` cmdlet. Endpoint path completion **NOT** wired in v1 (would require platform-specific dynamic callback shape; defer until users ask).
- **PowerShell-isms:** use `[CmdletBinding()]` + `Register-ArgumentCompleter -CommandName burrow ...`. Compatible with PowerShell 5+.

### Claude's Discretion
- Specific shell-script layout (single function per shell vs split helpers).
- Cache mechanism inside `__complete endpoints` if startup time becomes a problem (recommend none — bundled contract loads instantly, no cache needed).
- Ordering of suggestions in the script (alphabetical recommended for stability across runs).
- Naming of the hidden subcommand: `__complete` (pythonic) vs `_complete` vs `completion-helper` — planner picks; recommend `__complete` for visibility.

</decisions>

<code_context>
## Existing Code Insights

### Reusable Assets
- **`internal/contracts.Resolve(opts)`** — Phase 2's offline-by-construction loader; pass `ResolveOpts{Env: a.Env, ConfigDir: deps.Config.Dir}` (no `NoticeOnce` needed — completion shouldn't print notices).
- **`internal/cli.Command`** — supports nested subcommands; `__complete endpoints` is just another subcommand registered from `__complete`.
- **`internal/burrow/commands.go`** — top-level command tree; add `completion` and `__complete` here.
- **`go:embed`** — already used in `internal/contracts/embedded.go`; reuse the pattern for shell script templates.
- **Existing flag declarations** — derive completion lists from the same source of truth (the `cli.Command.Flags` field) so completions don't drift from reality.

### Established Patterns
- `*_test.go` table-driven; `t.Skip` for platform-specific tests; build constraints for OS-specific files.
- Stdlib only at runtime (`golang.org/x/net` is the only authorized exception; not used here).
- Sentinel errors via `errors.New(...)`; minimal helper functions.

### Integration Points
- **`internal/burrow/completion_cmd.go`** (NEW): `completionCommand` registering `bash`/`zsh`/`fish`/`powershell` subcommands; each emits its embedded script template to stdout. Plus `internalCompleteCommand` (hidden) with `endpoints` subcommand.
- **`internal/burrow/completion/templates/`** (NEW): `bash.sh`, `zsh.sh`, `fish.fish`, `powershell.ps1` — templates loaded via `//go:embed`.
- **`internal/burrow/commands.go`** — register `completion` and `__complete` in the top-level command tree. `__complete` should NOT appear in `burrow --help` (use a `Hidden bool` field on `cli.Command` if it exists; otherwise add one).

</code_context>

<specifics>
## Specific Ideas

- **Bash template highlights:** `complete -F _burrow burrow`; `_burrow` function uses `COMP_WORDS` to determine context; calls `burrow __complete endpoints` for `endpoints call` / `endpoints resolve` argument position.
- **Zsh template:** `compdef _burrow burrow`; uses `_arguments` for flag suggestions, calls `__complete endpoints` for path lists.
- **Fish template:** `complete -c burrow -n '__fish_use_subcommand' -a 'auth api endpoints contracts scrape config doctor version completion'`; `complete -c burrow -n '__fish_seen_subcommand_from endpoints; and __fish_seen_subcommand_from call' -a "(burrow __complete endpoints)"`.
- **PowerShell template:** `Register-ArgumentCompleter -CommandName burrow -ScriptBlock { param($wordToComplete, $commandAst, $cursorPosition) ... }` — subcommand + flag matching only.
- **Test fixtures:** `internal/burrow/testdata/completion_test_contract.json` — small fixture with 5 endpoints across the three scopes.
- **Performance budget:** `__complete endpoints` should run in <50ms on a cold start. Bundled contract has 202 endpoints; reading + emitting paths is trivial.

</specifics>

<deferred>
## Deferred Ideas

- **Endpoint path completion in PowerShell** — defer to v2 if users ask; bash/zsh/fish coverage is the priority.
- **Tab-completion for HTTP methods** (`burrow api <TAB>` → `GET POST PUT ...`) — Phase 4 stays focused on subcommands+flags+paths; method completion is trivial to add later.
- **Param-aware completion** (`/v1/pullzone/{id}` → suggesting actual zone IDs from a recent API call) — explicitly v2; would require auth + network.
- **Completion installation helper** (`burrow completion install bash` writing to user's profile) — out of scope; users source manually or via package manager (Phase 5 handles distribution).
- **Method-filtered path suggestions** — defer; current policy is method-agnostic suggestion.

</deferred>
