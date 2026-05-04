package contracts

import (
	"testing"
)

// TestBundled_NonEmpty pins TEST-05 / CONT-01: BundledRaw() returns the
// embedded contract bytes. RED until 02-01 (bundled-contract) lands the
// `//go:embed data/contract.json` and exposes BundledRaw() / Bundled().
func TestBundled_NonEmpty(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-01 (bundled-contract)")
	// Once 02-01 lands, delete the t.Skip line and uncomment below.
	/*
		raw := BundledRaw()
		if len(raw) == 0 {
			t.Fatalf("expected non-empty bundled contract bytes")
		}
	*/
}

// TestBundled_Parses pins TEST-05 / CONT-01: Bundled() returns a parsed
// Contract with at least 2 endpoints (matching the stub data/contract.json
// shape).
func TestBundled_Parses(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-01 (bundled-contract)")
	/*
		c, err := Bundled()
		if err != nil {
			t.Fatalf("Bundled: %v", err)
		}
		if len(c.Endpoints) < 2 {
			t.Fatalf("expected at least 2 endpoints in bundled contract, got %d", len(c.Endpoints))
		}
	*/
}

// TestBundled_HasExpectedGroups pins CONT-01: the bundled contract spans
// all three key_scope values (account, storage, stream). Today the stub
// only spans account+storage; this test will tighten when 02-01 swaps in
// the maintainer-regenerated full contract.
func TestBundled_HasExpectedGroups(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-01 (bundled-contract); tightened to 3 scopes when full contract lands")
	/*
		c, err := Bundled()
		if err != nil {
			t.Fatalf("Bundled: %v", err)
		}
		want := map[string]bool{"account": false, "storage": false, "stream": false}
		for _, e := range c.Endpoints {
			if _, ok := want[e.KeyScope]; ok {
				want[e.KeyScope] = true
			}
		}
		for scope, found := range want {
			if !found {
				t.Errorf("bundled contract missing endpoint with key_scope=%q", scope)
			}
		}
	*/
}

// TestBundledRaw_RoundTrip pins TEST-05: parsing BundledRaw() directly
// yields the same endpoint count as Bundled().
func TestBundledRaw_RoundTrip(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-01 (bundled-contract)")
	/*
		raw := BundledRaw()
		var fromRaw Contract
		if err := json.Unmarshal(raw, &fromRaw); err != nil {
			t.Fatalf("Unmarshal raw: %v", err)
		}
		viaBundled, err := Bundled()
		if err != nil {
			t.Fatalf("Bundled: %v", err)
		}
		if len(fromRaw.Endpoints) != len(viaBundled.Endpoints) {
			t.Fatalf("Bundled() endpoint count %d != BundledRaw parsed %d", len(viaBundled.Endpoints), len(fromRaw.Endpoints))
		}
	*/
}
