package burrow

import (
	"bytes"
	"context"
	"io"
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
		"BURROW_CONFIG_DIR":      cfgDir,
		"BURROW_CREDENTIAL_STORE": "file",
		"BUNNY_API_KEY":          "k",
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

