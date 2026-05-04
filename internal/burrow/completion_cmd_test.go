// Package burrow Phase 4 completion command tests.
//
// RED stubs (Approach B): every test in this file is t.Skip-gated until
// Wave 1 (04-01-PLAN) lands the completionCommand + internalCompleteCommand
// factories. The Skip messages name the exact symbols + observable behavior
// to flip to GREEN. Build stays green; test suite stays runnable through
// Wave 0.
//
// Locked CONTEXT decisions pinned by these stubs:
//
//   - D-01: completionCommand registers 4 subcommands: bash, zsh, fish,
//     powershell.
//   - D-02: each subcommand emits its embedded script template to a.Out
//     (stdout) only.
//   - D-03: hidden internal __complete subcommand with one child:
//     endpoints.
//   - D-04: __complete endpoints uses contracts.Resolve(ResolveOpts{
//     Env: a.Env, ConfigDir: deps.Config.Dir}) with a private *sync.Once
//     so the bundled-fallback notice never reaches stderr.
//   - D-05: __complete endpoints prints all paths, one per line,
//     placeholders preserved verbatim.
//   - D-06: __complete endpoints does NOT touch network and does NOT call
//     deps.Creds.
//   - D-07: completion subcommands surface in `burrow --help`; __complete
//     is hidden (NOT in help) via cli.Command.Hidden (added in Wave 1).
//   - D-08: PowerShell template is subcommand+flag only (no endpoint paths
//     in v1).
package burrow

import (
	"testing"
)

// TestCompletion_BashScriptEmitted pins D-01/D-02: a `bash` subcommand under
// `burrow completion` emits the embedded bash template to stdout.
//
// When Wave 1 lands:
//
//	app, out, _ := newCompletionTestApp(t)
//	if code := app.Run(context.Background(), []string{"completion", "bash"}); code != 0 {
//	    t.Fatalf("expected exit 0; got %d", code)
//	}
//	if !strings.Contains(out.String(), "complete -F _burrow burrow") {
//	    t.Fatalf("bash script missing required directive; got %q", out.String())
//	}
//	if out.Len() == 0 {
//	    t.Fatalf("expected non-empty script on stdout")
//	}
func TestCompletion_BashScriptEmitted(t *testing.T) {
	t.Skip("RED — Wave 1 (04-01): completionCommand factory + bash subcommand emitting embedded bash template to a.Out")
}

// TestCompletion_ZshScriptEmitted pins D-01/D-02: a `zsh` subcommand under
// `burrow completion` emits the embedded zsh template to stdout.
//
// When Wave 1 lands:
//
//	app, out, _ := newCompletionTestApp(t)
//	if code := app.Run(context.Background(), []string{"completion", "zsh"}); code != 0 {
//	    t.Fatalf("expected exit 0; got %d", code)
//	}
//	if !strings.Contains(out.String(), "compdef _burrow burrow") {
//	    t.Fatalf("zsh script missing compdef directive; got %q", out.String())
//	}
func TestCompletion_ZshScriptEmitted(t *testing.T) {
	t.Skip("RED — Wave 1 (04-01): completionCommand zsh subcommand emitting embedded zsh template to a.Out")
}

// TestCompletion_FishScriptEmitted pins D-01/D-02: a `fish` subcommand under
// `burrow completion` emits the embedded fish template to stdout, including
// the dynamic endpoints clause that calls `burrow __complete endpoints`.
//
// When Wave 1 lands:
//
//	app, out, _ := newCompletionTestApp(t)
//	if code := app.Run(context.Background(), []string{"completion", "fish"}); code != 0 {
//	    t.Fatalf("expected exit 0; got %d", code)
//	}
//	if !strings.Contains(out.String(), "complete -c burrow") {
//	    t.Fatalf("fish script missing complete directive; got %q", out.String())
//	}
//	if !strings.Contains(out.String(), "__fish_seen_subcommand_from endpoints") {
//	    t.Fatalf("fish script missing endpoints subcommand clause; got %q", out.String())
//	}
func TestCompletion_FishScriptEmitted(t *testing.T) {
	t.Skip("RED — Wave 1 (04-01): completionCommand fish subcommand emitting embedded fish template to a.Out")
}

// TestCompletion_PowerShellScriptEmitted pins D-01/D-02/D-08: a `powershell`
// subcommand emits a Register-ArgumentCompleter template covering subcommands
// and flags only — endpoint path completion is NOT wired in v1.
//
// When Wave 1 lands:
//
//	app, out, _ := newCompletionTestApp(t)
//	if code := app.Run(context.Background(), []string{"completion", "powershell"}); code != 0 {
//	    t.Fatalf("expected exit 0; got %d", code)
//	}
//	if !strings.Contains(out.String(), "Register-ArgumentCompleter -CommandName burrow") {
//	    t.Fatalf("powershell script missing Register-ArgumentCompleter; got %q", out.String())
//	}
//	if strings.Contains(out.String(), "__complete endpoints") {
//	    t.Fatalf("D-08: powershell template must NOT call __complete endpoints; got %q", out.String())
//	}
func TestCompletion_PowerShellScriptEmitted(t *testing.T) {
	t.Skip("RED — Wave 1 (04-01): completionCommand powershell subcommand emitting embedded ps1 template to a.Out (subcommand+flag only — D-08; no endpoint path completion)")
}

// TestCompletion_HiddenInRootHelp pins D-07: cli.Command.Hidden (new field in
// Wave 1) suppresses `__complete` from `burrow --help` while `completion`
// remains visible.
//
// When Wave 1 lands:
//
//	app, out, _ := newCompletionTestApp(t)
//	_ = app.Run(context.Background(), []string{"--help"})
//	help := out.String()
//	if !strings.Contains(help, "completion") {
//	    t.Fatalf("expected `completion` in root help; got %q", help)
//	}
//	if strings.Contains(help, "__complete") {
//	    t.Fatalf("D-07: __complete must NOT appear in root help; got %q", help)
//	}
func TestCompletion_HiddenInRootHelp(t *testing.T) {
	t.Skip("RED — Wave 1 (04-01): cli.Command.Hidden field + __complete suppressed from `burrow --help`; `completion` visible (D-07)")
}

// TestInternalComplete_EndpointsListed pins D-03/D-05: the hidden
// `__complete endpoints` subcommand prints every contract path on its own
// line. Driven by the offline fixture testdata/completion_test_contract.json
// (5 endpoints across account/storage/stream key_scope).
//
// When Wave 1 lands:
//
//	fixture := filepath.Join("testdata", "completion_test_contract.json")
//	abs, _ := filepath.Abs(fixture)
//	env := map[string]string{"BURROW_CONTRACT_PATH": abs, "BURROW_CONFIG_DIR": t.TempDir()}
//	app, out, _ := newCompletionTestAppWithEnv(t, env)
//	if code := app.Run(context.Background(), []string{"__complete", "endpoints"}); code != 0 {
//	    t.Fatalf("expected exit 0; got %d", code)
//	}
//	for _, p := range []string{
//	    "/pullzone",
//	    "/pullzone/{id}",
//	    "/storagezone/{id}/{path}",
//	    "/library/{libraryId}/videos",
//	    "/statistics",
//	} {
//	    if !strings.Contains(out.String(), p+"\n") {
//	        t.Fatalf("expected path %q on its own line; got %q", p, out.String())
//	    }
//	}
func TestInternalComplete_EndpointsListed(t *testing.T) {
	t.Skip("RED — Wave 1 (04-01): internalCompleteCommand → endpoints prints all contract paths to a.Out, one per line")
}

// TestInternalComplete_PreservesParamPlaceholders pins D-05: `{paramName}`
// placeholders survive verbatim — no expansion, no stripping. Users edit
// inline at the shell.
//
// When Wave 1 lands:
//
//	fixture := filepath.Join("testdata", "completion_test_contract.json")
//	abs, _ := filepath.Abs(fixture)
//	env := map[string]string{"BURROW_CONTRACT_PATH": abs, "BURROW_CONFIG_DIR": t.TempDir()}
//	app, out, _ := newCompletionTestAppWithEnv(t, env)
//	_ = app.Run(context.Background(), []string{"__complete", "endpoints"})
//	for _, p := range []string{
//	    "/pullzone/{id}",
//	    "/storagezone/{id}/{path}",
//	    "/library/{libraryId}/videos",
//	} {
//	    if !strings.Contains(out.String(), p) {
//	        t.Fatalf("D-05: placeholder %q must be preserved; got %q", p, out.String())
//	    }
//	}
func TestInternalComplete_PreservesParamPlaceholders(t *testing.T) {
	t.Skip("RED — Wave 1 (04-01): __complete endpoints preserves {paramName} verbatim — no expansion, no stripping (D-05)")
}

// TestInternalComplete_NoNetworkNoCredentialAccess pins D-06: completion is
// offline-by-construction. Wave 1 must not invoke a.HTTP nor deps.Creds for
// `__complete endpoints` — proven by injecting panicking transports and
// stores and asserting clean exit.
//
// When Wave 1 lands:
//
//	fixture := filepath.Join("testdata", "completion_test_contract.json")
//	abs, _ := filepath.Abs(fixture)
//	env := map[string]string{"BURROW_CONTRACT_PATH": abs, "BURROW_CONFIG_DIR": t.TempDir()}
//	app, _, _ := newCompletionTestAppWithEnv(t, env)
//	app.HTTP = &http.Client{Transport: panickingRoundTripper{}}
//	// (Wave 1 also wires a panicking credentials.Store via test seam.)
//	defer func() {
//	    if r := recover(); r != nil {
//	        t.Fatalf("D-06: __complete endpoints must not touch HTTP or credentials; panic=%v", r)
//	    }
//	}()
//	if code := app.Run(context.Background(), []string{"__complete", "endpoints"}); code != 0 {
//	    t.Fatalf("expected exit 0; got %d", code)
//	}
func TestInternalComplete_NoNetworkNoCredentialAccess(t *testing.T) {
	t.Skip("RED — Wave 1 (04-01): __complete endpoints uses contracts.Resolve only — no a.HTTP request, no deps.Creds.ResolveAPIKey (D-06)")
}

// TestInternalComplete_StdoutOnlyNoStderrNotice pins D-04: the bundled-
// fallback notice ("Note: using bundled contract") is suppressed from stderr
// by passing a private *sync.Once to contracts.Resolve. Stdout has the path
// list; stderr is empty.
//
// When Wave 1 lands:
//
//	env := map[string]string{"BURROW_CONFIG_DIR": t.TempDir()} // no BURROW_CONTRACT_PATH → bundled fallback
//	app, out, errBuf := newCompletionTestAppWithEnv(t, env)
//	if code := app.Run(context.Background(), []string{"__complete", "endpoints"}); code != 0 {
//	    t.Fatalf("expected exit 0; got %d", code)
//	}
//	if errBuf.Len() != 0 {
//	    t.Fatalf("D-04: stderr must be empty (no bundled notice); got %q", errBuf.String())
//	}
//	if lines := strings.Count(out.String(), "\n"); lines < 100 {
//	    t.Fatalf("expected ≥100 path lines from bundled contract; got %d (stdout=%q)", lines, out.String())
//	}
func TestInternalComplete_StdoutOnlyNoStderrNotice(t *testing.T) {
	t.Skip("RED — Wave 1 (04-01): __complete endpoints passes ResolveOpts.NoticeOnce=&sync.Once{} that swallows the bundled-fallback notice (D-04). Stderr stays empty.")
}
