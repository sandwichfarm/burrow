package format

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTable_TablerInterface: a slice of types implementing Tabler renders
// Headers() once, then each Row() into aligned columns. The header row
// uses 2-space gaps between columns; cells are right-padded to column
// width except the last, which is emitted unpadded.
func TestTable_TablerInterface(t *testing.T) {
	t.Parallel()
	rows := []Tabler{
		endpointTabler{Method: "GET", Path: "/pullzone", Scope: "account", BaseURL: "https://api.bunny.net"},
		endpointTabler{Method: "POST", Path: "/storagezone", Scope: "account", BaseURL: "https://api.bunny.net"},
	}
	f := tableFormatter{Color: false, Width: 120}
	var buf bytes.Buffer
	if err := f.Format(&buf, rows); err != nil {
		t.Fatalf("Format: %v", err)
	}
	got := buf.String()
	// Header line is the first line, columns padded to longest cell, 2-space gap.
	wantFirstLine := "METHOD  PATH          SCOPE    BASE_URL"
	firstLine := strings.SplitN(got, "\n", 2)[0]
	if firstLine != wantFirstLine {
		t.Errorf("first line = %q; want %q", firstLine, wantFirstLine)
	}
	// Data lines aligned.
	if !strings.Contains(got, "GET     /pullzone     account  https://api.bunny.net\n") {
		t.Errorf("missing GET row in:\n%s", got)
	}
	if !strings.Contains(got, "POST    /storagezone  account  https://api.bunny.net\n") {
		t.Errorf("missing POST row in:\n%s", got)
	}
}

// TestTable_JSONFallback: a slice without a Tabler adapter falls back via
// the JSON-roundtrip path (data → []map[string]any → toGrid). Headers
// appear in alphabetical order (sorted union of map keys).
func TestTable_JSONFallback(t *testing.T) {
	t.Parallel()
	data := []map[string]any{
		{"a": "1", "b": "x"},
		{"a": "2", "b": "y"},
	}
	f := tableFormatter{Color: false, Width: 120}
	var buf bytes.Buffer
	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}
	got := buf.String()
	// Headers should be sorted: a, b.
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("want 3 lines (header + 2 rows); got %d:\n%s", len(lines), got)
	}
	if lines[0] != "a  b" {
		t.Errorf("header = %q; want %q", lines[0], "a  b")
	}
	if lines[1] != "1  x" {
		t.Errorf("row1 = %q; want %q", lines[1], "1  x")
	}
	if lines[2] != "2  y" {
		t.Errorf("row2 = %q; want %q", lines[2], "2  y")
	}
}

// TestTable_JSONFallback_SingleMap: a single map[string]any renders as a
// 2-column KEY VALUE table with rows sorted by key.
func TestTable_JSONFallback_SingleMap(t *testing.T) {
	t.Parallel()
	data := map[string]any{"name": "burrow", "version": "1.0"}
	f := tableFormatter{Color: false, Width: 120}
	var buf bytes.Buffer
	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}
	got := buf.String()
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("want 3 lines (KEY VALUE header + 2 rows); got %d:\n%s", len(lines), got)
	}
	if lines[0] != "KEY      VALUE" {
		t.Errorf("header = %q; want %q", lines[0], "KEY      VALUE")
	}
	// Sorted by key: name, version.
	if lines[1] != "name     burrow" {
		t.Errorf("row1 = %q; want %q", lines[1], "name     burrow")
	}
	if lines[2] != "version  1.0" {
		t.Errorf("row2 = %q; want %q", lines[2], "version  1.0")
	}
}

// TestTable_EmptySlice: an empty []Tabler produces empty output (no
// headers, no rows). toGrid returns nil headers; the formatter writes
// nothing.
func TestTable_EmptySlice(t *testing.T) {
	t.Parallel()
	f := tableFormatter{Color: false, Width: 120}
	var buf bytes.Buffer
	if err := f.Format(&buf, []Tabler{}); err != nil {
		t.Fatalf("Format: %v", err)
	}
	if got := buf.String(); got != "" {
		t.Errorf("Format([]Tabler{}) = %q; want empty string", got)
	}
}

// TestTable_GoldenEndpoints: the 2-endpoint fixture renders byte-identical
// to testdata/expected_endpoints.table.
func TestTable_GoldenEndpoints(t *testing.T) {
	t.Parallel()
	rows := []Tabler{
		endpointTabler{Method: "GET", Path: "/pullzone", Scope: "account", BaseURL: "https://api.bunny.net"},
		endpointTabler{Method: "POST", Path: "/storagezone", Scope: "account", BaseURL: "https://api.bunny.net"},
	}
	f := tableFormatter{Color: false, Width: 120}
	var buf bytes.Buffer
	if err := f.Format(&buf, rows); err != nil {
		t.Fatalf("Format: %v", err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "expected_endpoints.table"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("Format() bytes mismatch\nGOT:\n%q\nWANT:\n%q", buf.String(), string(want))
	}
}

// TestTable_ColorBoldsHeader: when Color is true, the header line is
// wrapped in ANSI bold (\x1b[1m...\x1b[0m). Data rows remain unbolded.
func TestTable_ColorBoldsHeader(t *testing.T) {
	t.Parallel()
	rows := []Tabler{
		endpointTabler{Method: "GET", Path: "/x", Scope: "a", BaseURL: "u"},
	}
	f := tableFormatter{Color: true, Width: 120}
	var buf bytes.Buffer
	if err := f.Format(&buf, rows); err != nil {
		t.Fatalf("Format: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "\x1b[1m") {
		t.Errorf("expected ANSI bold prefix \\x1b[1m in output:\n%q", got)
	}
	if !strings.Contains(got, "\x1b[0m") {
		t.Errorf("expected ANSI reset \\x1b[0m in output:\n%q", got)
	}
	// Data row line must NOT contain ANSI codes.
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("want at least 2 lines, got %d:\n%s", len(lines), got)
	}
	if strings.Contains(lines[1], "\x1b[") {
		t.Errorf("data row contains ANSI escape: %q", lines[1])
	}
}

// TestTable_TruncatesCellOver80Percent: a cell longer than 80% of the
// effective width is truncated with "...".
func TestTable_TruncatesCellOver80Percent(t *testing.T) {
	t.Parallel()
	// Width 50 → truncCap = 40. Build a 60-char cell that must be clipped.
	long := strings.Repeat("X", 60)
	rows := []Tabler{
		endpointTabler{Method: "GET", Path: long, Scope: "a", BaseURL: "u"},
	}
	f := tableFormatter{Color: false, Width: 50}
	var buf bytes.Buffer
	if err := f.Format(&buf, rows); err != nil {
		t.Fatalf("Format: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "...") {
		t.Errorf("expected '...' suffix from truncation in:\n%s", got)
	}
	// The full 60-char string should not appear.
	if strings.Contains(got, long) {
		t.Errorf("expected long cell to be truncated; full string still present:\n%s", got)
	}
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
