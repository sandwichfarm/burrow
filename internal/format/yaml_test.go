package format

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

// canonicalEndpoints is the locked 2-endpoint fixture mirrored across
// the JSON / YAML / table / TSV golden files in testdata/.
func canonicalEndpoints() []map[string]any {
	return []map[string]any{
		{"id": "list-pullzones", "method": "GET", "path": "/pullzone", "base_url": "https://api.bunny.net", "key_scope": "account"},
		{"id": "create-storagezone", "method": "POST", "path": "/storagezone", "base_url": "https://api.bunny.net", "key_scope": "account"},
	}
}

// TestYAML_EmitMatchesGolden: yamlFormatter.Format on the 2-endpoint
// fixture matches testdata/expected_endpoints.yaml byte-for-byte.
func TestYAML_EmitMatchesGolden(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if err := (yamlFormatter{}).Format(&buf, canonicalEndpoints()); err != nil {
		t.Fatalf("Format: %v", err)
	}
	golden, err := os.ReadFile(filepath.Join("testdata", "expected_endpoints.yaml"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), golden) {
		t.Fatalf("yaml emit mismatch:\nGOT (%d bytes):\n%s\nWANT (%d bytes):\n%s",
			buf.Len(), buf.String(), len(golden), string(golden))
	}
}

// TestYAML_RoundTrip: marshal endpoints to YAML via yamlFormatter, parse
// emitted bytes through gopkg.in/yaml.v3, then assert the parsed tree
// equals the JSON-canonical form of the original input. Pins TEST-03 —
// our emitter produces YAML that the canonical parser reads back to the
// same any tree as encoding/json. yaml.v3 is test-only.
func TestYAML_RoundTrip(t *testing.T) {
	t.Parallel()
	input := canonicalEndpoints()

	var buf bytes.Buffer
	if err := (yamlFormatter{}).Format(&buf, input); err != nil {
		t.Fatalf("Format: %v", err)
	}

	// Parse our emitted YAML through yaml.v3.
	var parsed any
	if err := yaml.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("yaml.Unmarshal of our emission failed: %v\nemission was:\n%s", err, buf.String())
	}

	// Canonicalize both sides through json.Marshal+Unmarshal so map
	// types and number normalization match.
	canonical := canonicalize(t, input)
	parsedCanon := canonicalize(t, parsed)
	if !reflect.DeepEqual(parsedCanon, canonical) {
		t.Fatalf("round-trip mismatch:\n  parsed  : %#v\n  expected: %#v", parsedCanon, canonical)
	}
}

// canonicalize routes v through encoding/json to normalize the shape
// (map[string]interface{}, float64 numbers, etc.) so reflect.DeepEqual
// can compare cleanly across yaml.v3 / JSON paths.
func canonicalize(t *testing.T, v any) any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("canonicalize json.Marshal: %v", err)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("canonicalize json.Unmarshal: %v", err)
	}
	return out
}

// TestYAML_EmptySlice: empty slice emits "[]\n".
func TestYAML_EmptySlice(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if err := (yamlFormatter{}).Format(&buf, []any{}); err != nil {
		t.Fatalf("Format: %v", err)
	}
	if got := buf.String(); got != "[]\n" {
		t.Fatalf("got %q, want %q", got, "[]\n")
	}
}

// TestYAML_EmptyMap: empty map emits "{}\n".
func TestYAML_EmptyMap(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if err := (yamlFormatter{}).Format(&buf, map[string]any{}); err != nil {
		t.Fatalf("Format: %v", err)
	}
	if got := buf.String(); got != "{}\n" {
		t.Fatalf("got %q, want %q", got, "{}\n")
	}
}

// TestYAML_Nested: nested map {"a": {"b": "c"}} emits indented block-
// style YAML and round-trips correctly through yaml.v3.
func TestYAML_Nested(t *testing.T) {
	t.Parallel()
	input := map[string]any{"a": map[string]any{"b": "c"}}
	var buf bytes.Buffer
	if err := (yamlFormatter{}).Format(&buf, input); err != nil {
		t.Fatalf("Format: %v", err)
	}
	want := "a:\n  b: c\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	// Round-trip through yaml.v3.
	var parsed any
	if err := yaml.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	if !reflect.DeepEqual(canonicalize(t, parsed), canonicalize(t, input)) {
		t.Fatalf("round-trip mismatch:\n  parsed: %#v\n  input : %#v", parsed, input)
	}
}

// TestYAML_SpecialChars_Description: an entry with description containing
// colon, double-quote, and hash emits a JSON-quoted scalar (per
// needsQuoting) and round-trips to the original via yaml.v3. Pins
// Pitfall 5 from RESEARCH.md.
func TestYAML_SpecialChars_Description(t *testing.T) {
	t.Parallel()
	input := map[string]any{
		"id":          "list-pullzones",
		"description": `Get pull zones: returns "list" # filtered`,
	}
	var buf bytes.Buffer
	if err := (yamlFormatter{}).Format(&buf, input); err != nil {
		t.Fatalf("Format: %v", err)
	}
	got := buf.String()
	// The description value must be quoted (contains : and " and #).
	wantContains := `description: "Get pull zones: returns \"list\" # filtered"`
	if !bytes.Contains([]byte(got), []byte(wantContains)) {
		t.Fatalf("expected JSON-quoted description in output:\n%s\nlooking for: %s", got, wantContains)
	}
	// Round-trip: yaml.v3 parses back to the same string.
	var parsed map[string]any
	if err := yaml.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	if parsed["description"] != input["description"] {
		t.Fatalf("description round-trip mismatch:\n  got : %q\n  want: %q", parsed["description"], input["description"])
	}
}

// TestYAML_DeterministicMapOrder: same input produces byte-identical
// output across 10 invocations. Pins RESEARCH.md Pitfall 2 — Go map
// iteration order is randomized; emitter must sort.Strings on keys.
func TestYAML_DeterministicMapOrder(t *testing.T) {
	t.Parallel()
	input := map[string]any{
		"zebra":   "z",
		"alpha":   "a",
		"mango":   "m",
		"baker":   "b",
		"yankee":  "y",
		"charlie": "c",
		"echo":    "e",
		"delta":   "d",
		"foxtrot": "f",
	}
	var first bytes.Buffer
	if err := (yamlFormatter{}).Format(&first, input); err != nil {
		t.Fatalf("Format[0]: %v", err)
	}
	for i := 1; i < 10; i++ {
		var buf bytes.Buffer
		if err := (yamlFormatter{}).Format(&buf, input); err != nil {
			t.Fatalf("Format[%d]: %v", i, err)
		}
		if !bytes.Equal(buf.Bytes(), first.Bytes()) {
			t.Fatalf("non-deterministic output at iteration %d:\n  first[%d]: %q\n  this  [%d]: %q",
				i, first.Len(), first.String(), buf.Len(), buf.String())
		}
	}
}
