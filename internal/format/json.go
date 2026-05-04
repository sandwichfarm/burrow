package format

import (
	"encoding/json"
	"fmt"
	"io"
)

// jsonFormatter writes data as a JSON document, indented with two spaces
// and terminated by a single trailing newline. The output is exactly one
// JSON document — no leading whitespace, no trailing data, no extra
// blank lines — so callers may rely on `json.Valid(buf.Bytes())` for
// stdout-purity assertions (UX-03 / TEST-04).
type jsonFormatter struct{}

// Format marshals data via encoding/json with 2-space indentation and
// appends a single newline. Errors from json.Marshal are wrapped with a
// "json: marshal: " prefix; errors from the writer are returned bare so
// callers can pattern-match on io.ErrShortWrite, etc.
func (jsonFormatter) Format(w io.Writer, data any) error {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("json: marshal: %w", err)
	}
	b = append(b, '\n')
	_, err = w.Write(b)
	return err
}
