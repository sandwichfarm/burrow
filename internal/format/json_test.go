package format

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/sandwich/burrow/internal/contracts"
)

// TestJSON_EmptySlice: jsonFormatter.Format on []any{} produces "[]\n" —
// an empty JSON array followed by exactly one newline. Asserted in 03-01.
func TestJSON_EmptySlice(t *testing.T) {
	t.Parallel()
	f, err := For("json")
	if err != nil {
		t.Fatalf("For(\"json\"): %v", err)
	}
	var buf bytes.Buffer
	if err := f.Format(&buf, []any{}); err != nil {
		t.Fatalf("Format: %v", err)
	}
	if got, want := buf.String(), "[]\n"; got != want {
		t.Errorf("Format([]any{}) = %q; want %q", got, want)
	}
}

// TestJSON_NestedStruct: jsonFormatter.Format on a contracts.Endpoint
// slice matches testdata/expected_endpoints.json byte-for-byte after
// MarshalIndent("", "  ") + trailing newline. Pinning the exact bytes
// catches regressions in marshaling order, indentation, or trailing-
// newline behavior. Asserted in 03-01.
func TestJSON_NestedStruct(t *testing.T) {
	t.Parallel()
	endpoints := []contracts.Endpoint{
		{
			ID:       "list-pullzones",
			Method:   "GET",
			Path:     "/pullzone",
			BaseURL:  "https://api.bunny.net",
			KeyScope: "account",
		},
		{
			ID:       "create-storagezone",
			Method:   "POST",
			Path:     "/storagezone",
			BaseURL:  "https://api.bunny.net",
			KeyScope: "account",
		},
	}
	f, err := For("json")
	if err != nil {
		t.Fatalf("For(\"json\"): %v", err)
	}
	var buf bytes.Buffer
	if err := f.Format(&buf, endpoints); err != nil {
		t.Fatalf("Format: %v", err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "expected_endpoints.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("Format() bytes mismatch\nGOT:\n%s\nWANT:\n%s", buf.String(), string(want))
	}
}

// TestJSON_NoTrailingGarbage: jsonFormatter writes exactly one JSON
// document followed by a single \n. No second JSON document, no extra
// whitespace. Validates UX-03 stdout-purity at the formatter layer.
// Asserted in 03-01.
func TestJSON_NoTrailingGarbage(t *testing.T) {
	t.Parallel()
	f, err := For("json")
	if err != nil {
		t.Fatalf("For(\"json\"): %v", err)
	}
	cases := []struct {
		name string
		in   any
	}{
		{"nil", nil},
		{"empty-slice", []any{}},
		{"map", map[string]any{"a": 1, "b": "two"}},
		{"nested", map[string]any{"outer": map[string]any{"inner": []any{1, 2, 3}}}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			if err := f.Format(&buf, tc.in); err != nil {
				t.Fatalf("Format: %v", err)
			}
			b := buf.Bytes()
			if len(b) == 0 || b[len(b)-1] != '\n' {
				t.Fatalf("output does not end with single \\n: %q", string(b))
			}
			// trailing newline is the only newline-terminated suffix; assert
			// no double-newline tail (which would indicate trailing garbage).
			if len(b) >= 2 && b[len(b)-2] == '\n' {
				t.Errorf("output ends with double newline: %q", string(b))
			}
			// Strip the trailing \n; the remainder must be a single valid
			// JSON document.
			doc := b[:len(b)-1]
			if !json.Valid(doc) {
				t.Errorf("body is not valid JSON: %q", string(doc))
			}
			// Re-parse to ensure decoder consumes the entire document.
			dec := json.NewDecoder(bytes.NewReader(doc))
			var sink any
			if err := dec.Decode(&sink); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if dec.More() {
				t.Errorf("unexpected trailing JSON token after first document")
			}
		})
	}
}
