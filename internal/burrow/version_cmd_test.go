package burrow

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// TestVersion_Human: `burrow version` (no --json) prints exactly one line
// to stdout matching ^burrow .* \(commit .*, built .*\)$ and exit code 0.
// Pins UX-04 default behavior.
func TestVersion_Human(t *testing.T) {
	t.Parallel()

	app := NewApp(BuildInfo{Version: "1.2.3", Commit: "abc1234", Date: "2026-05-04"})
	var out, errb bytes.Buffer
	app.Out = &out
	app.Err = &errb

	code := app.Run(context.Background(), []string{"version"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, errb.String())
	}

	want := "burrow 1.2.3 (commit abc1234, built 2026-05-04)\n"
	if out.String() != want {
		t.Errorf("stdout = %q, want %q", out.String(), want)
	}
}

// TestVersion_JSON_AllFieldsPresent: `burrow version --json` emits a JSON
// object with exactly four keys: version, commit, date, go_version.
// Pins UX-04 wire shape.
func TestVersion_JSON_AllFieldsPresent(t *testing.T) {
	t.Parallel()

	app := NewApp(BuildInfo{Version: "1.2.3", Commit: "abc1234", Date: "2026-05-04"})
	var out, errb bytes.Buffer
	app.Out = &out
	app.Err = &errb

	code := app.Run(context.Background(), []string{"version", "--json"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, errb.String())
	}

	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v; raw=%q", err, out.String())
	}
	for _, key := range []string{"version", "commit", "date", "go_version"} {
		if _, ok := got[key]; !ok {
			t.Errorf("missing key %q in JSON output; got=%v", key, got)
		}
	}
	if v, _ := got["version"].(string); v != "1.2.3" {
		t.Errorf("version = %q, want %q", v, "1.2.3")
	}
	if v, _ := got["commit"].(string); v != "abc1234" {
		t.Errorf("commit = %q, want %q", v, "abc1234")
	}
	if v, _ := got["date"].(string); v != "2026-05-04" {
		t.Errorf("date = %q, want %q", v, "2026-05-04")
	}
}

// TestVersion_JSON_GoVersionStartsWithGo: the go_version field starts
// with "go" (e.g., "go1.21.5"). Pins RESEARCH.md Pitfall 9 — don't pin
// the exact string; only the prefix.
func TestVersion_JSON_GoVersionStartsWithGo(t *testing.T) {
	t.Parallel()

	app := NewApp(BuildInfo{Version: "test", Commit: "abc", Date: "2026-01-01"})
	var out, errb bytes.Buffer
	app.Out = &out
	app.Err = &errb

	code := app.Run(context.Background(), []string{"version", "--json"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, errb.String())
	}

	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v", err)
	}
	gv, ok := got["go_version"].(string)
	if !ok {
		t.Fatalf("go_version is not a string; got=%T (%v)", got["go_version"], got["go_version"])
	}
	if !strings.HasPrefix(gv, "go") {
		t.Errorf("go_version = %q, want prefix %q", gv, "go")
	}
}

// TestVersion_JSON_StdoutPure: `burrow version --json` produces stdout
// that satisfies json.Valid; no extra bytes (notices, banners). Pins
// UX-03/TEST-04 stdout-purity for version.
func TestVersion_JSON_StdoutPure(t *testing.T) {
	t.Parallel()

	app := NewApp(BuildInfo{Version: "1.2.3", Commit: "abc1234", Date: "2026-05-04"})
	var out, errb bytes.Buffer
	app.Out = &out
	app.Err = &errb

	code := app.Run(context.Background(), []string{"version", "--json"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, errb.String())
	}

	if !json.Valid(out.Bytes()) {
		t.Errorf("stdout is not valid JSON: %q", out.String())
	}
	if !bytes.HasSuffix(out.Bytes(), []byte("\n")) {
		t.Errorf("stdout does not end with \\n: %q", out.String())
	}
}

// TestVersion_JSON_NoExtraFields: the emitted JSON has exactly four
// top-level keys (version, commit, date, go_version) — no extras like
// build_info or platform. Pins UX-04 "exact shape" requirement.
func TestVersion_JSON_NoExtraFields(t *testing.T) {
	t.Parallel()

	app := NewApp(BuildInfo{Version: "1.2.3", Commit: "abc1234", Date: "2026-05-04"})
	var out, errb bytes.Buffer
	app.Out = &out
	app.Err = &errb

	code := app.Run(context.Background(), []string{"version", "--json"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q", code, errb.String())
	}

	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v", err)
	}
	want := map[string]bool{"version": true, "commit": true, "date": true, "go_version": true}
	if len(got) != 4 {
		var extras []string
		for k := range got {
			if !want[k] {
				extras = append(extras, k)
			}
		}
		t.Errorf("got %d keys (want 4); extras=%v; full=%v", len(got), extras, got)
	}
}
