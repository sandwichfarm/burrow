package burrow

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestConfig_SetThenShow(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
	}

	var out bytes.Buffer
	var errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.Env = func(k string) string { return env[k] }

	if code := app.Run(context.Background(), []string{"config", "set", "--base-url", "http://example.test"}); code != 0 {
		t.Fatalf("set failed: %d (stderr: %s)", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := app.Run(context.Background(), []string{"config", "show"}); code != 0 {
		t.Fatalf("show failed: %d (stderr: %s)", code, errBuf.String())
	}
	var cfg map[string]any
	if err := json.Unmarshal(out.Bytes(), &cfg); err != nil {
		t.Fatalf("invalid JSON: %v (%s)", err, out.String())
	}
	if cfg["base_url"] != "http://example.test" {
		t.Fatalf("unexpected base_url: %#v", cfg["base_url"])
	}
}
