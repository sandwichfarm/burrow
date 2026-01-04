package burrow

import (
	"bytes"
	"context"
	"io"
	"net/http"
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
