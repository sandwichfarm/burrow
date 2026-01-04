package credentials

import (
	"context"
	"errors"
	"io"
	"testing"
)

type fakeRunner struct {
	found map[string]bool
}

func (f fakeRunner) LookPath(file string) (string, error) {
	if f.found[file] {
		return "/bin/" + file, nil
	}
	return "", errors.New("not found")
}

func (f fakeRunner) Run(ctx context.Context, name string, args []string, stdin io.Reader) (stdout []byte, stderr []byte, err error) {
	_ = ctx
	_ = name
	_ = args
	_ = stdin
	return nil, nil, errors.New("not implemented")
}

func TestSelectStore_OSDefaults(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		goos     string
		found    map[string]bool
		wantName string
	}{
		{
			name:     "darwin keychain",
			goos:     "darwin",
			found:    map[string]bool{"security": true},
			wantName: "keychain",
		},
		{
			name:     "linux secret-tool",
			goos:     "linux",
			found:    map[string]bool{"secret-tool": true},
			wantName: "secret-tool",
		},
		{
			name:     "linux pass",
			goos:     "linux",
			found:    map[string]bool{"pass": true},
			wantName: "pass",
		},
		{
			name:     "windows registry",
			goos:     "windows",
			found:    map[string]bool{"reg": true, "powershell": true},
			wantName: "registry",
		},
		{
			name:     "fallback file",
			goos:     "linux",
			found:    map[string]bool{},
			wantName: "file",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := SelectStore(SelectOptions{
				GOOS:      tt.goos,
				Runner:    fakeRunner{found: tt.found},
				ConfigDir: "/tmp/burrow",
				Env:       func(string) string { return "" },
			})
			if s.Name() != tt.wantName {
				t.Fatalf("expected store %q, got %q", tt.wantName, s.Name())
			}
		})
	}
}

func TestSelectStore_Forced(t *testing.T) {
	t.Parallel()

	s := SelectStore(SelectOptions{
		GOOS:      "darwin",
		Runner:    fakeRunner{found: map[string]bool{}},
		ConfigDir: "/tmp/burrow",
		Env: func(k string) string {
			if k == "BURROW_CREDENTIAL_STORE" {
				return "file"
			}
			return ""
		},
	})
	if s.Name() != "file" {
		t.Fatalf("expected forced file store, got %q", s.Name())
	}
}

