package burrow

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sandwich/burrow/internal/contracts"
)

func TestContracts_ImportOpenAPI_File(t *testing.T) {
	t.Parallel()

	cfgDir := t.TempDir()
	openapiPath := filepath.Join(cfgDir, "openapi.json")
	if err := os.WriteFile(openapiPath, []byte(`{
  "openapi": "3.0.0",
  "paths": {
    "/x": { "get": { "operationId": "getX" } }
  }
}`), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
	}

	var out bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &out
	app.Env = func(k string) string { return env[k] }

	if code := app.Run(context.Background(), []string{"contracts", "import-openapi", "--file", openapiPath}); code != 0 {
		t.Fatalf("import failed: %d (out: %s)", code, out.String())
	}

	c, err := contracts.Load(filepath.Join(cfgDir, "contract.json"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := contracts.Validate(c); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	found := false
	for _, e := range c.Endpoints {
		if e.Method == "GET" && e.Path == "/x" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected endpoint GET /x, got %#v", c.Endpoints)
	}
}

