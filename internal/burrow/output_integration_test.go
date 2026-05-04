package burrow

import "testing"

// TestEndpointsList_OutputJSON: `burrow endpoints list --output json` —
// stdout is valid JSON; stderr is empty; exit code 0. Pins UX-02 for
// endpoints list. Asserted in 03-08.
func TestEndpointsList_OutputJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestEndpointsList_OutputYAML: `burrow endpoints list --output yaml` —
// stdout parses via gopkg.in/yaml.v3 to []map[string]any. Asserted in
// 03-08.
func TestEndpointsList_OutputYAML(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestEndpointsList_OutputTable: `burrow endpoints list --output table` —
// stdout has at least one tab-or-space-separated header line and one
// data line. Pins UX-02 for the human default. Asserted in 03-08.
func TestEndpointsList_OutputTable(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestEndpointsList_OutputTSV: `burrow endpoints list --output tsv` —
// stdout splits on \t into uniform columns per row. Asserted in 03-08.
func TestEndpointsList_OutputTSV(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestEndpointsResolve_OutputJSON: `burrow endpoints resolve GET
// /pullzone --output json` — stdout is a valid JSON array of matches.
// Asserted in 03-08.
func TestEndpointsResolve_OutputJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestContractsShow_OutputJSON: `burrow contracts show --output json` —
// stdout is a full Contract JSON document. Asserted in 03-08.
func TestContractsShow_OutputJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestContractsValidate_OutputJSON: `burrow contracts validate --output
// json` — stdout is a JSON object {ok: bool, error: string}. Asserted in
// 03-08.
func TestContractsValidate_OutputJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestDoctor_OutputJSON: `burrow doctor --output json` — stdout is a
// valid JSON DoctorReport with all 5 top-level keys (credential,
// contract, connectivity, scope_counts, env_vars). Asserted in 03-08.
func TestDoctor_OutputJSON(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
	var _ DoctorReport
}

// TestAPI_OutputJSON_Passthrough: `burrow api GET /pullzone --output
// json` — when the response IS JSON, stdout is valid JSON (parse-and-
// reformat per RESEARCH.md Q9 Option 3). Asserted in 03-08.
func TestAPI_OutputJSON_Passthrough(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestAPI_OutputYAML: `burrow api GET /pullzone --output yaml` — when
// the response is JSON, stdout is a YAML reformat parseable via
// gopkg.in/yaml.v3. Asserted in 03-08.
func TestAPI_OutputYAML(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestAPI_OutputTable_PolitelyErrors: `burrow api GET /x --output table`
// exits with a usage error "table not supported for api; use json or
// yaml". Pins RESEARCH.md Q9 — table/tsv require structural knowledge
// the api command doesn't have. Asserted in 03-08.
func TestAPI_OutputTable_PolitelyErrors(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestLegacyJSONFlag_StillWorks: `burrow endpoints list --json` (legacy)
// is treated as `--output json` synonym. Pins UX-02 backwards-compat
// with the existing --json flag. Asserted in 03-08.
func TestLegacyJSONFlag_StillWorks(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}

// TestNoOutputFlag_DefaultsToTable: `burrow endpoints list` (no flag)
// emits the human table by default — preserves backwards compatibility
// for users who don't yet use --output. Asserted in 03-08.
func TestNoOutputFlag_DefaultsToTable(t *testing.T) {
	t.Skip("PLAN_3-08: implementation pending")
	t.Parallel()
}
