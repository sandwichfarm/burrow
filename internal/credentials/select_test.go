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

// TestSelectStore_CISkipsKeychain pins the STAB-06 contract: when CI=true the
// macOS Keychain branch is skipped and the file fallback is selected, even
// when `security` is on PATH. Wave 1 (06-credential-warnings) implements the
// IsCI gate this test exercises.
func TestSelectStore_CISkipsKeychain(t *testing.T) {
	t.Parallel()
	t.Skip("RED: IsCI gate in SelectStore introduced in Wave 1 (06-credential-warnings); 01-06 Task 2 turns GREEN.")

	tests := []struct {
		name     string
		goos     string
		found    map[string]bool
		envCI    string
		envGHA   string
		wantName string
	}{
		{
			name:     "darwin+security+CI=true → file",
			goos:     "darwin",
			found:    map[string]bool{"security": true},
			envCI:    "true",
			wantName: "file",
		},
		{
			name:     "darwin+security+GITHUB_ACTIONS=true → file",
			goos:     "darwin",
			found:    map[string]bool{"security": true},
			envGHA:   "true",
			wantName: "file",
		},
		{
			name:     "darwin+security+CI unset → keychain",
			goos:     "darwin",
			found:    map[string]bool{"security": true},
			wantName: "keychain",
		},
		{
			name:     "linux+secret-tool+CI=true → secret-tool (CI gate is darwin-only)",
			goos:     "linux",
			found:    map[string]bool{"secret-tool": true},
			envCI:    "true",
			wantName: "secret-tool",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := func(k string) string {
				switch k {
				case "CI":
					return tt.envCI
				case "GITHUB_ACTIONS":
					return tt.envGHA
				}
				return ""
			}
			s := SelectStore(SelectOptions{
				GOOS:      tt.goos,
				Runner:    fakeRunner{found: tt.found},
				ConfigDir: "/tmp/burrow",
				Env:       env,
			})
			if s.Name() != tt.wantName {
				t.Fatalf("want store %q, got %q", tt.wantName, s.Name())
			}
		})
	}
}

// TestSelectStore_FileFallbackWarning pins the STAB-05 contract: when no
// OS-native store is available and SelectStoreWithDiagnostics is called, the
// returned Diagnostics indicates that the file store was an automatic
// fallback (not a user choice). 06-credential-warnings introduces
// SelectStoreWithDiagnostics; SelectStore signature is preserved for
// backward compatibility.
//
// Body to encode when SelectStoreWithDiagnostics exists:
//
//	s, diag := SelectStoreWithDiagnostics(SelectOptions{
//	    GOOS:      "linux",
//	    Runner:    fakeRunner{found: map[string]bool{}},
//	    ConfigDir: "/tmp/burrow",
//	    Env:       func(string) string { return "" },
//	})
//	require s.Name() == "file" && diag.AutoFellBackToFile == true
//
//	// Forced file: user knew, so AutoFellBackToFile is false.
//	_, diagForced := SelectStoreWithDiagnostics(... Env returns "file" for BURROW_CREDENTIAL_STORE ...)
//	require diagForced.AutoFellBackToFile == false
func TestSelectStore_FileFallbackWarning(t *testing.T) {
	t.Parallel()
	t.Skip("RED: SelectStoreWithDiagnostics introduced in Wave 1 (06-credential-warnings); 01-06 Task 1 turns GREEN.")
}

// TestSelectStore_FailureModes covers per-backend failure paths (TEST-07).
// Each row asserts the selector falls through gracefully when its primary
// backend is unavailable. Wave 1 (06-credential-warnings) makes these green.
func TestSelectStore_FailureModes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		goos     string
		found    map[string]bool
		forced   string
		wantName string
	}{
		{
			name:     "darwin keychain unavailable → file",
			goos:     "darwin",
			found:    map[string]bool{}, // no `security`
			wantName: "file",
		},
		{
			name:     "linux secret-tool absent → falls through to pass",
			goos:     "linux",
			found:    map[string]bool{"pass": true},
			wantName: "pass",
		},
		{
			name:     "linux pass absent (and no secret-tool) → file",
			goos:     "linux",
			found:    map[string]bool{},
			wantName: "file",
		},
		{
			name:     "windows registry tools missing → file",
			goos:     "windows",
			found:    map[string]bool{}, // no reg, no powershell
			wantName: "file",
		},
		{
			name:     "forced registry but reg missing → file (or registry; either is acceptable per Wave-1 decision)",
			goos:     "linux",
			found:    map[string]bool{},
			forced:   "registry",
			wantName: "file",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := func(k string) string {
				if k == "BURROW_CREDENTIAL_STORE" {
					return tt.forced
				}
				return ""
			}
			s := SelectStore(SelectOptions{
				GOOS:      tt.goos,
				Runner:    fakeRunner{found: tt.found},
				ConfigDir: "/tmp/burrow",
				Env:       env,
			})
			if s.Name() != tt.wantName {
				// The "forced registry but reg missing" case lets Wave 1
				// pick: it can return registry (caller will fail at use) or
				// fall back to file. Accept either to give Wave 1
				// flexibility — but record what we observed.
				if tt.forced == "registry" && s.Name() == "registry" {
					return
				}
				t.Fatalf("want store %q, got %q", tt.wantName, s.Name())
			}
		})
	}
}
