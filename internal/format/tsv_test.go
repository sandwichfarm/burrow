package format

import "testing"

// TestTSV_GoldenEndpoints: the Endpoint fixture renders byte-identical to
// testdata/expected_endpoints.tsv. Asserted in 03-01.
func TestTSV_GoldenEndpoints(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("tsv")
}

// TestTSV_QuoteOnTabInValue: a cell containing \t gets RFC-4180 quoted:
// the cell is wrapped in "..." with the embedded \t preserved verbatim
// inside the quoted region. Asserted in 03-01.
func TestTSV_QuoteOnTabInValue(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("tsv")
}

// TestTSV_QuoteOnNewlineInValue: a cell containing \n gets RFC-4180
// quoted; the newline is preserved inside the quoted region (NOT escaped
// as \n literal). Asserted in 03-01.
func TestTSV_QuoteOnNewlineInValue(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("tsv")
}

// TestTSV_EscapeDoubleQuoteAsTwo: a cell containing " emits "" inside the
// RFC-4180 quoted output (CSV-style doubling). Asserted in 03-01.
func TestTSV_EscapeDoubleQuoteAsTwo(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("tsv")
}

// TestTSV_PlainCellsUnquoted: cells without \t/\n/\r/" are emitted bare
// (no quoting). Pins the "RFC-4180 quoting NOT triggered" promise from
// the golden fixture. Asserted in 03-01.
func TestTSV_PlainCellsUnquoted(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("tsv")
}

// TestTSV_EmptyData: empty data emits the header line only (no data
// rows). Asserted in 03-01.
func TestTSV_EmptyData(t *testing.T) {
	t.Skip("PLAN_3-01: implementation pending")
	t.Parallel()
	_, _ = For("tsv")
}
