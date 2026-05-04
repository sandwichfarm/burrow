// Package format provides output formatters (json, yaml, table, tsv) for
// burrow's read commands. Real implementations land across plans 03-01..03-04:
//   - jsonFormatter   → 03-01 (this plan)
//   - tsvFormatter    → 03-01 (this plan)
//   - yamlFormatter   → 03-02
//   - tableFormatter  → 03-03
//   - color helpers   → 03-04
package format

import (
	"errors"
	"fmt"
	"io"
)

// Formatter writes structured data to w. Implementations must produce
// deterministic output for the same input across invocations and must be
// safe to call concurrently on independent Formatter values.
type Formatter interface {
	Format(w io.Writer, data any) error
}

// ErrUnknownFormat is returned by For when the name is not recognized.
// Callers can check it with errors.Is.
var ErrUnknownFormat = errors.New("format: unknown format")

// For returns a Formatter for the given name. Recognized names are
// "json", "yaml", "table", and "tsv". An empty name returns an error
// containing "empty name"; an unrecognized name returns an error
// wrapping ErrUnknownFormat with the offending value and the supported
// list.
//
// The "table" formatter returned here is constructed with Color=false
// and Width=0 (auto-size from $COLUMNS / 120 fallback). Callers that
// want explicit control over color (e.g., to honor --no-color or
// IsTTY()) should use NewTable instead.
func For(name string) (Formatter, error) {
	switch name {
	case "json":
		return jsonFormatter{}, nil
	case "yaml":
		return yamlFormatter{}, nil
	case "table":
		return tableFormatter{}, nil
	case "tsv":
		return tsvFormatter{}, nil
	case "":
		return nil, fmt.Errorf("format: empty name")
	default:
		return nil, fmt.Errorf("%w %q (supported: json, yaml, table, tsv)", ErrUnknownFormat, name)
	}
}

// NewTable returns a tableFormatter with explicit color and width
// settings. color controls whether the header row is wrapped in ANSI
// bold; the structured formatters (json/yaml/tsv) NEVER emit ANSI
// regardless of input. width fixes the rendering width — pass 0 to
// auto-detect via $COLUMNS / 120 fallback (the typical production case).
//
// Callers in read commands typically resolve color via
// !App.NoColor && format.IsTTY(App.Out) before invoking this constructor;
// see internal/burrow/*_cmd.go for the canonical wireup.
func NewTable(color bool, width int) Formatter {
	return tableFormatter{Color: color, Width: width}
}
