package format

import "testing"

// TestFor_Json: format.For("json") returns a non-nil Formatter that writes
// valid JSON to the writer. Asserted in 03-01 by emitting a known struct
// and parsing the result back via encoding/json.
func TestFor_Json(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("json")
}

// TestFor_YAML: format.For("yaml") returns a yamlFormatter; output round-
// trips via gopkg.in/yaml.v3 into a Go map equal to the original JSON-
// marshaled shape. Asserted in 03-02.
func TestFor_YAML(t *testing.T) {
	t.Skip("PLAN_3-02: implementation pending")
	t.Parallel()
	_, _ = For("yaml")
}

// TestFor_Table: format.For("table") returns a tableFormatter. The Wave 1
// implementation in 03-03 returns a value that closes over color/width.
func TestFor_Table(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
	_, _ = For("table")
}

// TestFor_TSV: format.For("tsv") returns a tsvFormatter. Asserted in 03-01.
func TestFor_TSV(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("tsv")
}

// TestFor_Unknown: format.For("unknown") returns an error matching
// ErrUnknownFormat (or a wrapped error containing the name). Asserted in
// 03-01 — this guards user-typo'd --output values.
func TestFor_Unknown(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("unknown")
}

// TestFor_Empty: format.For("") returns an error containing "empty name".
// Asserted in 03-01 — protects against unset --output flags reaching the
// factory when callers forget to apply per-command defaults.
func TestFor_Empty(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("")
}
