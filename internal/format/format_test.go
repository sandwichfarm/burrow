package format

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// TestFor_Json: format.For("json") returns a non-nil Formatter that writes
// valid JSON to the writer. Asserted in 03-01 by checking the concrete type
// returned by the factory; the full marshaling assertions live in
// TestJSON_*.
func TestFor_Json(t *testing.T) {
	t.Parallel()
	f, err := For("json")
	if err != nil {
		t.Fatalf("For(\"json\") returned error: %v", err)
	}
	if f == nil {
		t.Fatal("For(\"json\") returned nil Formatter")
	}
	got := reflect.TypeOf(f).String()
	if got != "format.jsonFormatter" {
		t.Errorf("For(\"json\") returned %s; want format.jsonFormatter", got)
	}
}

// TestFor_YAML: format.For("yaml") returns a yamlFormatter; output round-
// trips via gopkg.in/yaml.v3 into a Go map equal to the original JSON-
// marshaled shape. Asserted in 03-02.
func TestFor_YAML(t *testing.T) {
	t.Skip("PLAN_3-02: implementation pending")
	t.Parallel()
	_, _ = For("yaml")
}

// TestFor_Table: format.For("table") returns a tableFormatter. The Wave 1
// implementation in 03-03 returns a value that closes over color/width.
func TestFor_Table(t *testing.T) {
	t.Skip("PLAN_3-03: implementation pending")
	t.Parallel()
	_, _ = For("table")
}

// TestFor_TSV: format.For("tsv") returns a tsvFormatter. Asserted in 03-01.
func TestFor_TSV(t *testing.T) {
	t.Parallel()
	f, err := For("tsv")
	if err != nil {
		t.Fatalf("For(\"tsv\") returned error: %v", err)
	}
	if f == nil {
		t.Fatal("For(\"tsv\") returned nil Formatter")
	}
	got := reflect.TypeOf(f).String()
	if got != "format.tsvFormatter" {
		t.Errorf("For(\"tsv\") returned %s; want format.tsvFormatter", got)
	}
}

// TestFor_Unknown: format.For("unknown") returns an error matching
// ErrUnknownFormat (or a wrapped error containing the name). Asserted in
// 03-01 — this guards user-typo'd --output values.
func TestFor_Unknown(t *testing.T) {
	t.Parallel()
	f, err := For("nope")
	if err == nil {
		t.Fatal("For(\"nope\") returned nil error; want ErrUnknownFormat wrap")
	}
	if f != nil {
		t.Errorf("For(\"nope\") returned non-nil Formatter %v", f)
	}
	if !errors.Is(err, ErrUnknownFormat) {
		t.Errorf("err does not wrap ErrUnknownFormat; got %v", err)
	}
	if !strings.Contains(err.Error(), "unknown format") {
		t.Errorf("err.Error() = %q; want substring \"unknown format\"", err.Error())
	}
	if !strings.Contains(err.Error(), `"nope"`) {
		t.Errorf("err.Error() = %q; want quoted offending name %q", err.Error(), "nope")
	}
}

// TestFor_Empty: format.For("") returns an error containing "empty name".
// Asserted in 03-01 — protects against unset --output flags reaching the
// factory when callers forget to apply per-command defaults.
func TestFor_Empty(t *testing.T) {
	t.Parallel()
	f, err := For("")
	if err == nil {
		t.Fatal("For(\"\") returned nil error; want \"empty name\" error")
	}
	if f != nil {
		t.Errorf("For(\"\") returned non-nil Formatter %v", f)
	}
	if !strings.Contains(err.Error(), "empty name") {
		t.Errorf("err.Error() = %q; want substring \"empty name\"", err.Error())
	}
}
