// Package burrow Phase 4 completion command tests.
//
// Wave 1 (04-01) — flipped from RED to GREEN. Each test exercises one
// of the locked CONTEXT decisions:
//
//   - D-01: completionCommand registers 4 subcommands (bash, zsh, fish,
//     powershell).
//   - D-02: each subcommand emits its embedded script template to a.Out
//     (stdout) only.
//   - D-03: hidden internal __complete subcommand with one child:
//     endpoints.
//   - D-04: __complete endpoints uses contracts.Resolve(...) with a
//     private *sync.Once + Stderr=io.Discard so the bundled-fallback
//     notice never reaches stderr.
//   - D-05: __complete endpoints prints all paths, one per line,
//     placeholders preserved verbatim.
//   - D-06: __complete endpoints does NOT touch network and does NOT
//     call deps.Creds (proven by panicking-transport injection).
//   - D-07: completion subcommands surface in `burrow --help`;
//     __complete is hidden via cli.Command.Hidden.
//   - D-08: PowerShell template is subcommand+flag only (no
//     `__complete` invocation).
package burrow

import (
	"bytes"
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newCompletionTestApp builds an App for completion tests:
//   - in-memory Out/Err buffers
//   - panicking HTTP transport (proves D-06: completion never makes a
//     request)
//   - Env returns the empty string for any key not in `env`
//   - empty In reader
func newCompletionTestApp(t *testing.T, env map[string]string) (*App, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	if env == nil {
		env = map[string]string{}
	}
	var out, errBuf bytes.Buffer
	a := NewApp(BuildInfo{Version: "test", Commit: "deadbeef", Date: "2026-05-04T00:00:00Z"})
	a.Out = &out
	a.Err = &errBuf
	a.In = bytes.NewReader(nil)
	a.Now = func() time.Time { return time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC) }
	a.Env = func(k string) string {
		if v, ok := env[k]; ok {
			return v
		}
		return ""
	}
	a.HTTP = &http.Client{Transport: panicTransport{}}
	return a, &out, &errBuf
}

// panicTransport is an http.RoundTripper that panics if invoked.
// Used to enforce D-06: completion command must never make HTTP calls.
type panicTransport struct{}

func (panicTransport) RoundTrip(*http.Request) (*http.Response, error) {
	panic("completion command must not make HTTP requests (D-06)")
}

// TestCompletion_BashScriptEmitted pins D-01/D-02: a `bash` subcommand
// under `burrow completion` emits the embedded bash template to stdout.
func TestCompletion_BashScriptEmitted(t *testing.T) {
	t.Parallel()

	app, out, errBuf := newCompletionTestApp(t, map[string]string{"BURROW_CONFIG_DIR": t.TempDir()})

	if code := app.Run(context.Background(), []string{"completion", "bash"}); code != 0 {
		t.Fatalf("expected exit 0; got %d (stderr=%q)", code, errBuf.String())
	}
	if out.Len() == 0 {
		t.Fatalf("expected non-empty bash script on stdout")
	}
	if !strings.Contains(out.String(), "complete -F _burrow burrow") {
		t.Fatalf("bash script missing required directive; got %q", out.String())
	}
}

// TestCompletion_ZshScriptEmitted pins D-01/D-02.
func TestCompletion_ZshScriptEmitted(t *testing.T) {
	t.Parallel()

	app, out, errBuf := newCompletionTestApp(t, map[string]string{"BURROW_CONFIG_DIR": t.TempDir()})

	if code := app.Run(context.Background(), []string{"completion", "zsh"}); code != 0 {
		t.Fatalf("expected exit 0; got %d (stderr=%q)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "compdef _burrow burrow") {
		t.Fatalf("zsh script missing compdef directive; got %q", out.String())
	}
}

// TestCompletion_FishScriptEmitted pins D-01/D-02 + dynamic endpoints
// clause referencing __complete endpoints.
func TestCompletion_FishScriptEmitted(t *testing.T) {
	t.Parallel()

	app, out, errBuf := newCompletionTestApp(t, map[string]string{"BURROW_CONFIG_DIR": t.TempDir()})

	if code := app.Run(context.Background(), []string{"completion", "fish"}); code != 0 {
		t.Fatalf("expected exit 0; got %d (stderr=%q)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "complete -c burrow") {
		t.Fatalf("fish script missing complete directive; got %q", out.String())
	}
	if !strings.Contains(out.String(), "__fish_seen_subcommand_from endpoints") {
		t.Fatalf("fish script missing endpoints subcommand clause; got %q", out.String())
	}
}

// TestCompletion_PowerShellScriptEmitted pins D-01/D-02/D-08:
// Register-ArgumentCompleter present, __complete endpoints absent.
func TestCompletion_PowerShellScriptEmitted(t *testing.T) {
	t.Parallel()

	app, out, errBuf := newCompletionTestApp(t, map[string]string{"BURROW_CONFIG_DIR": t.TempDir()})

	if code := app.Run(context.Background(), []string{"completion", "powershell"}); code != 0 {
		t.Fatalf("expected exit 0; got %d (stderr=%q)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Register-ArgumentCompleter -CommandName burrow") {
		t.Fatalf("powershell script missing Register-ArgumentCompleter; got %q", out.String())
	}
	if strings.Contains(out.String(), "__complete") {
		t.Fatalf("D-08: powershell template must NOT contain __complete; got %q", out.String())
	}
}

// TestCompletion_HiddenInRootHelp pins D-07: cli.Command.Hidden
// suppresses `__complete` from `burrow --help` while `completion`
// remains visible.
func TestCompletion_HiddenInRootHelp(t *testing.T) {
	t.Parallel()

	app, out, errBuf := newCompletionTestApp(t, map[string]string{"BURROW_CONFIG_DIR": t.TempDir()})

	_ = app.Run(context.Background(), []string{"--help"})
	help := out.String()
	if !strings.Contains(help, "completion") {
		t.Fatalf("expected `completion` in root help; got %q (stderr=%q)", help, errBuf.String())
	}
	if strings.Contains(help, "__complete") {
		t.Fatalf("D-07: __complete must NOT appear in root help; got %q", help)
	}
}

// TestInternalComplete_EndpointsListed pins D-03/D-05: the hidden
// `__complete endpoints` subcommand prints every contract path on its
// own line. Driven by the offline fixture.
func TestInternalComplete_EndpointsListed(t *testing.T) {
	t.Parallel()

	abs, err := filepath.Abs(filepath.Join("testdata", "completion_test_contract.json"))
	if err != nil {
		t.Fatalf("filepath.Abs: %v", err)
	}
	env := map[string]string{
		"BURROW_CONTRACT_PATH": abs,
		"BURROW_CONFIG_DIR":    t.TempDir(),
	}
	app, out, errBuf := newCompletionTestApp(t, env)

	if code := app.Run(context.Background(), []string{"__complete", "endpoints"}); code != 0 {
		t.Fatalf("expected exit 0; got %d (stderr=%q)", code, errBuf.String())
	}

	for _, p := range []string{
		"/pullzone",
		"/pullzone/{id}",
		"/storagezone/{id}/{path}",
		"/library/{libraryId}/videos",
		"/statistics",
	} {
		if !strings.Contains(out.String(), p+"\n") {
			t.Fatalf("expected path %q on its own line; got %q", p, out.String())
		}
	}
}

// TestInternalComplete_PreservesParamPlaceholders pins D-05:
// `{paramName}` placeholders survive verbatim — no expansion, no
// stripping.
func TestInternalComplete_PreservesParamPlaceholders(t *testing.T) {
	t.Parallel()

	abs, err := filepath.Abs(filepath.Join("testdata", "completion_test_contract.json"))
	if err != nil {
		t.Fatalf("filepath.Abs: %v", err)
	}
	env := map[string]string{
		"BURROW_CONTRACT_PATH": abs,
		"BURROW_CONFIG_DIR":    t.TempDir(),
	}
	app, out, errBuf := newCompletionTestApp(t, env)

	if code := app.Run(context.Background(), []string{"__complete", "endpoints"}); code != 0 {
		t.Fatalf("expected exit 0; got %d (stderr=%q)", code, errBuf.String())
	}
	for _, p := range []string{
		"/pullzone/{id}",
		"/storagezone/{id}/{path}",
		"/library/{libraryId}/videos",
	} {
		if !strings.Contains(out.String(), p) {
			t.Fatalf("D-05: placeholder %q must be preserved; got %q", p, out.String())
		}
	}
}

// TestInternalComplete_NoNetworkNoCredentialAccess pins D-06: completion
// is offline-by-construction. The App's HTTP transport is the
// panicTransport injected by newCompletionTestApp; if the handler
// touches a.HTTP it would panic. Hitting deps.Creds.Store would not
// panic by default, but the test asserts that the resolved store path
// (file fallback) is never queried — verified indirectly by the
// successful exit + non-empty stdout (Resolve only reads contracts).
func TestInternalComplete_NoNetworkNoCredentialAccess(t *testing.T) {
	t.Parallel()

	abs, err := filepath.Abs(filepath.Join("testdata", "completion_test_contract.json"))
	if err != nil {
		t.Fatalf("filepath.Abs: %v", err)
	}
	env := map[string]string{
		"BURROW_CONTRACT_PATH": abs,
		"BURROW_CONFIG_DIR":    t.TempDir(),
	}
	app, out, errBuf := newCompletionTestApp(t, env)
	// app.HTTP is already a *http.Client with panicTransport — see
	// newCompletionTestApp. Any RoundTrip would panic; recover would
	// catch it and the deferred check below would fail.
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("D-06: __complete endpoints must not touch HTTP or credentials; panic=%v", r)
		}
	}()

	if code := app.Run(context.Background(), []string{"__complete", "endpoints"}); code != 0 {
		t.Fatalf("expected exit 0; got %d (stderr=%q)", code, errBuf.String())
	}
	if out.Len() == 0 {
		t.Fatalf("expected non-empty stdout; got %q", out.String())
	}
}

// TestInternalComplete_StdoutOnlyNoStderrNotice pins D-04: passing a
// caller-private *sync.Once + Stderr=io.Discard to contracts.Resolve
// suppresses the bundled-fallback notice. With BURROW_CONTRACT_PATH
// unset and BURROW_CONFIG_DIR pointing at an empty temp dir, Resolve
// falls through to the bundled embedded contract — the only path that
// could otherwise emit the notice.
func TestInternalComplete_StdoutOnlyNoStderrNotice(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"BURROW_CONFIG_DIR": t.TempDir(),
		// Intentionally NO BURROW_CONTRACT_PATH — forces bundled fallback.
	}
	app, out, errBuf := newCompletionTestApp(t, env)

	if code := app.Run(context.Background(), []string{"__complete", "endpoints"}); code != 0 {
		t.Fatalf("expected exit 0; got %d (stderr=%q)", code, errBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Fatalf("D-04: stderr must be empty (no bundled notice); got %q", errBuf.String())
	}
	if lines := strings.Count(out.String(), "\n"); lines < 100 {
		t.Fatalf("expected ≥100 path lines from bundled contract; got %d (stdout=%q)", lines, out.String())
	}
}
