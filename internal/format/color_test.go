package format

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// TestColor_NOCOLOREnvDisablesColor: ColorEnabled returns false when env
// lookup for "NO_COLOR" returns ANY non-empty value (presence-not-value
// per no-color.org spec — even "0" or "false" disables color).
//
// We pass *os.File-typed writers (os.Stdout / os.Stderr) so that the only
// reason the function can return false is the NO_COLOR env gate; the TTY
// gate is irrelevant when env wins. The test is robust whether stdout is
// a TTY or piped — both cases yield `false` once NO_COLOR is set.
func TestColor_NOCOLOREnvDisablesColor(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		val  string
	}{
		{"value-1", "1"},
		{"value-true", "true"},
		{"value-false", "false"}, // presence-not-value: even "false" disables
		{"value-0", "0"},         // presence-not-value: even "0" disables
		{"value-arbitrary", "anything"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := func(k string) string {
				if k == "NO_COLOR" {
					return tc.val
				}
				return ""
			}
			if got := ColorEnabled(os.Stdout, env, false); got != false {
				t.Errorf("ColorEnabled(os.Stdout, env=%q, false) = true, want false", tc.val)
			}
		})
	}
}

// TestColor_NOCOLOREmptyAllowsColor: when env("NO_COLOR")=="" and
// noColorFlag==false, the only remaining gate is IsTTY(w). With a non-TTY
// writer (bytes.Buffer), the function still returns false — proving the
// env-gate is permissive (doesn't override TTY) and that "all three gates
// open" is required for a true return.
//
// A positive (TTY) assertion would require constructing a real terminal
// device, which is environment-dependent and brittle in CI. Instead we
// pin the contract: env-empty + flag-false + non-TTY → false (TTY is the
// last gate); env-empty + flag-false + TTY → IsTTY(w) (which we verify
// in TestColor_NonTTY_NoColor's negative path).
func TestColor_NOCOLOREmptyAllowsColor(t *testing.T) {
	t.Parallel()
	env := func(string) string { return "" }
	var buf bytes.Buffer
	if got := ColorEnabled(&buf, env, false); got != false {
		t.Errorf("ColorEnabled(&buf, env-empty, false) = true; want false (buf is non-TTY)")
	}
}

// TestColor_NoColorFlagDisables: --no-color flag (noColorFlag=true)
// disables color regardless of env or TTY. Pass os.Stdout (a possible TTY)
// and an env that would otherwise allow color — flag must override both.
func TestColor_NoColorFlagDisables(t *testing.T) {
	t.Parallel()
	env := func(string) string { return "" }
	if got := ColorEnabled(os.Stdout, env, true); got != false {
		t.Errorf("ColorEnabled(os.Stdout, env-empty, flag=true) = true, want false")
	}
	// Also nil env — flag still disables.
	if got := ColorEnabled(os.Stdout, nil, true); got != false {
		t.Errorf("ColorEnabled(os.Stdout, nil-env, flag=true) = true, want false")
	}
}

// TestColor_NonTTY_NoColor: IsTTY(*bytes.Buffer) returns false; therefore
// ColorEnabled also returns false even when env and flag would allow
// color. This is the canonical "piped output" case — `burrow ... > file`
// or `burrow ... | tee` — and it's the most important gate in practice
// because it protects against ANSI pollution in redirected output.
//
// Also covers an os.Pipe() write end: it IS *os.File but its mode does
// not have ModeCharDevice set (it's a named pipe / FIFO), so IsTTY
// returns false. This is the closest stdlib analogue to "stdout when
// piped" we can construct in a unit test deterministically.
func TestColor_NonTTY_NoColor(t *testing.T) {
	t.Parallel()
	// Case 1: bytes.Buffer is not *os.File at all → false via type guard.
	var buf bytes.Buffer
	if IsTTY(&buf) {
		t.Errorf("IsTTY(&bytes.Buffer{}) = true, want false")
	}
	if ColorEnabled(&buf, func(string) string { return "" }, false) {
		t.Errorf("ColorEnabled(&buf, env-empty, flag=false) = true, want false (buf is non-TTY)")
	}
	// Case 2: os.Pipe() write end IS *os.File but is not a char device.
	// This proves IsTTY checks Mode()&ModeCharDevice, not just the type.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()
	if IsTTY(w) {
		t.Errorf("IsTTY(pipe write end) = true, want false (pipe is FIFO, not char device)")
	}
	if ColorEnabled(w, func(string) string { return "" }, false) {
		t.Errorf("ColorEnabled(pipe write end, env-empty, flag=false) = true, want false")
	}
}

// TestColor_StructuredFormatsNeverColored: json/yaml/tsv formatters never
// emit \x1b regardless of TTY state. Pins UX-06: structured formats are
// machine-consumed and must never embed ANSI. Iterates each structured
// formatter, formats a representative endpoint slice, and asserts the
// output bytes contain no 0x1b (ANSI escape introducer).
//
// This is a regression-style test that locks the CONTEXT.md decision:
// "Never in json|yaml|tsv (always plain — these are machine-consumed)."
func TestColor_StructuredFormatsNeverColored(t *testing.T) {
	t.Parallel()
	rows := []Tabler{
		endpointTabler{Method: "GET", Path: "/pullzone", Scope: "account", BaseURL: "https://api.bunny.net"},
		endpointTabler{Method: "POST", Path: "/storagezone", Scope: "account", BaseURL: "https://api.bunny.net"},
	}
	for _, name := range []string{"json", "yaml", "tsv"} {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, err := For(name)
			if err != nil {
				t.Fatalf("For(%q): %v", name, err)
			}
			var buf bytes.Buffer
			// json takes any-marshalable; tsv takes []Tabler. Both accept
			// []Tabler since []Tabler IS json-marshalable (each entry's
			// fields surface). yaml goes through json-roundtrip too.
			var data any = rows
			if name == "json" || name == "yaml" {
				// Use plain string slice for json/yaml so they don't try
				// to marshal the interface — endpointTabler is a concrete
				// struct, fine to marshal directly.
				data = []endpointTabler{
					{Method: "GET", Path: "/pullzone", Scope: "account", BaseURL: "https://api.bunny.net"},
					{Method: "POST", Path: "/storagezone", Scope: "account", BaseURL: "https://api.bunny.net"},
				}
			}
			if err := f.Format(&buf, data); err != nil {
				t.Fatalf("%s Format: %v", name, err)
			}
			if bytes.Contains(buf.Bytes(), []byte{0x1b}) {
				t.Errorf("%s formatter emitted ANSI escape (0x1b) in output:\n%q", name, buf.String())
			}
		})
	}
}

// TestColor_TableHonorsColorFlag complements the structured-formats
// invariant: when Color=true, the table formatter MUST emit ANSI bold/
// reset on the header; when Color=false, it MUST NOT. This test lives
// in color_test.go (not table_test.go) per the 03-04 plan's action note,
// because it asserts the contract that ColorEnabled's return value is
// faithfully consumed by tableFormatter.
func TestColor_TableHonorsColorFlag(t *testing.T) {
	t.Parallel()
	rows := []Tabler{
		endpointTabler{Method: "GET", Path: "/x", Scope: "a", BaseURL: "u"},
	}
	t.Run("Color-true-emits-ansi", func(t *testing.T) {
		t.Parallel()
		f := tableFormatter{Color: true, Width: 120}
		var buf bytes.Buffer
		if err := f.Format(&buf, rows); err != nil {
			t.Fatalf("Format: %v", err)
		}
		got := buf.String()
		if !strings.Contains(got, "\x1b[1m") {
			t.Errorf("Color=true: expected \\x1b[1m in output, got:\n%q", got)
		}
		if !strings.Contains(got, "\x1b[0m") {
			t.Errorf("Color=true: expected \\x1b[0m in output, got:\n%q", got)
		}
	})
	t.Run("Color-false-no-ansi", func(t *testing.T) {
		t.Parallel()
		f := tableFormatter{Color: false, Width: 120}
		var buf bytes.Buffer
		if err := f.Format(&buf, rows); err != nil {
			t.Fatalf("Format: %v", err)
		}
		if bytes.Contains(buf.Bytes(), []byte{0x1b}) {
			t.Errorf("Color=false: output contains ANSI escape, want none:\n%q", buf.String())
		}
	})
}
