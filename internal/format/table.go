package format

import (
	"errors"
	"io"
)

// tableFormatter is the human-readable aligned-column output formatter.
// The full implementation (Tabler + JSON-roundtrip fallback, width
// detection, 80% truncation, optional bold headers) lands in 03-03.
type tableFormatter struct{}

// errTableNotImplemented is returned by tableFormatter.Format until 03-03
// lands the real renderer.
var errTableNotImplemented = errors.New("format: table renderer not yet implemented (PLAN_3-03)")

func (tableFormatter) Format(w io.Writer, data any) error {
	_ = w
	_ = data
	return errTableNotImplemented
} // PLAN_3-03: implementation pending
