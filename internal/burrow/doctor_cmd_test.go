package burrow

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

type fakeLookPathRunner struct {
	have map[string]bool
}

func (f fakeLookPathRunner) LookPath(file string) (string, error) {
	if f.have[file] {
		return "/bin/" + file, nil
	}
	return "", io.EOF
}

func (f fakeLookPathRunner) Run(ctx context.Context, name string, args []string, stdin io.Reader) ([]byte, []byte, error) {
	_ = ctx
	_ = name
	_ = args
	_ = stdin
	return nil, nil, io.EOF
}

func TestDoctor_PrintsEnvAndTools(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	env := map[string]string{
		"BURROW_CONFIG_DIR":       cfgDir,
		"BURROW_CREDENTIAL_STORE": "file",
		"BUNNY_API_KEY":           "k",
	}

	var out bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = io.Discard
	app.GOOS = "testos"
	app.Env = func(k string) string { return env[k] }
	app.Exec = fakeLookPathRunner{have: map[string]bool{"stty": true}}

	code := app.Run(context.Background(), []string{"doctor"})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !bytes.Contains(out.Bytes(), []byte("API key: set")) {
		t.Fatalf("expected API key to be detected from env, got: %s", out.String())
	}
	if !bytes.Contains(out.Bytes(), []byte("Tools:")) {
		t.Fatalf("expected tools section, got: %s", out.String())
	}
}

// TestDoctor_FileStoreFlag pins the STAB-05 contract: doctor reports the
// file credential store as a security concern and provides a remediation
// hint pointing at OS-native stores. Wave 2 (07-auth-doctor-warnings)
// implements the doctor output the assertions look for.
func TestDoctor_FileStoreFlag(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	env := map[string]string{
		"BURROW_CONFIG_DIR":       cfgDir,
		"BURROW_CREDENTIAL_STORE": "file",
	}

	var out bytes.Buffer
	var errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.GOOS = "linux"
	app.Env = func(k string) string { return env[k] }
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}

	code := app.Run(context.Background(), []string{"doctor"})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s)", code, errBuf.String())
	}

	combined := out.String() + errBuf.String()
	if !strings.Contains(combined, "Credential store: file") {
		t.Fatalf("doctor output missing 'Credential store: file': %s", combined)
	}
	if !strings.Contains(strings.ToLower(combined), "warning") && !strings.Contains(strings.ToLower(combined), "security") {
		t.Fatalf("doctor output missing security warning for file store: %s", combined)
	}
	if !strings.Contains(combined, "secret-tool") {
		t.Fatalf("doctor output missing 'secret-tool' remediation hint: %s", combined)
	}
}

// TestDoctor_CINotice pins the STAB-06 contract: when CI=true, doctor
// surfaces a CI-mode notice and recommends BUNNY_API_KEY for auth. Wave 2
// (07-auth-doctor-warnings) implements the notice text.
func TestDoctor_CINotice(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
		"CI":                "true",
	}

	var out bytes.Buffer
	var errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.GOOS = "darwin"
	app.Env = func(k string) string { return env[k] }
	app.Exec = fakeLookPathRunner{have: map[string]bool{"security": true}}

	code := app.Run(context.Background(), []string{"doctor"})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s)", code, errBuf.String())
	}

	combined := out.String() + errBuf.String()
	if !strings.Contains(combined, "CI") {
		t.Fatalf("doctor CI-mode output missing 'CI' notice: %s", combined)
	}
	if !strings.Contains(combined, "BUNNY_API_KEY") {
		t.Fatalf("doctor CI-mode output missing BUNNY_API_KEY recommendation: %s", combined)
	}
}

// TestDoctor_ContractSource_Bundled pins CONT-07: when no on-disk
// contract exists, doctor reports the active contract source as
// "bundled".
func TestDoctor_ContractSource_Bundled(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir() // empty — no contract.json
	var stdout, stderr bytes.Buffer
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &stdout
	app.Err = &stderr
	app.Env = func(k string) string { return env[k] }
	app.GOOS = "linux"
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		return newResponse(req, 200, "", ""), nil
	})}

	rc := app.Run(context.Background(), []string{"doctor"})
	if rc != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", rc, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Contract source: bundled") {
		t.Fatalf("expected stdout to contain 'Contract source: bundled'; got %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "Contract endpoints:") {
		t.Fatalf("expected stdout to contain 'Contract endpoints:'; got %q", stdout.String())
	}
}

// TestDoctor_ContractSource_OnDisk pins CONT-07: when a contract.json
// exists in the config dir, doctor reports its resolved path (NOT
// "bundled").
func TestDoctor_ContractSource_OnDisk(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	contractPath := filepath.Join(cfgDir, "contract.json")
	b, err := os.ReadFile("../contracts/testdata/test_contract.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if err := os.WriteFile(contractPath, b, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	var stdout bytes.Buffer
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &stdout
	app.Err = io.Discard
	app.Env = func(k string) string { return env[k] }
	app.GOOS = "linux"
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		return newResponse(req, 200, "", ""), nil
	})}

	rc := app.Run(context.Background(), []string{"doctor"})
	if rc != 0 {
		t.Fatalf("expected exit 0, got %d", rc)
	}
	out := stdout.String()
	if !strings.Contains(out, "Contract source:") || !strings.Contains(out, contractPath) {
		t.Fatalf("expected stdout to contain 'Contract source:' line with path %q; got %q", contractPath, out)
	}
	if strings.Contains(out, "Contract source: bundled") {
		t.Fatalf("expected Contract source NOT to be 'bundled' when on-disk file exists; got %q", out)
	}
}

// TestDoctor_ConnectivityProbes_AllUp pins CONT-07: doctor probes the 3
// service base URLs (api.bunny.net, video.bunnycdn.com,
// storage.bunnycdn.com) with HEAD requests and reports each as up.
// Importantly: the probes MUST NOT carry the AccessKey header (per
// RESEARCH.md Pitfall 6).
func TestDoctor_ConnectivityProbes_AllUp(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	var stdout bytes.Buffer
	var seenAuth atomic.Bool
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &stdout
	app.Err = io.Discard
	app.Env = func(k string) string { return env[k] }
	app.GOOS = "linux"
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("AccessKey") != "" || req.Header.Get("Authorization") != "" {
			seenAuth.Store(true)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
	})}

	rc := app.Run(context.Background(), []string{"doctor"})
	if rc != 0 {
		t.Fatalf("expected exit 0, got %d", rc)
	}
	out := stdout.String()
	if !strings.Contains(out, "Connectivity:") {
		t.Fatalf("expected 'Connectivity:' header in stdout; got %q", out)
	}
	for _, host := range []string{"https://api.bunny.net", "https://video.bunnycdn.com", "https://storage.bunnycdn.com"} {
		if !strings.Contains(out, host) {
			t.Fatalf("expected probe line for %s; got %q", host, out)
		}
	}
	// Count ✓ marks under Connectivity — should be 3 (one per default base URL).
	connSection := out
	if i := strings.Index(connSection, "Connectivity:"); i >= 0 {
		connSection = connSection[i:]
	}
	if strings.Count(connSection, "✓") < 3 {
		t.Fatalf("expected 3 ✓ marks under Connectivity; got %q", connSection)
	}
	if seenAuth.Load() {
		t.Fatal("expected NO AccessKey or Authorization header on any probe (RESEARCH.md Pitfall 6)")
	}
}

// TestDoctor_ConnectivityProbes_MixedFailure pins CONT-07: doctor's
// connectivity check is aggregate (not fail-fast). When some probes
// succeed and others fail, doctor still exits 0 and reports each base
// URL with its status.
func TestDoctor_ConnectivityProbes_MixedFailure(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	var stdout bytes.Buffer
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &stdout
	app.Err = io.Discard
	app.Env = func(k string) string { return env[k] }
	app.GOOS = "linux"
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Host {
		case "api.bunny.net":
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		case "video.bunnycdn.com":
			return &http.Response{StatusCode: 503, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		case "storage.bunnycdn.com":
			return nil, errors.New("simulated network error")
		default:
			return &http.Response{StatusCode: 404, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		}
	})}

	rc := app.Run(context.Background(), []string{"doctor"})
	if rc != 0 {
		t.Fatalf("expected exit 0 (aggregate report mode); got %d", rc)
	}
	out := stdout.String()
	if !strings.Contains(out, "Connectivity:") {
		t.Fatalf("expected 'Connectivity:' section; got %q", out)
	}
	connIdx := strings.Index(out, "Connectivity:")
	if strings.Count(out[connIdx:], "✗") < 2 {
		t.Fatalf("expected 2 ✗ marks (video 503 + storage err); got %q", out)
	}
	// Sanity: all three hosts must be reported.
	for _, host := range []string{"api.bunny.net", "video.bunnycdn.com", "storage.bunnycdn.com"} {
		if !strings.Contains(out, host) {
			t.Fatalf("expected doctor output to mention %s; got %q", host, out)
		}
	}
}

// TestDoctor_ContractValidation_Pass pins CONT-07: doctor validates the
// active contract and reports OK + endpoint count.
func TestDoctor_ContractValidation_Pass(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	contractPath := filepath.Join(cfgDir, "contract.json")
	b, err := os.ReadFile("../contracts/testdata/test_contract.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if err := os.WriteFile(contractPath, b, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	var stdout bytes.Buffer
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &stdout
	app.Err = io.Discard
	app.Env = func(k string) string { return env[k] }
	app.GOOS = "linux"
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		return newResponse(req, 200, "", ""), nil
	})}

	rc := app.Run(context.Background(), []string{"doctor"})
	if rc != 0 {
		t.Fatalf("expected exit 0, got %d", rc)
	}
	if !strings.Contains(stdout.String(), "Contract validation: OK") {
		t.Fatalf("expected 'Contract validation: OK'; got %q", stdout.String())
	}
}

// TestDoctor_ContractValidation_Fail pins CONT-07: doctor reports a
// validation failure with a first error message but still exits 0
// (diagnostic, not abort).
func TestDoctor_ContractValidation_Fail(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	contractPath := filepath.Join(cfgDir, "contract.json")
	// Write an invalid contract: duplicate endpoints.
	invalid := `{"version":1,"endpoints":[
            {"method":"GET","path":"/x"},
            {"method":"GET","path":"/x"}
        ]}`
	if err := os.WriteFile(contractPath, []byte(invalid), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	var stdout bytes.Buffer
	env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &stdout
	app.Err = io.Discard
	app.Env = func(k string) string { return env[k] }
	app.GOOS = "linux"
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		return newResponse(req, 200, "", ""), nil
	})}

	rc := app.Run(context.Background(), []string{"doctor"})
	if rc != 0 {
		t.Fatalf("expected exit 0 even on validation failure; got %d", rc)
	}
	if !strings.Contains(stdout.String(), "Contract validation: FAIL") {
		t.Fatalf("expected 'Contract validation: FAIL'; got %q", stdout.String())
	}
}
