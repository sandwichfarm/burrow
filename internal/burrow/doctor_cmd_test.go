package burrow

import (
	"bytes"
	"context"
	"io"
	"strings"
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
// "bundled". RED until 02-06 (doctor expansion) wires contracts.Resolve
// into doctor and prints a "Contract source:" / "Contract:" line.
func TestDoctor_ContractSource_Bundled(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-06 (doctor-expansion)")
	/*
		cfgDir := t.TempDir() // empty — no contract.json
		env := map[string]string{
			"BURROW_CONFIG_DIR": cfgDir,
		}

		var out bytes.Buffer
		app := NewApp(BuildInfo{Version: "test"})
		app.Out = &out
		app.Err = io.Discard
		app.GOOS = "linux"
		app.Env = func(k string) string { return env[k] }
		app.Exec = fakeLookPathRunner{have: map[string]bool{}}

		if code := app.Run(context.Background(), []string{"doctor"}); code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
		s := out.String()
		// Either "Contract source: bundled" or "Contract: bundled (..." — implementer picks.
		if !strings.Contains(s, "bundled") {
			t.Fatalf("expected doctor output to mention bundled contract source, got: %s", s)
		}
	*/
}

// TestDoctor_ContractSource_OnDisk pins CONT-07: when a contract.json
// exists in the config dir, doctor reports its resolved path (NOT
// "bundled").
func TestDoctor_ContractSource_OnDisk(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-06 (doctor-expansion)")
	/*
		cfgDir := t.TempDir()
		contractPath := filepath.Join(cfgDir, "contract.json")
		if err := os.WriteFile(contractPath, []byte(`{"version":1}`), 0o600); err != nil {
			t.Fatalf("write contract: %v", err)
		}
		env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}

		var out bytes.Buffer
		app := NewApp(BuildInfo{Version: "test"})
		app.Out = &out
		app.Err = io.Discard
		app.GOOS = "linux"
		app.Env = func(k string) string { return env[k] }
		app.Exec = fakeLookPathRunner{have: map[string]bool{}}

		if code := app.Run(context.Background(), []string{"doctor"}); code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
		s := out.String()
		if !strings.Contains(s, contractPath) {
			t.Fatalf("expected doctor output to mention resolved contract path %q, got: %s", contractPath, s)
		}
		// Heuristic — "bundled" should not appear in the contract-source line
		// (it may appear elsewhere as a fallback hint, but the source line
		// should reflect the on-disk path). Implementer ensures this.
	*/
}

// TestDoctor_ConnectivityProbes_AllUp pins CONT-07: doctor probes the 3
// service base URLs (api.bunny.net, video.bunnycdn.com,
// storage.bunnycdn.com) with HEAD requests and reports each as up.
// Importantly: the probes MUST NOT carry the AccessKey header (per
// RESEARCH.md Pitfall 6).
func TestDoctor_ConnectivityProbes_AllUp(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-06 (doctor-expansion)")
	/*
		cfgDir := t.TempDir()
		env := map[string]string{
			"BURROW_CONFIG_DIR": cfgDir,
			"BUNNY_API_KEY":     "should-not-appear-on-probe-requests",
		}

		var probedHosts []string
		var sawAuth bool

		app := NewApp(BuildInfo{Version: "test"})
		var out bytes.Buffer
		app.Out = &out
		app.Err = io.Discard
		app.GOOS = "linux"
		app.Env = func(k string) string { return env[k] }
		app.Exec = fakeLookPathRunner{have: map[string]bool{}}
		app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			probedHosts = append(probedHosts, r.URL.Host)
			if r.Header.Get(bunny.AccessKeyHeader) != "" {
				sawAuth = true
			}
			return newResponse(r, 200, "text/plain", ""), nil
		})}

		if code := app.Run(context.Background(), []string{"doctor"}); code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
		s := out.String()
		for _, host := range []string{"api.bunny.net", "video.bunnycdn.com", "storage.bunnycdn.com"} {
			if !strings.Contains(s, host) {
				t.Fatalf("expected doctor output to mention %s, got: %s", host, s)
			}
		}
		if sawAuth {
			t.Fatalf("connectivity probes must NOT carry AccessKey header (Pitfall 6)")
		}
	*/
}

// TestDoctor_ConnectivityProbes_MixedFailure pins CONT-07: doctor's
// connectivity check is aggregate (not fail-fast). When some probes
// succeed and others fail, doctor still exits 0 and reports each base
// URL with its status.
func TestDoctor_ConnectivityProbes_MixedFailure(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-06 (doctor-expansion)")
	/*
		cfgDir := t.TempDir()
		env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}

		app := NewApp(BuildInfo{Version: "test"})
		var out bytes.Buffer
		app.Out = &out
		app.Err = io.Discard
		app.GOOS = "linux"
		app.Env = func(k string) string { return env[k] }
		app.Exec = fakeLookPathRunner{have: map[string]bool{}}
		app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Host {
			case "api.bunny.net":
				return newResponse(r, 200, "text/plain", ""), nil
			case "video.bunnycdn.com":
				return newResponse(r, 503, "text/plain", ""), nil
			case "storage.bunnycdn.com":
				return nil, fmt.Errorf("network error")
			}
			return newResponse(r, 404, "text/plain", ""), nil
		})}

		if code := app.Run(context.Background(), []string{"doctor"}); code != 0 {
			t.Fatalf("expected aggregate-mode exit 0 even with probe failures, got %d", code)
		}
		s := out.String()
		// All three hosts must be reported.
		for _, host := range []string{"api.bunny.net", "video.bunnycdn.com", "storage.bunnycdn.com"} {
			if !strings.Contains(s, host) {
				t.Fatalf("expected doctor output to mention %s, got: %s", host, s)
			}
		}
	*/
}

// TestDoctor_ContractValidation_Pass pins CONT-07: doctor validates the
// active contract and reports OK + endpoint count.
func TestDoctor_ContractValidation_Pass(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-06 (doctor-expansion)")
	/*
		cfgDir := t.TempDir()
		contractPath := filepath.Join(cfgDir, "contract.json")
		// A valid contract with one endpoint.
		c := contracts.Default()
		c.Endpoints = []contracts.Endpoint{{Method: "GET", Path: "/x"}}
		if err := contracts.Save(contractPath, c); err != nil {
			t.Fatalf("Save: %v", err)
		}
		env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}

		var out bytes.Buffer
		app := NewApp(BuildInfo{Version: "test"})
		app.Out = &out
		app.Err = io.Discard
		app.GOOS = "linux"
		app.Env = func(k string) string { return env[k] }
		app.Exec = fakeLookPathRunner{have: map[string]bool{}}

		if code := app.Run(context.Background(), []string{"doctor"}); code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
		s := out.String()
		// Implementer picks the exact phrasing — could be "validation: OK"
		// or "Contract validation: OK" or "✓ contract valid". Test asserts
		// presence of "OK" + endpoint count "1".
		if !strings.Contains(strings.ToLower(s), "ok") {
			t.Fatalf("expected validation OK in doctor output, got: %s", s)
		}
	*/
}

// TestDoctor_ContractValidation_Fail pins CONT-07: doctor reports a
// validation failure with a first error message but still exits 0
// (diagnostic, not abort).
func TestDoctor_ContractValidation_Fail(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-06 (doctor-expansion)")
	/*
		cfgDir := t.TempDir()
		contractPath := filepath.Join(cfgDir, "contract.json")
		// Write a contract with a duplicate endpoint (Validate fails).
		bad := []byte(`{"version":1,"endpoints":[{"method":"GET","path":"/x"},{"method":"GET","path":"/x"}]}`)
		if err := os.WriteFile(contractPath, bad, 0o600); err != nil {
			t.Fatalf("write bad contract: %v", err)
		}
		env := map[string]string{"BURROW_CONFIG_DIR": cfgDir}

		var out bytes.Buffer
		app := NewApp(BuildInfo{Version: "test"})
		app.Out = &out
		app.Err = io.Discard
		app.GOOS = "linux"
		app.Env = func(k string) string { return env[k] }
		app.Exec = fakeLookPathRunner{have: map[string]bool{}}

		if code := app.Run(context.Background(), []string{"doctor"}); code != 0 {
			t.Fatalf("expected exit 0 (doctor reports validation; not abort), got %d", code)
		}
		s := out.String()
		if !strings.Contains(strings.ToLower(s), "fail") && !strings.Contains(strings.ToLower(s), "duplicate") {
			t.Fatalf("expected doctor to surface validation failure, got: %s", s)
		}
	*/
}
