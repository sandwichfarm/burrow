package burrow

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	yamlv3 "gopkg.in/yaml.v3"
)

// newTestApp builds an App with bytes.Buffer for stdout/stderr and a
// temp config dir injected via the environment closure. Used by the
// output-format integration tests below. It does NOT seed any contract
// on disk — read commands fall back to the bundled contract from Phase 2.
func newTestApp(t *testing.T) (app *App, out, errBuf *bytes.Buffer, cfgDir string) {
	t.Helper()
	cfgDir = t.TempDir()
	out = &bytes.Buffer{}
	errBuf = &bytes.Buffer{}
	app = NewApp(BuildInfo{Version: "test"})
	app.Out = out
	app.Err = errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string {
		if k == "BURROW_CONFIG_DIR" {
			return cfgDir
		}
		return ""
	}
	app.GOOS = "linux"
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", "{}"), nil
	})}
	return app, out, errBuf, cfgDir
}

// TestEndpointsList_OutputJSON: `burrow endpoints list --output json` —
// stdout is valid JSON; exit code 0. Pins UX-02 for endpoints list.
func TestEndpointsList_OutputJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"endpoints", "list", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
	// Ensure we got an array (bundled contract has >=80 endpoints).
	var arr []map[string]any
	if err := json.Unmarshal(out.Bytes(), &arr); err != nil {
		t.Fatalf("expected JSON array, got: %v\n%s", err, out.String())
	}
	if len(arr) < 80 {
		t.Errorf("expected >=80 endpoints from bundled contract, got %d", len(arr))
	}
}

// TestEndpointsList_OutputYAML: `burrow endpoints list --output yaml` —
// stdout parses via gopkg.in/yaml.v3 to []map[string]any.
func TestEndpointsList_OutputYAML(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"endpoints", "list", "--output", "yaml"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	var parsed any
	if err := yamlv3.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("yaml parse failed: %v\n%s", err, out.String())
	}
}

// TestEndpointsList_OutputTable: `burrow endpoints list --output table`
// emits human-readable rows. The default (no flag) is table, but the
// explicit flag must also work and produce non-empty output.
func TestEndpointsList_OutputTable(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"endpoints", "list", "--output", "table"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	// Header + data lines.
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) < 80 {
		t.Errorf("expected >=80 table lines, got %d", len(lines))
	}
	// Header row should mention METHOD.
	if !strings.Contains(lines[0], "METHOD") {
		t.Errorf("expected first line to contain METHOD header, got: %q", lines[0])
	}
}

// TestEndpointsList_OutputTSV: `burrow endpoints list --output tsv` —
// stdout splits on \t into uniform columns per row.
func TestEndpointsList_OutputTSV(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"endpoints", "list", "--output", "tsv"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) < 80 {
		t.Errorf("expected >=80 TSV lines, got %d", len(lines))
	}
	headerCols := strings.Count(lines[0], "\t") + 1
	if headerCols < 2 {
		t.Errorf("expected at least 2 tab-separated columns, header: %q", lines[0])
	}
}

// TestEndpointsResolve_OutputJSON: `burrow endpoints resolve GET
// /pullzone --output json` — stdout is a valid JSON array of matches.
func TestEndpointsResolve_OutputJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"endpoints", "resolve", "GET", "/pullzone", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
}

// TestContractsShow_OutputJSON: `burrow contracts show --output json` —
// stdout is a full Contract JSON document with version + endpoints.
func TestContractsShow_OutputJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"contracts", "show", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
	var c map[string]any
	if err := json.Unmarshal(out.Bytes(), &c); err != nil {
		t.Fatalf("expected JSON object, got: %v\n%s", err, out.String())
	}
	if _, ok := c["version"]; !ok {
		t.Errorf("expected 'version' field in JSON output: %s", out.String())
	}
}

// TestContractsValidate_OutputJSON: `burrow contracts validate --output
// json` — stdout is a JSON object {ok: bool, error: string, endpoints: int}.
func TestContractsValidate_OutputJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"contracts", "validate", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
	var r map[string]any
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("expected JSON object, got: %v\n%s", err, out.String())
	}
	if ok, has := r["ok"]; !has || ok != true {
		t.Errorf("expected ok=true: %s", out.String())
	}
}

// TestDoctor_OutputJSON: `burrow doctor --output json` — stdout is a
// valid JSON DoctorReport with the 5 top-level keys (credential,
// contract, connectivity, scope_counts, env_vars).
func TestDoctor_OutputJSON(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"doctor", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
	var r DoctorReport
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("expected DoctorReport JSON, got: %v\n%s", err, out.String())
	}
	// Every top-level key must be present (zero values are fine).
	var raw map[string]any
	_ = json.Unmarshal(out.Bytes(), &raw)
	for _, key := range []string{"credential", "contract", "connectivity", "scope_counts", "env_vars"} {
		if _, ok := raw[key]; !ok {
			t.Errorf("missing key %q in DoctorReport: %s", key, out.String())
		}
	}
}

// TestAPI_OutputJSON_Passthrough: `burrow api GET /pullzone --output
// json` — when the response IS JSON, stdout is valid JSON (parse-and-
// reformat per RESEARCH.md Q9 Option 3).
func TestAPI_OutputJSON_Passthrough(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir, "BUNNY_API_KEY": "k"}
	var out, errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", `{"ok":true,"id":42}`), nil
	})}
	code := app.Run(context.Background(), []string{"api", "GET", "/pullzone", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("expected JSON object, got: %v", err)
	}
	if resp["ok"] != true {
		t.Errorf("expected ok=true, got: %s", out.String())
	}
}

// TestAPI_OutputYAML: `burrow api GET /pullzone --output yaml` — when
// the response is JSON, stdout is a YAML reformat parseable via
// gopkg.in/yaml.v3.
func TestAPI_OutputYAML(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir, "BUNNY_API_KEY": "k"}
	var out, errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", `{"name":"zone"}`), nil
	})}
	code := app.Run(context.Background(), []string{"api", "GET", "/pullzone", "--output", "yaml"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	var parsed map[string]any
	if err := yamlv3.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("yaml parse failed: %v\n%s", err, out.String())
	}
	if parsed["name"] != "zone" {
		t.Errorf("expected name=zone, got: %v", parsed)
	}
}

// TestAPI_OutputTable_PolitelyErrors: `burrow api GET /x --output table`
// exits with a usage error (table not supported for api).
func TestAPI_OutputTable_PolitelyErrors(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir, "BUNNY_API_KEY": "k"}
	var out, errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", `{}`), nil
	})}
	code := app.Run(context.Background(), []string{"api", "GET", "/pullzone", "--output", "table"})
	if code == 0 {
		t.Fatalf("expected non-zero exit for --output table on api, got 0\nstdout: %s\nstderr: %s", out.String(), errBuf.String())
	}
	stderr := errBuf.String()
	if !strings.Contains(stderr, "table") || !strings.Contains(stderr, "json or yaml") {
		t.Errorf("expected stderr to mention table not supported and 'json or yaml', got: %s", stderr)
	}
}

// TestLegacyJSONFlag_StillWorks: `burrow endpoints list --json` (legacy)
// is treated as `--output json` synonym. Pins UX-02 backwards-compat
// with the existing --json flag.
func TestLegacyJSONFlag_StillWorks(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"endpoints", "list", "--json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON with legacy --json flag:\n%s", out.String())
	}
}

// TestNoOutputFlag_DefaultsToTable: `burrow endpoints list` (no flag)
// emits a human-readable table. Header line should mention METHOD.
func TestNoOutputFlag_DefaultsToTable(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"endpoints", "list"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	first := strings.SplitN(out.String(), "\n", 2)[0]
	if !strings.Contains(first, "METHOD") {
		t.Errorf("expected first line to contain METHOD header, got: %q", first)
	}
}

// TestEndpointsList_NoMatches_EmptyJSONArray: filter by a method that
// never appears in the bundled contract; --output json must emit
// "[]\n" (or any valid JSON array of length 0). The legacy "(none)"
// stdout pollution must NOT appear on stdout.
func TestEndpointsList_NoMatches_EmptyJSONArray(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"endpoints", "list", "--method", "BOGUS_METHOD", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("stdout is not valid JSON:\n%s", out.String())
	}
	var arr []any
	if err := json.Unmarshal(out.Bytes(), &arr); err != nil {
		t.Fatalf("expected JSON array, got: %v\n%s", err, out.String())
	}
	if len(arr) != 0 {
		t.Errorf("expected 0 matches, got %d", len(arr))
	}
	if strings.Contains(out.String(), "(none)") {
		t.Errorf("legacy '(none)' must not appear on stdout: %q", out.String())
	}
}

// TestContractsShow_DefaultPath_Bundled: `contracts show` (no flag) on a
// fresh install renders the human path with "(bundled)" — preserved
// exactly so legacy users see no behavior change.
func TestContractsShow_DefaultPath_Bundled(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"contracts", "show"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "path:") {
		t.Errorf("expected human 'path:' line, got: %q", out.String())
	}
}

// TestContractsValidate_HumanDefault: `contracts validate` (no flag)
// renders "OK (N endpoints)" — the existing human path is preserved.
func TestContractsValidate_HumanDefault(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"contracts", "validate"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "OK") {
		t.Errorf("expected 'OK' in output, got: %q", out.String())
	}
}

// TestDoctor_HumanDefault: `doctor` (no flag) preserves the existing
// human format (Phase 1 + Phase 2 layout).
func TestDoctor_HumanDefault(t *testing.T) {
	t.Parallel()
	app, out, errBuf, cfgDir := newTestApp(t)
	_ = cfgDir
	code := app.Run(context.Background(), []string{"doctor"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	for _, want := range []string{"OS:", "Config dir:", "Contract source:", "Connectivity:"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("expected %q in human doctor output, got: %s", want, out.String())
		}
	}
}

// TestContractsShow_OutputYAML: `contracts show --output yaml` produces
// YAML parseable into a map containing the "version" key.
func TestContractsShow_OutputYAML(t *testing.T) {
	t.Parallel()
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{"contracts", "show", "--output", "yaml"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	var m map[string]any
	if err := yamlv3.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("yaml parse failed: %v\n%s", err, out.String())
	}
	if _, ok := m["version"]; !ok {
		t.Errorf("expected version in yaml output: %v", m)
	}
}

// TestEndpointsList_OnDiskContract_OutputJSON exercises a non-bundled
// path: write a 2-endpoint contract and assert the JSON output has
// length 2.
func TestEndpointsList_OnDiskContract_OutputJSON(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	contractPath := filepath.Join(cfgDir, "contract.json")
	c := `{"version":1,"endpoints":[{"method":"GET","path":"/x"},{"method":"POST","path":"/y"}]}`
	if err := os.WriteFile(contractPath, []byte(c), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	var out, errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.Env = func(k string) string {
		if k == "BURROW_CONFIG_DIR" {
			return cfgDir
		}
		return ""
	}
	code := app.Run(context.Background(), []string{"endpoints", "list", "--output", "json"})
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errBuf.String())
	}
	var arr []map[string]any
	if err := json.Unmarshal(out.Bytes(), &arr); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out.String())
	}
	if len(arr) != 2 {
		t.Errorf("expected 2 endpoints, got %d: %s", len(arr), out.String())
	}
}
