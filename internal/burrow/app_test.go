package burrow

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// TestExtractGlobalFlags pins the args-rewriter that recognizes --debug
// and --no-color anywhere in the argument list (before, between, or
// after the subcommand) and STOPS at "--" (everything after passes
// through verbatim, even if it spells --debug).
func TestExtractGlobalFlags(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name         string
		in           []string
		wantFiltered []string
		wantDebug    bool
		wantNoColor  bool
	}{
		{
			name:         "leading --debug",
			in:           []string{"--debug", "api", "GET", "/"},
			wantFiltered: []string{"api", "GET", "/"},
			wantDebug:    true,
		},
		{
			name:         "between subcommand and arg",
			in:           []string{"api", "--debug", "GET", "/"},
			wantFiltered: []string{"api", "GET", "/"},
			wantDebug:    true,
		},
		{
			name:         "trailing --debug",
			in:           []string{"api", "GET", "/", "--debug"},
			wantFiltered: []string{"api", "GET", "/"},
			wantDebug:    true,
		},
		{
			name:         "both --debug and --no-color",
			in:           []string{"--debug", "--no-color", "endpoints", "list"},
			wantFiltered: []string{"endpoints", "list"},
			wantDebug:    true,
			wantNoColor:  true,
		},
		{
			name:         "no globals",
			in:           []string{"endpoints", "list", "--method", "GET"},
			wantFiltered: []string{"endpoints", "list", "--method", "GET"},
		},
		{
			name:         "passthrough after --",
			in:           []string{"api", "GET", "/", "--", "--debug", "--no-color"},
			wantFiltered: []string{"api", "GET", "/", "--", "--debug", "--no-color"},
		},
		{
			name:         "empty args",
			in:           nil,
			wantFiltered: []string{},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gotFiltered, gotDebug, gotNoColor := extractGlobalFlags(tc.in)
			if !reflect.DeepEqual(gotFiltered, tc.wantFiltered) {
				t.Errorf("filtered: got %#v, want %#v", gotFiltered, tc.wantFiltered)
			}
			if gotDebug != tc.wantDebug {
				t.Errorf("debug: got %v, want %v", gotDebug, tc.wantDebug)
			}
			if gotNoColor != tc.wantNoColor {
				t.Errorf("noColor: got %v, want %v", gotNoColor, tc.wantNoColor)
			}
		})
	}
}

// TestDebug_OutputJSONStdoutClean: when --debug is set together with
// --output json, stdout still parses as valid JSON and stderr contains
// the "DEBUG > " request prefix and "DEBUG < " response prefix. Pins the
// UX-05/UX-03 interaction (debug never pollutes stdout).
func TestDebug_OutputJSONStdoutClean(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
		"BUNNY_API_KEY":     "k",
	}

	var out, errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			return newResponse(r, 200, "application/json", `{"ok":true}`), nil
		}),
	}

	code := app.Run(context.Background(), []string{"--debug", "api", "GET", "/pullzone", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}

	// Stdout must be valid JSON.
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}

	// Stderr must contain DEBUG markers (request + response).
	stderr := errBuf.String()
	if !strings.Contains(stderr, "DEBUG > GET") {
		t.Errorf("expected stderr to contain 'DEBUG > GET', got:\n%s", stderr)
	}
	if !strings.Contains(stderr, "DEBUG < 200") {
		t.Errorf("expected stderr to contain 'DEBUG < 200', got:\n%s", stderr)
	}
}

// TestColor_NoColorFlag: --no-color suppresses ANSI escapes in table
// output regardless of TTY state. Asserted via App.Run with bytes.Buffer
// (which is non-TTY anyway, but the flag should also work even if TTY).
func TestColor_NoColorFlag(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}

	var out, errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.Env = func(k string) string { return env[k] }

	code := app.Run(context.Background(), []string{"--no-color", "endpoints", "list"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}

	// No ANSI escape sequences (\x1b[ ... m) on stdout.
	if bytes.Contains(out.Bytes(), []byte{0x1b, '['}) {
		t.Fatalf("stdout contains ANSI escape sequences with --no-color set:\n%q", out.String())
	}
}
