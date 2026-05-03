package readme

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
)

// expectedShapeHash is the SHA-256 of the alphabetically-sorted set of top-level
// keys in Bunny's SSR props JSON, captured from internal/readme/testdata/wellformed.html.
//
// When Bunny / ReadMe restructure their SSR markup (add or remove top-level keys),
// this constant must be re-baked: TestShapeHash_BakedHashMatchesFixture will fail
// and print the new hash, which is then copied here in a deliberate, reviewable
// code change. The CheckShape warning gives users advance notice that sync output
// may be incomplete before that re-bake happens.
//
// Baked from internal/readme/testdata/wellformed.html via
// TestShapeHash_BakedHashMatchesFixture (test-fails-once protocol per
// 01-RESEARCH Pattern 6). The fixture is synthetic (per 01-00 deviation #1:
// live Bunny docs at docs.bunny.net are CSR-only with no ssr-props markup);
// the first real-world `contracts sync` against a future SSR-rendered Bunny
// docs page will likely WARN, prompting a re-bake from a live capture.
//
// Top-level keys hashed: apiDefinitions, document, oasPublicUrl, reqUrl, sidebar.
const expectedShapeHash = "8cd1a0ba36f5f29ed7795b68961bc15e4ad9150d9e5b14e8e4bdcd4f3bc8822d"

// ShapeHash returns a SHA-256 hex digest over the alphabetically-sorted set of
// top-level keys in the SSR JSON. Stable across content changes (same key set
// always yields the same hash regardless of value bytes); sensitive to
// structural changes (added or removed top-level keys yield a different hash).
func ShapeHash(raw []byte) (string, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", err
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// CheckShape compares the live SSR JSON shape against the baked baseline.
// Returns (changed, gotHash, err). On changed=true the caller emits a stderr
// warning and continues best-effort parsing — shape drift is not a hard error.
func CheckShape(raw []byte) (bool, string, error) {
	got, err := ShapeHash(raw)
	if err != nil {
		return false, "", err
	}
	return got != expectedShapeHash, got, nil
}

// ExpectedShapeHash returns the baked baseline hash so callers can include it
// in warning text ("got X, expected Y").
func ExpectedShapeHash() string {
	return expectedShapeHash
}
