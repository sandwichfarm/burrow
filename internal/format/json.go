package format

import (
	"errors"
	"io"
)

// jsonFormatter writes data as a JSON document. The full implementation
// (encoding/json passthrough with MarshalIndent + trailing newline) lands
// in 03-01 Task 1-2.
type jsonFormatter struct{}

// errJSONNotImplemented is replaced by the real Format body in 03-01 Task 1-2.
var errJSONNotImplemented = errors.New("format: json formatter not yet implemented (PLAN_3-01 task 1-2)")

func (jsonFormatter) Format(w io.Writer, data any) error {
	_ = w
	_ = data
	return errJSONNotImplemented
} // PLAN_3-01 task 1-2: implementation pending
