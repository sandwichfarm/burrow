package burrow

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestContracts_InitThenValidate(t *testing.T) {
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

	if code := app.Run(context.Background(), []string{"contracts", "init"}); code != 0 {
		t.Fatalf("init failed: %d (stderr: %s)", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := app.Run(context.Background(), []string{"contracts", "validate"}); code != 0 {
		t.Fatalf("validate failed: %d (stderr: %s)", code, errBuf.String())
	}

	contractPath := filepath.Join(cfgDir, "contract.json")
	if _, err := os.Stat(contractPath); err != nil {
		t.Fatalf("expected contract file to exist at %s: %v", contractPath, err)
	}
}
