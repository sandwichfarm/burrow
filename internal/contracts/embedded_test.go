package contracts

import (
	"encoding/json"
	"testing"
)

// TestBundled_NonEmpty pins TEST-05 / CONT-01: BundledRaw() returns the
// embedded contract bytes.
func TestBundled_NonEmpty(t *testing.T) {
	t.Parallel()
	raw := BundledRaw()
	if len(raw) == 0 {
		t.Fatalf("expected non-empty bundled contract bytes, got 0")
	}
}

// TestBundled_Parses pins TEST-05 / CONT-01: Bundled() returns a parsed
// Contract with Version=CurrentVersion and at least 2 endpoints.
func TestBundled_Parses(t *testing.T) {
	t.Parallel()
	c, err := Bundled()
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	if c.Version != CurrentVersion {
		t.Fatalf("expected version %d, got %d", CurrentVersion, c.Version)
	}
	if len(c.Endpoints) < 2 {
		t.Fatalf("expected >=2 endpoints, got %d", len(c.Endpoints))
	}
}

// TestBundled_HasExpectedGroups pins CONT-01: the bundled contract spans
// all three key_scope values (account, storage, stream).
//
// Re-parsed via map[string]any so this test is independent of when the
// typed Endpoint.KeyScope field lands (02-03). Once the typed field
// exists, callers may simplify by reading c.Endpoints[i].KeyScope directly.
func TestBundled_HasExpectedGroups(t *testing.T) {
	t.Parallel()
	if _, err := Bundled(); err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(BundledRaw(), &raw); err != nil {
		t.Fatalf("re-parse: %v", err)
	}
	scopes := map[string]int{}
	eps, _ := raw["endpoints"].([]any)
	for _, ep := range eps {
		m, _ := ep.(map[string]any)
		if s, ok := m["key_scope"].(string); ok {
			scopes[s]++
		}
	}
	for _, want := range []string{"account", "storage", "stream"} {
		if scopes[want] == 0 {
			t.Fatalf("expected at least one endpoint with key_scope=%q, got counts=%v", want, scopes)
		}
	}
}

// TestBundledRaw_RoundTrip pins TEST-05: parsing BundledRaw() directly
// yields the same endpoint count as Bundled().
func TestBundledRaw_RoundTrip(t *testing.T) {
	t.Parallel()
	c1, err := Bundled()
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	var c2 Contract
	if err := json.Unmarshal(BundledRaw(), &c2); err != nil {
		t.Fatalf("re-unmarshal BundledRaw: %v", err)
	}
	if len(c1.Endpoints) != len(c2.Endpoints) {
		t.Fatalf("endpoint count mismatch: Bundled()=%d, BundledRaw()=%d",
			len(c1.Endpoints), len(c2.Endpoints))
	}
}
