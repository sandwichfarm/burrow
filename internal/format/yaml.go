package format

import (
	"errors"
	"io"
)

// yamlFormatter is the YAML output formatter. The full custom emitter
// lands in 03-02 (RESEARCH Pattern 3: JSON round-trip pre-pass + block-
// style emission). Until then, Format returns a sentinel error so the
// For factory can hand a non-nil value back to callers but actual usage
// fails loudly.
type yamlFormatter struct{}

// errYAMLNotImplemented is returned by yamlFormatter.Format until 03-02
// lands the real emitter. Kept package-private — callers should not
// pattern-match on it.
var errYAMLNotImplemented = errors.New("format: yaml emitter not yet implemented (PLAN_3-02)")

func (yamlFormatter) Format(w io.Writer, data any) error {
	_ = w
	_ = data
	return errYAMLNotImplemented
} // PLAN_3-02: implementation pending
