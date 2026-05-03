package burrow

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAuthLogin_FileStoreWarning verifies the plaintext-fallback warning
// (STAB-05). When SelectStoreWithDiagnostics auto-falls-back to FileStore
// (e.g., linux with no native credential tools available), `auth login`
// must emit a "Warning:" line on stderr that includes the verbatim Reason
// from the Diagnostics record.
func TestAuthLogin_FileStoreWarning(t *testing.T) {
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
	app.In = strings.NewReader("")
	app.GOOS = "linux"
	app.Env = func(k string) string { return env[k] }
	// Empty fakeLookPathRunner — no native tools available, so
	// SelectStoreWithDiagnostics auto-falls-back to FileStore with
	// AutoFellBackToFile=true.
	app.Exec = fakeLookPathRunner{have: map[string]bool{}}

	code := app.Run(context.Background(), []string{"auth", "login", "--key", "test-api-key-XX"})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s)", code, errBuf.String())
	}

	// Stdout should announce successful storage.
	if !strings.Contains(out.String(), "Stored API key in file") {
		t.Fatalf("expected stdout to confirm 'Stored API key in file', got: %s", out.String())
	}

	// Stderr must contain "Warning" and "file credential storage" (per the
	// godoc-stub from 01-00) and the verbatim Reason from Diagnostics.
	stderr := errBuf.String()
	if !strings.Contains(stderr, "Warning") {
		t.Fatalf("expected stderr to contain 'Warning', got: %s", stderr)
	}
	if !strings.Contains(stderr, "file credential storage") {
		t.Fatalf("expected stderr to contain 'file credential storage', got: %s", stderr)
	}
	// Reason verbatim (from internal/credentials/select.go).
	if !strings.Contains(stderr, "no native credential store available on linux") {
		t.Fatalf("expected stderr to include Diagnostics.Reason verbatim, got: %s", stderr)
	}
	if !strings.Contains(stderr, "secret-tool, keyring, or pass") {
		t.Fatalf("expected stderr to include remediation hint, got: %s", stderr)
	}

	// Sanity check: credentials file actually got written.
	credPath := filepath.Join(cfgDir, "credentials.json")
	if _, err := os.ReadFile(credPath); err != nil {
		t.Fatalf("expected credentials file at %s to be written: %v", credPath, err)
	}
}
