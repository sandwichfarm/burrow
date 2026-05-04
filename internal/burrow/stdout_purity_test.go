package burrow

import "testing"

// TestStdoutPurity_EndpointsListJSON: run `endpoints list --output json`
// via App; assert json.Valid(stdout); assert no "Note:"/"Warning:"/
// "DEBUG" tokens on stdout. Pins UX-03 + TEST-04 stdout-purity for the
// canonical read command. Asserted in 03-08.
func TestStdoutPurity_EndpointsListJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestStdoutPurity_ContractsShowJSON: same purity assertion for
// `contracts show --output json`. Asserted in 03-08.
func TestStdoutPurity_ContractsShowJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestStdoutPurity_ContractsValidateJSON: same purity assertion for
// `contracts validate --output json`. Asserted in 03-08.
func TestStdoutPurity_ContractsValidateJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestStdoutPurity_DoctorJSON: same purity assertion for `doctor
// --output json`. Pins UX-03 for the diagnostic surface — the existing
// doctor body writes everything to a.Out, so this test gates the
// stdout/stderr split implemented in 03-08. Asserted in 03-08.
func TestStdoutPurity_DoctorJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestStdoutPurity_APIJSON: same purity assertion for `api GET /x
// --output json` with a mock 200 JSON response. Asserted in 03-08.
func TestStdoutPurity_APIJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestStdoutPurity_NoticeGoesToStderr: when the bundled-fallback notice
// fires (Phase 2 contracts.Resolve), it appears on stderr ONLY — stdout
// still passes json.Valid. Pins UX-03 — the Phase 2 notice already goes
// to stderr; this test prevents regression. Asserted in 03-08.
func TestStdoutPurity_NoticeGoesToStderr(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestStdoutPurity_NoMatchesEmitsEmptyJSONArray: `endpoints list --output
// json` with zero matches emits "[]\n" — NOT "(none)". The legacy
// stdout-pollution sites at endpoints_cmd.go:110 and :172 must be fixed
// to a.Err (or removed entirely under --output json). Pins
// RESEARCH.md Pitfall 1. Asserted in 03-08.
func TestStdoutPurity_NoMatchesEmitsEmptyJSONArray(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestStdoutPurity_DebugDoesNotPolluteStdout: run any read command with
// --debug --output json; stdout still passes json.Valid; debug lines
// appear on stderr starting with "DEBUG ". Pins the UX-05 + UX-03
// interaction. Asserted in 03-08.
func TestStdoutPurity_DebugDoesNotPolluteStdout(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}
