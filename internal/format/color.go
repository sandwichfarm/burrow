package format

import "io"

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
