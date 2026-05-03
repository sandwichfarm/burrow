package burrow

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sandwich/burrow/internal/credentials"
)

// TestAuthLogin_FileStoreWarning verifies the plaintext-fallback warning
// (STAB-05). The warning already exists at commands.go:65-67; this test
// pins it so refactors can't silently drop it. Wave 2 (07-auth-doctor-warnings)
// wires the SelectStoreWithDiagnostics path through commands.go and replaces
// this scaffolding with the full assertion.
func TestAuthLogin_FileStoreWarning(t *testing.T) {
	t.Parallel()

	// Construct an App with stderr buffer and FileStore wiring (canonical
	// pattern: see api_cmd_test.go for App + appDeps construction). When
	// Wave 2 wires this up, the body should:
	//   tmpDir := t.TempDir()
	//   credPath := filepath.Join(tmpDir, "credentials.json")
	//   store := credentials.FileStore{Path: credPath}
	//   ... inject store via deps.Creds.Store ...
	//   app.Run(ctx, []string{"auth", "login", "--key", "test-api-key-XX"})
	//   assert errBuf contains "Warning" and "file credential storage"
	_ = bytes.Buffer{}
	_ = context.Background
	_ = filepath.Join
	_ = strings.Contains
	_ = credentials.FileStore{}
	t.Skip("RED: implement against existing api_cmd_test.go App-construction pattern; turns GREEN in 01-07")
}
