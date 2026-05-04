package format

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// endpointTabler is a test-only adapter type that implements Tabler.
// Mirrors the real adapter that 03-08 introduces in internal/burrow for
// `endpoints list --output tsv`; defined here so tsv tests are
// self-contained.
type endpointTabler struct{ Method, Path, Scope, BaseURL string }

func (endpointTabler) Headers() []string { return []string{"METHOD", "PATH", "SCOPE", "BASE_URL"} }
func (e endpointTabler) Row() []string {
	return []string{e.Method, e.Path, e.Scope, e.BaseURL}
}

// TestTSV_GoldenEndpoints: the Endpoint fixture renders byte-identical to
// testdata/expected_endpoints.tsv. Asserted in 03-01.
func TestTSV_GoldenEndpoints(t *testing.T) {
	t.Parallel()
	rows := []Tabler{
		endpointTabler{Method: "GET", Path: "/pullzone", Scope: "account", BaseURL: "https://api.bunny.net"},
		endpointTabler{Method: "POST", Path: "/storagezone", Scope: "account", BaseURL: "https://api.bunny.net"},
	}
	f, err := For("tsv")
	if err != nil {
		t.Fatalf("For(\"tsv\"): %v", err)
	}
	var buf bytes.Buffer
	if err := f.Format(&buf, rows); err != nil {
		t.Fatalf("Format: %v", err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "expected_endpoints.tsv"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("Format() bytes mismatch\nGOT:\n%q\nWANT:\n%q", buf.String(), string(want))
	}
}

// TestTSV_QuoteOnTabInValue: a cell containing \t gets RFC-4180 quoted:
// the cell is wrapped in "..." with the embedded \t preserved verbatim
// inside the quoted region. Asserted in 03-01.
func TestTSV_QuoteOnTabInValue(t *testing.T) {
	t.Parallel()
	got := tsvQuote("a\tb")
	want := "\"a\tb\""
	if got != want {
		t.Errorf("tsvQuote(\"a\\tb\") = %q; want %q", got, want)
	}
}

// TestTSV_QuoteOnNewlineInValue: a cell containing \n gets RFC-4180
// quoted; the newline is preserved inside the quoted region (NOT escaped
// as \n literal). Asserted in 03-01.
func TestTSV_QuoteOnNewlineInValue(t *testing.T) {
	t.Parallel()
	got := tsvQuote("a\nb")
	want := "\"a\nb\""
	if got != want {
		t.Errorf("tsvQuote(\"a\\nb\") = %q; want %q", got, want)
	}
	// CR must also trigger quoting.
	if got, want := tsvQuote("a\rb"), "\"a\rb\""; got != want {
		t.Errorf("tsvQuote(\"a\\rb\") = %q; want %q", got, want)
	}
}

// TestTSV_EscapeDoubleQuoteAsTwo: a cell containing " emits "" inside the
// RFC-4180 quoted output (CSV-style doubling). Asserted in 03-01.
func TestTSV_EscapeDoubleQuoteAsTwo(t *testing.T) {
	t.Parallel()
	got := tsvQuote(`a"b`)
	want := `"a""b"`
	if got != want {
		t.Errorf("tsvQuote(`a\"b`) = %q; want %q", got, want)
	}
}

// TestTSV_PlainCellsUnquoted: cells without \t/\n/\r/" are emitted bare
// (no quoting). Pins the "RFC-4180 quoting NOT triggered" promise from
// the golden fixture. Asserted in 03-01.
func TestTSV_PlainCellsUnquoted(t *testing.T) {
	t.Parallel()
	cases := []string{
		"hello",
		"https://api.bunny.net",
		"/pullzone",
		"GET",
		"",
		"123 with spaces",
	}
	for _, in := range cases {
		if got := tsvQuote(in); got != in {
			t.Errorf("tsvQuote(%q) = %q; want unchanged", in, got)
		}
	}
}

// TestTSV_EmptyData: empty data emits the header line only (no data
// rows). For the []Tabler path with len==0, there is no instance to
// query for headers; tsvFormatter emits the joined-empty-headers line,
// which is just "\n". Document the deterministic choice here.
func TestTSV_EmptyData(t *testing.T) {
	t.Parallel()
	f, err := For("tsv")
	if err != nil {
		t.Fatalf("For(\"tsv\"): %v", err)
	}
	var buf bytes.Buffer
	if err := f.Format(&buf, []Tabler{}); err != nil {
		t.Fatalf("Format: %v", err)
	}
	if got, want := buf.String(), "\n"; got != want {
		t.Errorf("Format([]Tabler{}) = %q; want %q (single empty header line)", got, want)
	}
}
