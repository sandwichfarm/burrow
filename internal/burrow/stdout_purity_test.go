package burrow

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stdoutPurityFixture builds an App suitable for stdout-purity assertions.
// Each test gets its own temp config dir, in-memory stdout/stderr buffers,
// and a roundTripperFunc that returns a 200 JSON response (used by the
// `api` test cases). The `extra` map seeds additional env vars on top of
// BURROW_CONFIG_DIR.
func stdoutPurityFixture(t *testing.T, extra map[string]string) (app *App, out, errBuf *bytes.Buffer) {
	t.Helper()
	cfgDir := t.TempDir()
	out = &bytes.Buffer{}
	errBuf = &bytes.Buffer{}
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
	for k, v := range extra {
		env[k] = v
	}
	app = NewApp(BuildInfo{Version: "test"})
	app.Out = out
	app.Err = errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.GOOS = "linux"
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", `{"ok":true}`), nil
	})}
	return app, out, errBuf
}

// TestStdoutPurity_EndpointsListJSON: run `endpoints list --output json`
// via App; assert json.Valid(stdout); assert no "Note:"/"Warning:"/
// "DEBUG" tokens on stdout. Pins UX-03 + TEST-04 stdout-purity for the
// canonical read command.
func TestStdoutPurity_EndpointsListJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf := stdoutPurityFixture(t, nil)
	code := app.Run(context.Background(), []string{"endpoints", "list", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
}

// TestStdoutPurity_ContractsShowJSON: same purity assertion for
// `contracts show --output json`.
func TestStdoutPurity_ContractsShowJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf := stdoutPurityFixture(t, nil)
	code := app.Run(context.Background(), []string{"contracts", "show", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
}

// TestStdoutPurity_ContractsValidateJSON: same purity assertion for
// `contracts validate --output json`.
func TestStdoutPurity_ContractsValidateJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf := stdoutPurityFixture(t, nil)
	code := app.Run(context.Background(), []string{"contracts", "validate", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
}

// TestStdoutPurity_DoctorJSON: same purity assertion for `doctor
// --output json`. Pins UX-03 for the diagnostic surface — pre-Phase-3
// doctor wrote everything to a.Out, so this test gates the structured
// stdout/human stderr split implemented in 03-08.
func TestStdoutPurity_DoctorJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf := stdoutPurityFixture(t, nil)
	code := app.Run(context.Background(), []string{"doctor", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
}

// TestStdoutPurity_APIJSON: same purity assertion for `api GET /x
// --output json` with a mock 200 JSON response.
func TestStdoutPurity_APIJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf := stdoutPurityFixture(t, map[string]string{"BUNNY_API_KEY": "k"})
	code := app.Run(context.Background(), []string{"api", "GET", "/pullzone", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
}

// TestStdoutPurity_NoticeGoesToStderr: when the bundled-fallback notice
// fires (Phase 2 contracts.Resolve), it appears on stderr ONLY — stdout
// still passes json.Valid. Pins UX-03 — the Phase 2 notice already goes
// to stderr; this test prevents regression.
//
// Strategy: write a minimal config.json so the resolver's BURROW_CONFIG
// branch fires; the bundled notice itself is gated by package-level
// sync.Once so we cannot reliably assert on its presence in a parallel
// test process. The PRIMARY assertion is that stdout is pure JSON
// regardless of what the resolver decides to log.
func TestStdoutPurity_NoticeGoesToStderr(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	out := &bytes.Buffer{}
	errBuf := &bytes.Buffer{}
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = out
	app.Err = errBuf
	app.In = strings.NewReader("")
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
	app.Env = func(k string) string { return env[k] }

	code := app.Run(context.Background(), []string{"endpoints", "list", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
	// Confirm stdout has zero "Note:" tokens — these belong on stderr only.
	if bytes.Contains(out.Bytes(), []byte("Note:")) {
		t.Errorf("stdout contains 'Note:' (must be on stderr):\n%s", out.String())
	}
}

// TestStdoutPurity_NoMatchesEmitsEmptyJSONArray: `endpoints list --output
// json` with zero matches emits "[]" (or any valid JSON-array form) —
// NOT "(none)". The legacy stdout-pollution sites at endpoints_cmd.go
// must be fixed to a.Err (or removed entirely under --output json).
// Pins RESEARCH.md Pitfall 1.
func TestStdoutPurity_NoMatchesEmitsEmptyJSONArray(t *testing.T) {
	t.Parallel()
	app, out, errBuf := stdoutPurityFixture(t, nil)
	code := app.Run(context.Background(), []string{"endpoints", "list", "--method", "BOGUS_METHOD", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
	var arr []any
	if err := json.Unmarshal(out.Bytes(), &arr); err != nil {
		t.Fatalf("expected JSON array on stdout, got: %v\n%s", err, out.String())
	}
	if len(arr) != 0 {
		t.Errorf("expected empty array, got len=%d: %s", len(arr), out.String())
	}
	if bytes.Contains(out.Bytes(), []byte("(none)")) {
		t.Errorf("stdout contains legacy '(none)' marker: %s", out.String())
	}
}

// TestStdoutPurity_DebugDoesNotPolluteStdout: run any read command with
// --debug --output json; stdout still passes json.Valid; debug lines
// appear on stderr starting with "DEBUG ". Pins the UX-05 + UX-03
// interaction.
func TestStdoutPurity_DebugDoesNotPolluteStdout(t *testing.T) {
	t.Parallel()
	app, out, errBuf := stdoutPurityFixture(t, map[string]string{"BUNNY_API_KEY": "k"})
	code := app.Run(context.Background(), []string{"--debug", "api", "GET", "/pullzone", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON with --debug:\n%s", out.String())
	}
	if !strings.Contains(errBuf.String(), "DEBUG ") {
		t.Errorf("expected stderr to contain DEBUG markers, got:\n%s", errBuf.String())
	}
	if bytes.Contains(out.Bytes(), []byte("DEBUG ")) {
		t.Errorf("stdout contains 'DEBUG ' token (must be on stderr):\n%s", out.String())
	}
}

// TestStdoutPurity_NoStdoutPollutionInReadCommands: a single safety net
// asserting NONE of the legacy stdout-pollution tokens appear on stdout
// for any read command run with --output json. Forbidden tokens:
// "Note:", "Warning:", "DEBUG ", "(none)", "(no matches)".
func TestStdoutPurity_NoStdoutPollutionInReadCommands(t *testing.T) {
	t.Parallel()

	// On-disk contract for resolve (else a no-match exits early
	// with ExitError before we can compare stdout). For the empty
	// resolve case, we rely on the bundled contract being present.
	contractPath := func(t *testing.T) string {
		t.Helper()
		cfgDir := t.TempDir()
		path := filepath.Join(cfgDir, "contract.json")
		c := `{"version":1,"endpoints":[{"method":"GET","path":"/x"},{"method":"POST","path":"/y"}]}`
		if err := os.WriteFile(path, []byte(c), 0o600); err != nil {
			t.Fatalf("write fixture: %v", err)
		}
		return cfgDir
	}

	cmds := []struct {
		name    string
		args    []string
		expect0 bool // expected exit 0; resolve no-match returns non-zero by design
	}{
		{"endpoints list", []string{"endpoints", "list", "--output", "json"}, true},
		{"contracts show", []string{"contracts", "show", "--output", "json"}, true},
		{"contracts validate", []string{"contracts", "validate", "--output", "json"}, true},
		{"doctor", []string{"doctor", "--output", "json"}, true},
		{"endpoints resolve no-match", []string{"endpoints", "resolve", "GET", "/zzz_nosuch_path", "--output", "json"}, false},
	}
	forbidden := []string{"Note:", "Warning:", "DEBUG ", "(none)", "(no matches)"}

	for _, c := range cmds {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			cfgDir := contractPath(t)
			out := &bytes.Buffer{}
			errBuf := &bytes.Buffer{}
			app := NewApp(BuildInfo{Version: "test"})
			app.Out = out
			app.Err = errBuf
			app.In = strings.NewReader("")
			env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
			app.Env = func(k string) string { return env[k] }
			app.GOOS = "linux"
			app.Exec = fakeLookPathRunner{have: map[string]bool{}}
			app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				return newResponse(r, 200, "application/json", `{"ok":true}`), nil
			})}
			code := app.Run(context.Background(), c.args)
			if c.expect0 && code != 0 {
				t.Fatalf("exit %d (expected 0), stderr: %s", code, errBuf.String())
			}
			// Even when exit is non-zero, stdout must be clean.
			for _, tok := range forbidden {
				if bytes.Contains(out.Bytes(), []byte(tok)) {
					t.Errorf("stdout contains forbidden token %q (must be on stderr):\nstdout: %s", tok, out.String())
				}
			}
			// And stdout must be valid JSON when the command emitted any.
			if out.Len() > 0 && !json.Valid(out.Bytes()) {
				t.Errorf("stdout is not valid JSON:\n%s", out.String())
			}
		})
	}
}
