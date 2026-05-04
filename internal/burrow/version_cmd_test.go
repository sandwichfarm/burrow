package burrow

import "testing"

// TestVersion_Human: `burrow version` (no --json) prints exactly one line
// to stdout matching ^burrow .* \(commit .*, built .*\)$ and exit code 0.
// Pins UX-04 default behavior. Asserted in 03-06.
func TestVersion_Human(t *testing.T) {
	t.Skip("PLAN_3-06: implementation pending")
	t.Parallel()
	app := NewApp(BuildInfo{Version: "test", Commit: "abc", Date: "2026-01-01"})
	_ = versionCommand(app)
}

// TestVersion_JSON_AllFieldsPresent: `burrow version --json` emits a JSON
// object with exactly four keys: version, commit, date, go_version.
// Pins UX-04 wire shape. Asserted in 03-06.
func TestVersion_JSON_AllFieldsPresent(t *testing.T) {
	t.Skip("PLAN_3-06: implementation pending")
	t.Parallel()
}

// TestVersion_JSON_GoVersionStartsWithGo: the go_version field starts
// with "go" (e.g., "go1.21.5"). Pins RESEARCH.md Pitfall 9 — don't pin
// the exact string; only the prefix. Asserted in 03-06.
func TestVersion_JSON_GoVersionStartsWithGo(t *testing.T) {
	t.Skip("PLAN_3-06: implementation pending")
	t.Parallel()
}

// TestVersion_JSON_StdoutPure: `burrow version --json` produces stdout
// that satisfies json.Valid; no extra bytes (notices, banners). Pins
// UX-03/TEST-04 stdout-purity for version. Asserted in 03-06.
func TestVersion_JSON_StdoutPure(t *testing.T) {
	t.Skip("PLAN_3-06: implementation pending")
	t.Parallel()
}

// TestVersion_JSON_NoExtraFields: the emitted JSON has exactly four
// top-level keys (version, commit, date, go_version) — no extras like
// build_info or platform. Pins UX-04 "exact shape" requirement. Asserted
// in 03-06.
func TestVersion_JSON_NoExtraFields(t *testing.T) {
	t.Skip("PLAN_3-06: implementation pending")
	t.Parallel()
}
