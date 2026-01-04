package burrow

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestApp_APICallsIncludeAccessKeyHeader(t *testing.T) {
	t.Parallel()

	var gotAccessKey string
	baseURL := "https://example.test"

	cfgDir := t.TempDir()
	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
		"BUNNY_API_KEY":     "k",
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
			gotAccessKey = r.Header.Get("AccessKey")
			if r.Method != http.MethodGet {
				return newResponse(r, 405, "text/plain", "method not allowed"), nil
			}
			if r.URL.String() != baseURL+"/test" {
				return newResponse(r, 404, "text/plain", "not found"), nil
			}
			return newResponse(r, 200, "application/json", `{"ok":true}`), nil
		}),
	}

	code := app.Run(context.Background(), []string{"api", "GET", "/test", "--base-url", baseURL, "--pretty"})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s)", code, errBuf.String())
	}
	if gotAccessKey != "k" {
		t.Fatalf("expected AccessKey header to be set, got %q", gotAccessKey)
	}
	if !strings.Contains(out.String(), `"ok": true`) {
		t.Fatalf("unexpected output: %s", out.String())
	}
}
