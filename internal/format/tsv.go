package format

import (
	"fmt"
	"io"
	"strings"
)

// tsvFormatter writes data as tab-separated rows, with RFC-4180-style
// quoting on cells containing tab/newline/CR/double-quote. The header
// row comes from the first element's Tabler.Headers(); subsequent rows
// come from each element's .Row(). Empty input emits a single newline
// (the result of joining an empty header slice with no separator).
//
// In 03-01, the only supported input shape is a slice whose element
// type implements Tabler (typically `[]format.Tabler` after callers
// convert their concrete slice). Plan 03-03 extends `toGrid` with a
// reflection fallback for arbitrary structs and `[]map[string]any`.
type tsvFormatter struct{}

// Format writes data as TSV. Headers are emitted unquoted. Each cell
// in each row is RFC-4180 quoted if it contains tab, newline, CR, or
// a double quote; otherwise emitted bare.
func (tsvFormatter) Format(w io.Writer, data any) error {
	headers, rows, err := toGrid(data)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, strings.Join(headers, "\t")); err != nil {
		return err
	}
	for _, row := range rows {
		quoted := make([]string, len(row))
		for i, c := range row {
			quoted[i] = tsvQuote(c)
		}
		if _, err := fmt.Fprintln(w, strings.Join(quoted, "\t")); err != nil {
			return err
		}
	}
	return nil
}

// tsvQuote applies RFC-4180-style quoting: cells containing tab,
// newline, CR, or a double quote are wrapped in "..." with embedded
// double quotes doubled (e.g., `a"b` -> `"a""b"`). Cells without any
// of those characters are returned unchanged. The chosen quoting set
// matches the cells that would otherwise corrupt a naive
// `strings.Join(row, "\t")` parse.
func tsvQuote(s string) string {
	if !strings.ContainsAny(s, "\t\n\r\"") {
		return s
	}
	return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
}
