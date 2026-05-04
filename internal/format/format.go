// Package format provides output formatters (json, yaml, table, tsv) for
// burrow's read commands. This file is the Phase 3 Wave 0 placeholder
// (Approach B — godoc-as-active-code). Real implementations land in:
//   - jsonFormatter   → 03-01
//   - yamlFormatter   → 03-02
//   - tableFormatter  → 03-03
//   - tsvFormatter    → 03-01
//   - color helpers   → 03-04
package format

import "io"

// Formatter writes structured data to w. Implementations must produce
// deterministic output for the same input across invocations.
type Formatter interface {
	Format(w io.Writer, data any) error
}

// For returns a Formatter for the given name. Unknown names return an
// error matching ErrUnknownFormat. Empty name returns an error mentioning
// "empty name". This stub returns (nil, nil) so the package compiles;
// 03-01 lands the real factory.
func For(name string) (Formatter, error) { _ = name; return nil, nil } // PLAN_3-01: implementation pending

// Tabler is implemented by types that want to control their table
// representation. Slices of Tabler get the rich path; everything else
// falls back to JSON-roundtrip reflection in 03-03.
type Tabler interface {
	Headers() []string
	Row() []string
}

// IsTTY reports whether w is a terminal. The Wave 2 implementation will
// inspect *os.File mode bits; this stub always returns false so callers
// compile against the symbol.
func IsTTY(w io.Writer) bool { _ = w; return false } // PLAN_3-04: implementation pending

// ColorEnabled returns true when color escapes should be emitted. The
// Wave 2 implementation gates on TTY + NO_COLOR env + --no-color flag;
// this stub always returns false.
func ColorEnabled(w io.Writer, env func(string) string, noColorFlag bool) bool {
	_ = w
	_ = env
	_ = noColorFlag
	return false
} // PLAN_3-04: implementation pending
