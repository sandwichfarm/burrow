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
// effectiveWidth() returns 120 (CONTEXT.md decision). Asserted in 03-03.
func TestTable_Width_DefaultColumns120(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
}

// TestTable_Width_RespectsCOLUMNSEnv: when $COLUMNS=80, effectiveWidth()
// returns 80. Asserted in 03-03.
func TestTable_Width_RespectsCOLUMNSEnv(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
}

// TestTable_Width_IgnoresCOLUMNSBelow20: when $COLUMNS=10, effectiveWidth()
// returns 120 (the parsable-but-unusable threshold falls back to default).
// Asserted in 03-03.
func TestTable_Width_IgnoresCOLUMNSBelow20(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
}

// TestTable_TruncateAt80Percent: a cell longer than 80% of the effective
// width is truncated and a "..." suffix is appended. Asserted in 03-03.
func TestTable_TruncateAt80Percent(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
}
