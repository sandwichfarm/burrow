package format

import (
	"errors"
	"io"
)

// tsvFormatter writes data as tab-separated values with RFC-4180-style
// quoting on cells containing tab/newline/CR/double-quote. The full
// implementation lands in 03-01 Task 1-3.
type tsvFormatter struct{}

// errTSVNotImplemented is replaced by the real Format body in 03-01 Task 1-3.
var errTSVNotImplemented = errors.New("format: tsv formatter not yet implemented (PLAN_3-01 task 1-3)")

func (tsvFormatter) Format(w io.Writer, data any) error {
	_ = w
	_ = data
	return errTSVNotImplemented
} // PLAN_3-01 task 1-3: implementation pending
