package format

import (
	"os"
	"strconv"
	"unicode/utf8"
)

// defaultWidth is the assumed terminal column count when $COLUMNS is unset
// or unusable. CONTEXT.md decision: stdlib-only width detection — no
// golang.org/x/term dep — so we read $COLUMNS as the single signal and
// fall back to a generous-but-not-absurd 120 columns.
const defaultWidth = 120

// minUsableWidth is the smallest $COLUMNS value we trust. Anything below
// this (e.g., 10) yields tables nobody can read, so we ignore the env
// override and use defaultWidth instead.
const minUsableWidth = 20

// effectiveWidth returns the terminal column count to render against.
// Reads $COLUMNS via os.Getenv; if the value parses as an integer >=
// minUsableWidth (20), it wins. Otherwise returns defaultWidth (120).
//
// No golang.org/x/term dep — stdlib only, per RESEARCH Pattern 4 and the
// stdlib-only-at-runtime project invariant.
func effectiveWidth() int {
	if v := os.Getenv("COLUMNS"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil && n >= minUsableWidth {
			return n
		}
	}
	return defaultWidth
}

// truncate clips s so its rune count is at most max. If clipping is
// needed, the last 3 runes of the result are "..." so the total rune
// count is exactly max. Strings whose rune count is already <= max are
// returned unchanged.
//
// Edge cases:
//   - max <= 0  -> returns the empty string.
//   - max <= 3  -> returns the first max runes (no room for the "..."
//     suffix; this is a pathological case that callers should avoid by
//     ensuring effectiveWidth() * 80 / 100 stays comfortably above 3).
func truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	if max <= 3 {
		runes := []rune(s)
		return string(runes[:max])
	}
	runes := []rune(s)
	return string(runes[:max-3]) + "..."
}
