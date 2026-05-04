package format

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// tableFormatter is the human-readable aligned-column output formatter.
//
// Color, when true, wraps the header row in ANSI bold (\x1b[1m...\x1b[0m).
// The decision of when to enable color (TTY + NO_COLOR + --no-color
// negotiation) lives in 03-04; this formatter just consumes the flag.
//
// Width, when > 0, fixes the rendering width. When 0 (the typical
// production case) the formatter calls effectiveWidth() at Format time
// to read $COLUMNS or fall back to 120.
type tableFormatter struct {
	Color bool
	Width int
}

// ANSI escape codes — the only color the v1 table formatter emits.
const (
	ansiBold  = "\x1b[1m"
	ansiReset = "\x1b[0m"
)

// minTruncCap is the smallest per-cell rune budget we'll truncate to.
// Below this, "..." dominates the cell and the output stops being useful;
// we floor at 10 so even a misconfigured COLUMNS=20 (just above
// minUsableWidth) still produces a readable cap of 16, but extreme cases
// (tiny widths, many columns) at least emit *something* legible.
const minTruncCap = 10

// Format renders data as an aligned-column table.
//
// Algorithm (RESEARCH Pattern 4):
//  1. toGrid(data) normalizes any → ([]string headers, [][]string rows).
//     Empty headers means empty data; the formatter writes nothing.
//  2. effectiveWidth() → width; truncCap = width * 80 / 100 (clamped to
//     minTruncCap). Each cell longer than truncCap is replaced with its
//     truncated form (last 3 runes become "...").
//  3. Per-column natural width = max rune count across header + every
//     cell in that column.
//  4. Header row is emitted (bolded if Color=true), then each data row.
//     Separator between cells is a fixed 2-space gap. The final cell on
//     each row is emitted unpadded — trailing whitespace is meaningless
//     and visually noisy.
func (f tableFormatter) Format(w io.Writer, data any) error {
	headers, rows, err := toGrid(data)
	if err != nil {
		return err
	}
	if headers == nil {
		// Empty data — write nothing. JSON formatter would emit "[]" or
		// "{}"; the table formatter's empty form is just no output.
		return nil
	}
	width := f.Width
	if width <= 0 {
		width = effectiveWidth()
	}
	return renderGrid(w, headers, rows, f.Color, width)
}

// renderGrid is the core layout pass. It assumes headers is non-nil
// (callers should short-circuit on empty data) and that all rows have
// length <= len(headers); shorter rows are padded with "" cells.
func renderGrid(w io.Writer, headers []string, rows [][]string, color bool, maxWidth int) error {
	truncCap := maxWidth * 80 / 100
	if truncCap < minTruncCap {
		truncCap = minTruncCap
	}
	nCols := len(headers)

	// 1. Per-cell truncation pass — clip any cell exceeding truncCap.
	tHeaders := make([]string, nCols)
	for i, h := range headers {
		tHeaders[i] = truncate(h, truncCap)
	}
	tRows := make([][]string, len(rows))
	for i, row := range rows {
		// Pad short rows up to nCols and truncate each cell.
		cells := make([]string, nCols)
		for j := 0; j < nCols; j++ {
			if j < len(row) {
				cells[j] = truncate(row[j], truncCap)
			}
		}
		tRows[i] = cells
	}

	// 2. Column widths = max rune count across header + each row cell.
	colW := make([]int, nCols)
	for i, h := range tHeaders {
		colW[i] = utf8.RuneCountInString(h)
	}
	for _, row := range tRows {
		for i := 0; i < nCols; i++ {
			if n := utf8.RuneCountInString(row[i]); n > colW[i] {
				colW[i] = n
			}
		}
	}

	// 3. Header row (optionally bolded).
	if err := writeRow(w, tHeaders, colW, color); err != nil {
		return err
	}
	// 4. Data rows — never bolded.
	for _, row := range tRows {
		if err := writeRow(w, row, colW, false); err != nil {
			return err
		}
	}
	return nil
}

// writeRow emits one row: each cell padded to its column width with
// trailing spaces, joined by a 2-space gap, terminated with "\n". The
// final cell is emitted unpadded so we don't trail whitespace.
//
// When bold is true, each cell is wrapped with ANSI bold/reset; the
// padding stays outside the escape sequence so width math remains
// correct in the printable plane.
func writeRow(w io.Writer, cells []string, colW []int, bold bool) error {
	last := len(cells) - 1
	for i, c := range cells {
		// Cell content (optionally bolded).
		out := c
		if bold {
			out = ansiBold + out + ansiReset
		}
		// Pad to column width — only if not the last cell.
		if i != last {
			padN := colW[i] - utf8.RuneCountInString(c)
			if padN < 0 {
				padN = 0
			}
			out = out + strings.Repeat(" ", padN)
		}
		// 2-space gap before non-first cells.
		if i > 0 {
			if _, err := fmt.Fprint(w, "  "); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprint(w, out); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w)
	return err
}
