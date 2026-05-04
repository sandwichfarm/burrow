package format

import "testing"

// TestTable_TablerInterface: a slice of types implementing Tabler renders
// Headers() once, then each Row() into aligned columns. Asserted in 03-03.
func TestTable_TablerInterface(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
	var _ Tabler // touch interface for compile pressure
	_, _ = For("table")
}

// TestTable_JSONFallback: a []contracts.Endpoint without an explicit
// Tabler adapter falls back to JSON-roundtrip → []map[string]any. Single
// objects render as a 2-column KEY|VALUE table. Asserted in 03-03.
func TestTable_JSONFallback(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
	_, _ = For("table")
}

// TestTable_EmptySlice: empty slice prints headers only or "(none)" — the
// formatter chooses; assertion in 03-03 pins exact behavior.
func TestTable_EmptySlice(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
	_, _ = For("table")
}

// TestTable_GoldenEndpoints: the 2-endpoint fixture (with NO_COLOR=1)
// renders byte-identical to testdata/expected_endpoints.table. Asserted
// in 03-03.
func TestTable_GoldenEndpoints(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
	_, _ = For("table")
}

// TestTable_Width_DefaultColumns120: when $COLUMNS env is unset,
// effectiveWidth() returns 120 (CONTEXT.md decision).
func TestTable_Width_DefaultColumns120(t *testing.T) {
	t.Setenv("COLUMNS", "")
	if got, want := effectiveWidth(), 120; got != want {
		t.Errorf("effectiveWidth() with COLUMNS unset = %d; want %d", got, want)
	}
}

// TestTable_Width_RespectsCOLUMNSEnv: when $COLUMNS=80, effectiveWidth()
// returns 80.
func TestTable_Width_RespectsCOLUMNSEnv(t *testing.T) {
	t.Setenv("COLUMNS", "80")
	if got, want := effectiveWidth(), 80; got != want {
		t.Errorf("effectiveWidth() with COLUMNS=80 = %d; want %d", got, want)
	}
}

// TestTable_Width_IgnoresCOLUMNSBelow20: when $COLUMNS=10, effectiveWidth()
// returns 120 (the parsable-but-unusable threshold falls back to default).
func TestTable_Width_IgnoresCOLUMNSBelow20(t *testing.T) {
	t.Setenv("COLUMNS", "10")
	if got, want := effectiveWidth(), 120; got != want {
		t.Errorf("effectiveWidth() with COLUMNS=10 = %d; want %d (below 20 threshold)", got, want)
	}
}

// TestTable_Width_IgnoresCOLUMNSNonInt: when $COLUMNS is not an integer,
// effectiveWidth() falls back to the 120 default.
func TestTable_Width_IgnoresCOLUMNSNonInt(t *testing.T) {
	t.Setenv("COLUMNS", "abc")
	if got, want := effectiveWidth(), 120; got != want {
		t.Errorf("effectiveWidth() with COLUMNS=abc = %d; want %d (non-integer falls back)", got, want)
	}
}

// TestTable_TruncateAt80Percent: the truncate() helper clips strings
// longer than the cap to (cap-3) runes plus "..." so the total rune
// count is exactly cap. Strings shorter than cap are returned unchanged.
func TestTable_TruncateAt80Percent(t *testing.T) {
	t.Parallel()
	if got, want := truncate("abcdefghij", 5), "ab..."; got != want {
		t.Errorf("truncate(\"abcdefghij\", 5) = %q; want %q", got, want)
	}
	// Short string returned unchanged.
	if got, want := truncate("hi", 5), "hi"; got != want {
		t.Errorf("truncate(\"hi\", 5) = %q; want %q", got, want)
	}
	// Boundary: equal to cap.
	if got, want := truncate("hello", 5), "hello"; got != want {
		t.Errorf("truncate(\"hello\", 5) = %q; want %q", got, want)
	}
	// max=0 returns "".
	if got, want := truncate("anything", 0), ""; got != want {
		t.Errorf("truncate(\"anything\", 0) = %q; want %q", got, want)
	}
}
