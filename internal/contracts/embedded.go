package contracts

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed data/contract.json
var bundledContractRaw []byte

// Bundled returns the curated Bunny.net contract embedded into the binary
// at compile time via //go:embed. The returned value is a fresh deep copy;
// callers may mutate the returned Contract or its Endpoints freely.
//
// Used by `endpoints list` and friends as the fallback when no on-disk
// contract is found — see Resolve() in resolution.go for the search chain.
func Bundled() (Contract, error) {
	var c Contract
	if err := json.Unmarshal(bundledContractRaw, &c); err != nil {
		return Contract{}, fmt.Errorf("Bundled: parse embedded contract: %w", err)
	}
	if c.Version == 0 {
		c.Version = CurrentVersion
	}
	return c, nil
}

// BundledRaw returns the raw bytes of the embedded contract. Callers MUST
// NOT mutate the returned slice — it backs the //go:embed buffer.
//
// Intended for tests that want byte-level invariants (e.g., SHA256 checks).
func BundledRaw() []byte {
	return bundledContractRaw
}

// BundledSource returns the static SourceSpec identifier for the embedded
// contract. Used by `doctor` and the resolution chain to tell the user
// what they're looking at when no on-disk contract is found.
func BundledSource() SourceSpec {
	return SourceSpec{
		URL: "embedded://internal/contracts/data/contract.json",
	}
}
