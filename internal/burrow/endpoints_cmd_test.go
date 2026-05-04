package burrow

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sandwich/burrow/internal/contracts"
)

func TestEndpointMatches(t *testing.T) {
	t.Parallel()

	if !endpointMatches("/pullzone/{id}", "/pullzone/123") {
		t.Fatalf("expected {id} template to match")
	}
	if !endpointMatches("/storagezone/:id/files", "/storagezone/abc/files") {
		t.Fatalf("expected :id template to match")
	}
	if endpointMatches("/a/{id}", "/a") {
		t.Fatalf("expected segment count mismatch to fail")
	}
}

func TestStripQuery(t *testing.T) {
	t.Parallel()

	if got := stripQuery("/x?a=b"); got != "/x" {
		t.Fatalf("unexpected stripQuery: %q", got)
	}
	if got := stripQuery("https://example.test/x?a=b"); got != "/x" {
		t.Fatalf("unexpected stripQuery(url): %q", got)
	}
}

func TestEndpointsResolveCommand(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	contractPath := filepath.Join(dir, "contract.json")

	c := contracts.Default()
	c.Endpoints = []contracts.Endpoint{
		{Method: "GET", Path: "/pullzone/{id}", DocsURL: "https://docs.example.test"},
	}
	if err := contracts.Save(contractPath, c); err != nil {
		t.Fatalf("Save: %v", err)
	}

	var out bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = io.Discard
	app.Env = func(k string) string {
		switch k {
		case "BURROW_CONFIG_DIR":
			return dir
		case "BURROW_CONTRACT_PATH":
			return contractPath
		default:
			return ""
		}
	}

	code := app.Run(context.Background(), []string{"endpoints", "resolve", "GET", "/pullzone/123"})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (out: %s)", code, out.String())
	}
	if !strings.Contains(out.String(), "/pullzone/{id}") {
		t.Fatalf("unexpected output: %s", out.String())
	}
}

func TestEndpointsCall_SubstitutesParamsAndQuery(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotQuery string
	baseURL := "https://example.test"

	cfgDir := t.TempDir()
	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
	}

	var out bytes.Buffer
	var errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			gotPath = r.URL.Path
			gotQuery = r.URL.RawQuery
			return newResponse(r, 200, "application/json", `{"ok":true}`), nil
		}),
	}

	code := app.Run(context.Background(), []string{
		"endpoints", "call", "GET", "/x/{id}",
		"--param", "id=123",
		"--query", "q=y",
		"--no-auth",
		"--base-url", baseURL,
		"--pretty",
	})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s)", code, errBuf.String())
	}
	if gotPath != "/x/123" {
		t.Fatalf("unexpected path: %q", gotPath)
	}
	if gotQuery != "q=y" {
		t.Fatalf("unexpected query: %q", gotQuery)
	}
	if !strings.Contains(out.String(), `"ok": true`) {
		t.Fatalf("unexpected output: %s", out.String())
	}
}

func TestEndpointsCall_InfersBaseURLFromContract(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	contractPath := filepath.Join(cfgDir, "contract.json")
	c := contracts.Default()
	c.Endpoints = []contracts.Endpoint{
		{Method: "GET", Path: "/x/{id}", BaseURL: "https://video.example.test"},
	}
	if err := contracts.Save(contractPath, c); err != nil {
		t.Fatalf("Save: %v", err)
	}

	env := map[string]string{
		"BURROW_CONFIG_DIR":    cfgDir,
		"BURROW_CONTRACT_PATH": contractPath,
	}

	var gotHost string

	app := NewApp(BuildInfo{Version: "test"})
	app.Out = io.Discard
	app.Err = io.Discard
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			gotHost = r.URL.Host
			return newResponse(r, 200, "application/json", `{"ok":true}`), nil
		}),
	}

	code := app.Run(context.Background(), []string{
		"endpoints", "call", "GET", "/x/{id}",
		"--param", "id=123",
		"--no-auth",
	})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if gotHost != "video.example.test" {
		t.Fatalf("expected host video.example.test, got %q", gotHost)
	}
}

// TestEndpointsCall_ScopeMismatch_Warns pins CONT-05: when an endpoint's
// key_scope doesn't match the resolved credential's inferred scope (here:
// account from BUNNY_API_KEY against a storage-scoped endpoint), the
// caller emits a verbatim warning to stderr but still dispatches the
// request. RED until 02-04 (key-scope-mismatch) lands the warning logic
// + --ignore-scope flag.
func TestEndpointsCall_ScopeMismatch_Warns(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	// Use the testdata fixture so the contract has a storage-scoped endpoint.
	fixture, err := os.ReadFile("../contracts/testdata/test_contract.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	contractPath := filepath.Join(cfgDir, "contract.json")
	if err := os.WriteFile(contractPath, fixture, 0o600); err != nil {
		t.Fatalf("write contract: %v", err)
	}
	env := map[string]string{
		"BURROW_CONFIG_DIR":    cfgDir,
		"BURROW_CONTRACT_PATH": contractPath,
		"BUNNY_API_KEY":        "account-key",
	}

	var out, errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", `{"ok":true}`), nil
	})}

	code := app.Run(context.Background(), []string{
		"endpoints", "call", "GET", "/{storageZoneName}/",
		"--param", "storageZoneName=test",
	})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, errBuf.String())
	}
	stderr := errBuf.String()
	if !strings.Contains(stderr, "Warning: this endpoint requires a") {
		t.Fatalf("expected scope-mismatch warning, got: %s", stderr)
	}
	if !strings.Contains(stderr, "storage") {
		t.Fatalf("expected warning to mention 'storage' scope, got: %s", stderr)
	}
	if !strings.Contains(stderr, "--ignore-scope to suppress this warning") {
		t.Fatalf("expected warning to mention --ignore-scope, got: %s", stderr)
	}
}

// TestEndpointsCall_IgnoreScope_Suppresses pins CONT-05: --ignore-scope
// flag suppresses the scope-mismatch warning. Request still dispatched.
func TestEndpointsCall_IgnoreScope_Suppresses(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	fixture, err := os.ReadFile("../contracts/testdata/test_contract.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	contractPath := filepath.Join(cfgDir, "contract.json")
	if err := os.WriteFile(contractPath, fixture, 0o600); err != nil {
		t.Fatalf("write contract: %v", err)
	}
	env := map[string]string{
		"BURROW_CONFIG_DIR":    cfgDir,
		"BURROW_CONTRACT_PATH": contractPath,
		"BUNNY_API_KEY":        "account-key",
	}

	var errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = io.Discard
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", `{}`), nil
	})}

	code := app.Run(context.Background(), []string{
		"endpoints", "call", "GET", "/{storageZoneName}/",
		"--param", "storageZoneName=test",
		"--ignore-scope",
	})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if strings.Contains(errBuf.String(), "Warning: this endpoint requires") {
		t.Fatalf("expected NO scope warning with --ignore-scope, got: %s", errBuf.String())
	}
}

// TestEndpointsCall_EmptyScope_NoWarn pins CONT-05: an endpoint with no
// key_scope (e.g., user-defined entries) does not trigger a warning.
func TestEndpointsCall_EmptyScope_NoWarn(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	fixture, err := os.ReadFile("../contracts/testdata/test_contract.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	contractPath := filepath.Join(cfgDir, "contract.json")
	if err := os.WriteFile(contractPath, fixture, 0o600); err != nil {
		t.Fatalf("write contract: %v", err)
	}
	env := map[string]string{
		"BURROW_CONFIG_DIR":    cfgDir,
		"BURROW_CONTRACT_PATH": contractPath,
		"BUNNY_API_KEY":        "account-key",
	}

	var errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = io.Discard
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", `{}`), nil
	})}

	// /custom/local/path is the user_defined entry with empty key_scope.
	code := app.Run(context.Background(), []string{
		"endpoints", "call", "POST", "/custom/local/path",
	})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, errBuf.String())
	}
	if strings.Contains(errBuf.String(), "Warning: this endpoint requires") {
		t.Fatalf("expected NO warning for empty-scope endpoint, got: %s", errBuf.String())
	}
}

// TestEndpointsCall_NoAuth_NoWarn pins CONT-05: --no-auth bypasses the
// scope check entirely (no credential is being sent, so scope is
// irrelevant).
func TestEndpointsCall_NoAuth_NoWarn(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	fixture, err := os.ReadFile("../contracts/testdata/test_contract.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	contractPath := filepath.Join(cfgDir, "contract.json")
	if err := os.WriteFile(contractPath, fixture, 0o600); err != nil {
		t.Fatalf("write contract: %v", err)
	}
	env := map[string]string{
		"BURROW_CONFIG_DIR":    cfgDir,
		"BURROW_CONTRACT_PATH": contractPath,
		"BUNNY_API_KEY":        "account-key",
	}

	var errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = io.Discard
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", `{}`), nil
	})}

	code := app.Run(context.Background(), []string{
		"endpoints", "call", "GET", "/{storageZoneName}/",
		"--param", "storageZoneName=test",
		"--no-auth",
	})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, errBuf.String())
	}
	if strings.Contains(errBuf.String(), "Warning: this endpoint requires") {
		t.Fatalf("expected NO warning with --no-auth, got: %s", errBuf.String())
	}
}

// TestEndpointsCall_PerServiceEnv_StreamRoutes pins CONT-06: setting
// BURROW_STREAM_BASE_URL routes a stream-scoped endpoint to that host
// (not api.bunny.net, not the default video.bunnycdn.com).
func TestEndpointsCall_PerServiceEnv_StreamRoutes(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	fixture, err := os.ReadFile("../contracts/testdata/test_contract.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	contractPath := filepath.Join(cfgDir, "contract.json")
	if err := os.WriteFile(contractPath, fixture, 0o600); err != nil {
		t.Fatalf("write contract: %v", err)
	}
	env := map[string]string{
		"BURROW_CONFIG_DIR":      cfgDir,
		"BURROW_CONTRACT_PATH":   contractPath,
		"BURROW_STREAM_BASE_URL": "https://video-test.example.com",
	}

	var gotHost string
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = io.Discard
	app.Err = io.Discard
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		gotHost = r.URL.Host
		return newResponse(r, 200, "application/json", `{}`), nil
	})}

	code := app.Run(context.Background(), []string{
		"endpoints", "call", "GET", "/library/{libraryId}/videos",
		"--param", "libraryId=42",
		"--no-auth",
	})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if gotHost != "video-test.example.com" {
		t.Fatalf("expected host video-test.example.com, got %q", gotHost)
	}
}

// TestEndpointsCall_PerServiceEnv_StorageRoutes pins CONT-06: same as
// above for the storage service.
func TestEndpointsCall_PerServiceEnv_StorageRoutes(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	fixture, err := os.ReadFile("../contracts/testdata/test_contract.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	contractPath := filepath.Join(cfgDir, "contract.json")
	if err := os.WriteFile(contractPath, fixture, 0o600); err != nil {
		t.Fatalf("write contract: %v", err)
	}
	env := map[string]string{
		"BURROW_CONFIG_DIR":       cfgDir,
		"BURROW_CONTRACT_PATH":    contractPath,
		"BURROW_STORAGE_BASE_URL": "https://storage-test.example.com",
	}

	var gotHost string
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = io.Discard
	app.Err = io.Discard
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		gotHost = r.URL.Host
		return newResponse(r, 200, "application/json", `{}`), nil
	})}

	code := app.Run(context.Background(), []string{
		"endpoints", "call", "GET", "/{storageZoneName}/",
		"--param", "storageZoneName=test",
		"--no-auth",
	})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if gotHost != "storage-test.example.com" {
		t.Fatalf("expected host storage-test.example.com, got %q", gotHost)
	}
}

// TestEndpointsList_FreshInstall_UsesBundled pins the gap-closure for
// CONT-01 + CONT-03: with no on-disk contract and no --path flag,
// `burrow endpoints list` must fall back to the bundled contract and
// print >=80 endpoints (the bundled contract has 202; 80 is the floor
// per CONT-01 spec).
//
// Pre-02-07: contracts.Load(listPath) on a missing path returned
// (Default(), nil), so list printed "(none)". This test pins the
// post-fix Resolve-based wiring so the bundled fallback is exercised.
func TestEndpointsList_FreshInstall_UsesBundled(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir() // empty — no contract.json
	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
		// explicitly no BURROW_CONTRACT_PATH; default flag is empty
	}

	var stdout, stderr bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &stdout
	app.Err = &stderr
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }

	code := app.Run(context.Background(), []string{"endpoints", "list"})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}

	// Each non-empty line is one endpoint (METHOD\tPATH\tDOCS).
	lines := strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n")
	nonEmpty := 0
	for _, l := range lines {
		if strings.TrimSpace(l) != "" && l != "(none)" {
			nonEmpty++
		}
	}
	if nonEmpty < 80 {
		sample := stdout.String()
		if len(sample) > 400 {
			sample = sample[:400]
		}
		t.Fatalf("expected >=80 endpoint lines from bundled contract, got %d (stdout sample: %q)", nonEmpty, sample)
	}
	// Note: the bundled-fallback stderr notice is gated by a package-level
	// sync.Once shared across read commands. In a parallel test process,
	// another test may consume the notice first — so we intentionally do
	// NOT assert on its presence here. The >=80 endpoints assertion alone
	// proves bundled fallback was reached (Default() has 0 endpoints).
}

// TestEndpointsCall_FreshInstall_StorageScopeWarns pins the gap-closure
// for CONT-05: with no on-disk contract, `endpoints call` against a
// bundled storage-scoped endpoint must still emit the scope-mismatch
// warning to stderr before dispatching. Pre-02-07, the empty Default()
// contract produced matchedEndpoint=nil so the warning never fired.
//
// Uses GET /{storageZoneName}/{path}/ — a list-files endpoint annotated
// with key_scope=storage in the bundled contract.
func TestEndpointsCall_FreshInstall_StorageScopeWarns(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir() // empty — no contract.json
	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
		"BUNNY_API_KEY":     "account-key",
		// no BURROW_CONTRACT_PATH
	}

	var out, errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.In = strings.NewReader("")
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", `{"ok":true}`), nil
	})}

	code := app.Run(context.Background(), []string{
		"endpoints", "call", "GET", "/{storageZoneName}/{path}/",
		"--param", "storageZoneName=test",
		"--param", "path=files",
	})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, errBuf.String())
	}
	stderr := errBuf.String()
	if !strings.Contains(stderr, "Warning: this endpoint requires a") {
		t.Fatalf("expected scope-mismatch warning, got: %s", stderr)
	}
	if !strings.Contains(stderr, "storage") {
		t.Fatalf("expected warning to mention 'storage' scope, got: %s", stderr)
	}
	if !strings.Contains(stderr, "--ignore-scope to suppress this warning") {
		t.Fatalf("expected warning to mention --ignore-scope, got: %s", stderr)
	}
}
