package format

import (
	"io"
	"os"
)

// IsTTY reports whether w is a terminal device. Returns false for non-*os.File
// writers (e.g., bytes.Buffer in tests, os.Pipe(), files redirected via shell).
//
// Uses os.File.Stat().Mode() & os.ModeCharDevice — the stdlib idiom that works
// on Linux, macOS, and Windows 10+ Console Host. No golang.org/x/term required.
// (Verified: pkg.go.dev/os#FileMode; on Windows 10+ Go enables
// ENABLE_VIRTUAL_TERMINAL_PROCESSING automatically since Go 1.13, so ANSI
// escapes render correctly when this returns true.)
func IsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// ColorEnabled returns true ONLY when ALL three conditions hold:
//  1. noColorFlag == false (--no-color CLI flag absent),
//  2. env("NO_COLOR") == "" (the no-color.org spec — presence-not-value:
//     ANY non-empty value, including "0" and "false", disables color),
//  3. IsTTY(w) (writer is an interactive terminal, not a pipe/file).
//
// Per CONTEXT.md lock + UX-06: structured formats (json/yaml/tsv) MUST NEVER
// call this function with their writer; color is a tableFormatter-only concern.
// The structured formatters never emit ANSI bytes, period — locked by
// TestColor_StructuredFormatsNeverColored.
//
// A nil env is treated as "no NO_COLOR set"; callers in production pass
// os.Getenv. Tests pass a closure to control the lookup deterministically.
func ColorEnabled(w io.Writer, env func(string) string, noColorFlag bool) bool {
	if noColorFlag {
		return false
	}
	if env != nil && env("NO_COLOR") != "" {
		return false
	}
	return IsTTY(w)
}
