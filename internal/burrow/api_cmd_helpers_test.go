package burrow

import (
	"bytes"
	"strings"
	"testing"
)

func TestBuildRequestBody_RejectsMultipleSources(t *testing.T) {
	t.Parallel()

	_, _, err := buildRequestBody(strings.NewReader(""), "{}", "x", false)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestBuildRequestBody_InvalidJSON(t *testing.T) {
	t.Parallel()

	_, _, err := buildRequestBody(strings.NewReader(""), "{", "", false)
	if err == nil {
		t.Fatalf("expected invalid JSON error")
	}
}

func TestParseHeader(t *testing.T) {
	t.Parallel()

	k, v, err := parseHeader("Accept: application/json")
	if err != nil || k != "Accept" || v != "application/json" {
		t.Fatalf("unexpected parse: %q %q %v", k, v, err)
	}
	k, v, err = parseHeader("X=Y")
	if err != nil || k != "X" || v != "Y" {
		t.Fatalf("unexpected parse: %q %q %v", k, v, err)
	}
	if _, _, err := parseHeader("bad"); err == nil {
		t.Fatalf("expected error")
	}
}

func TestTryPrettyJSON(t *testing.T) {
	t.Parallel()

	in := []byte(`{"a":1}`)
	out, ok := tryPrettyJSON(in)
	if !ok {
		t.Fatalf("expected ok")
	}
	if !bytes.Contains(out, []byte("\n")) {
		t.Fatalf("expected pretty JSON, got %q", string(out))
	}
}

func TestLooksLikeJSON(t *testing.T) {
	t.Parallel()

	if !looksLikeJSON("application/json", []byte("x")) {
		t.Fatalf("expected json content-type to be treated as json")
	}
	if !looksLikeJSON("text/plain", []byte(`{"a":1}`)) {
		t.Fatalf("expected leading '{' to be treated as json")
	}
	if looksLikeJSON("text/plain", []byte("x")) {
		t.Fatalf("did not expect plain text to be treated as json")
	}
}
