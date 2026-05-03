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
	t.Skip("RED: doctor file-store warning emitted by 07-auth-doctor-warnings (Wave 2); turns GREEN then.")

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
	t.Skip("RED: doctor CI notice emitted by 07-auth-doctor-warnings (Wave 2); turns GREEN then.")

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
