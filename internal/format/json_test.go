package format

import "testing"

// TestJSON_EmptySlice: jsonFormatter.Format on []any{} produces "[]\n" —
// an empty JSON array followed by exactly one newline. Asserted in 03-01.
func TestJSON_EmptySlice(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("json")
}

// TestJSON_NestedStruct: jsonFormatter.Format on a contracts.Endpoint
// slice matches testdata/expected_endpoints.json byte-for-byte after
// MarshalIndent("", "  ") + trailing newline. Pinning the exact bytes
// catches regressions in marshaling order, indentation, or trailing-
// newline behavior. Asserted in 03-01.
func TestJSON_NestedStruct(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("json")
}

// TestJSON_NoTrailingGarbage: jsonFormatter writes exactly one JSON
// document followed by a single \n. No second JSON document, no extra
// whitespace. Validates UX-03 stdout-purity at the formatter layer.
// Asserted in 03-01.
func TestJSON_NoTrailingGarbage(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("json")
}
