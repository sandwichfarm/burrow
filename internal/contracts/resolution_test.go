package contracts

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// copyTestContract copies internal/contracts/testdata/test_contract.json to
// dst (creating parent dirs as needed). Used by the resolution tests to
// stage on-disk contracts in t.TempDir() locations.
func copyTestContract(t *testing.T, dst string) {
	t.Helper()
	src := filepath.Join("testdata", "test_contract.json")
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read fixture %s: %v", src, err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(dst, b, 0o600); err != nil {
		t.Fatalf("write fixture to %s: %v", dst, err)
	}
}

// TestResolve_FlagWins pins CONT-03: --contract <flag> path beats every
// other source (env, config, embedded).
func TestResolve_FlagWins(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	flagPath := filepath.Join(dir, "flag.json")
	configPath := filepath.Join(dir, "config", "contract.json")
	envPath := filepath.Join(dir, "env.json")
	copyTestContract(t, flagPath)
	copyTestContract(t, configPath)
	copyTestContract(t, envPath)

	var stderr bytes.Buffer
	c, src, err := Resolve(ResolveOpts{
		FlagPath: flagPath,
		Env: func(k string) string {
			if k == EnvContractPath {
				return envPath
			}
			return ""
		},
		ConfigDir:  filepath.Join(dir, "config"),
		Stderr:     &stderr,
		NoticeOnce: &sync.Once{},
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if src != SourceFlag {
		t.Fatalf("expected SourceFlag, got %q", src)
	}
	if len(c.Endpoints) == 0 {
		t.Fatalf("expected non-empty contract from flag path")
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no notice on flag-source path, got %q", stderr.String())
	}
}

// TestResolve_EnvBeatsConfig pins CONT-03: env BURROW_CONTRACT_PATH wins
// over ConfigDir/contract.json when no --contract flag is set.
func TestResolve_EnvBeatsConfig(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	envPath := filepath.Join(dir, "env.json")
	configPath := filepath.Join(dir, "config", "contract.json")
	copyTestContract(t, envPath)
	copyTestContract(t, configPath)

	var stderr bytes.Buffer
	_, src, err := Resolve(ResolveOpts{
		Env: func(k string) string {
			if k == EnvContractPath {
				return envPath
			}
			return ""
		},
		ConfigDir:  filepath.Join(dir, "config"),
		Stderr:     &stderr,
		NoticeOnce: &sync.Once{},
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if src != SourceEnv {
		t.Fatalf("expected SourceEnv, got %q", src)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no notice on env-source path, got %q", stderr.String())
	}
}

// TestResolve_ConfigBeatsBundled pins CONT-03: ConfigDir/contract.json
// wins over embedded fallback when no flag/env is set, and emits no
// fallback notice on stderr.
func TestResolve_ConfigBeatsBundled(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config", "contract.json")
	copyTestContract(t, configPath)

	var stderr bytes.Buffer
	_, src, err := Resolve(ResolveOpts{
		ConfigDir:  filepath.Join(dir, "config"),
		Stderr:     &stderr,
		NoticeOnce: &sync.Once{},
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if src != SourceConfig {
		t.Fatalf("expected SourceConfig, got %q", src)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no notice on config-source path, got %q", stderr.String())
	}
}

// TestResolve_BundledFallback pins CONT-03: with no flag, no env, and no
// on-disk config contract, Resolve falls back to the embedded contract
// and emits a verbatim notice on stderr.
func TestResolve_BundledFallback(t *testing.T) {
	t.Parallel()
	dir := t.TempDir() // empty — no contract.json inside

	var stderr bytes.Buffer
	c, src, err := Resolve(ResolveOpts{
		ConfigDir:  dir,
		Stderr:     &stderr,
		NoticeOnce: &sync.Once{},
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if src != SourceEmbedded {
		t.Fatalf("expected SourceEmbedded, got %q", src)
	}
	if len(c.Endpoints) == 0 {
		t.Fatalf("expected non-empty bundled contract")
	}
	got := stderr.String()
	for _, want := range []string{
		"Note: using bundled contract",
		"(no on-disk contract found at",
		"contract.json",
		"Run `burrow contracts sync` to fetch latest.",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("stderr missing %q; got %q", want, got)
		}
	}
}

// TestResolve_BundledNoticeOnce pins CONT-03: when the same *sync.Once is
// passed across two Resolve calls, the bundled-fallback notice fires only
// on the first call. Distinct *sync.Once instances each get their own
// notice.
func TestResolve_BundledNoticeOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir() // empty

	// Same Once across two calls → notice fires exactly once.
	once := &sync.Once{}
	var sb1, sb2 bytes.Buffer
	for _, sb := range []*bytes.Buffer{&sb1, &sb2} {
		_, _, err := Resolve(ResolveOpts{
			ConfigDir:  dir,
			Stderr:     sb,
			NoticeOnce: once,
		})
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
	}
	if sb1.Len() == 0 {
		t.Fatalf("expected first call to emit notice")
	}
	if sb2.Len() != 0 {
		t.Fatalf("expected second call (same Once) to be silent; got %q", sb2.String())
	}

	// Fresh Once per call → notice fires each time.
	var sb3, sb4 bytes.Buffer
	for _, sb := range []*bytes.Buffer{&sb3, &sb4} {
		_, _, err := Resolve(ResolveOpts{
			ConfigDir:  dir,
			Stderr:     sb,
			NoticeOnce: &sync.Once{},
		})
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
	}
	if sb3.Len() == 0 || sb4.Len() == 0 {
		t.Fatalf("expected fresh Once per call to fire each time; got len(sb3)=%d len(sb4)=%d",
			sb3.Len(), sb4.Len())
	}
}

// TestResolve_FlagMissingFileErrors pins CONT-03: a non-existent
// --contract path is a hard error (does NOT silently fall back).
func TestResolve_FlagMissingFileErrors(t *testing.T) {
	t.Parallel()
	_, _, err := Resolve(ResolveOpts{
		FlagPath:   "/does/not/exist/burrow-test-contract.json",
		Stderr:     io.Discard,
		NoticeOnce: &sync.Once{},
	})
	if err == nil {
		t.Fatalf("expected error for missing flag path")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected error to wrap os.ErrNotExist; got %v", err)
	}
	if !strings.Contains(err.Error(), "/does/not/exist/burrow-test-contract.json") {
		t.Fatalf("expected error message to contain the path; got %v", err)
	}
}
