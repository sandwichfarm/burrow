package contracts

import (
	"testing"
)

// TestResolve_FlagWins pins CONT-03: --contract <flag> path beats every
// other source (env, config, embedded). RED until 02-02
// (contract-resolution) lands Resolve(opts ResolveOpts) and the Source
// constants.
func TestResolve_FlagWins(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-02 (contract-resolution)")
	/*
		dir := t.TempDir()
		// Pre-populate ConfigDir/contract.json so it would lose to flag.
		cfgPath := filepath.Join(dir, "contract.json")
		if err := os.WriteFile(cfgPath, []byte(`{"version":1}`), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}
		// And env points at a different file.
		envPath := filepath.Join(dir, "env_contract.json")
		if err := os.WriteFile(envPath, []byte(`{"version":1}`), 0o600); err != nil {
			t.Fatalf("write env: %v", err)
		}
		flagPath := "internal/contracts/testdata/test_contract.json"

		_, src, err := Resolve(ResolveOpts{
			FlagPath:  flagPath,
			Env:       func(k string) string {
				if k == "BURROW_CONTRACT_PATH" {
					return envPath
				}
				return ""
			},
			ConfigDir: dir,
			Stderr:    &bytes.Buffer{},
		})
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if src != SourceFlag {
			t.Fatalf("expected SourceFlag, got %q", src)
		}
	*/
}

// TestResolve_EnvBeatsConfig pins CONT-03: env BURROW_CONTRACT_PATH wins
// over ConfigDir/contract.json when no --contract flag is set.
func TestResolve_EnvBeatsConfig(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-02 (contract-resolution)")
	/*
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "contract.json")
		if err := os.WriteFile(cfgPath, []byte(`{"version":1}`), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}
		envPath := filepath.Join(dir, "env_contract.json")
		if err := os.WriteFile(envPath, []byte(`{"version":1}`), 0o600); err != nil {
			t.Fatalf("write env: %v", err)
		}

		_, src, err := Resolve(ResolveOpts{
			Env: func(k string) string {
				if k == "BURROW_CONTRACT_PATH" {
					return envPath
				}
				return ""
			},
			ConfigDir: dir,
			Stderr:    &bytes.Buffer{},
		})
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if src != SourceEnv {
			t.Fatalf("expected SourceEnv, got %q", src)
		}
	*/
}

// TestResolve_ConfigBeatsBundled pins CONT-03: ConfigDir/contract.json
// wins over embedded fallback when no flag/env is set, and emits no
// fallback notice on stderr.
func TestResolve_ConfigBeatsBundled(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-02 (contract-resolution)")
	/*
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "contract.json")
		if err := os.WriteFile(cfgPath, []byte(`{"version":1}`), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}

		var stderr bytes.Buffer
		_, src, err := Resolve(ResolveOpts{
			Env:       func(string) string { return "" },
			ConfigDir: dir,
			Stderr:    &stderr,
		})
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if src != SourceConfig {
			t.Fatalf("expected SourceConfig, got %q", src)
		}
		if strings.Contains(stderr.String(), "bundled contract") {
			t.Fatalf("expected no fallback notice on stderr, got: %s", stderr.String())
		}
	*/
}

// TestResolve_BundledFallback pins CONT-03: with no flag, no env, and no
// on-disk config contract, Resolve falls back to the embedded contract
// and emits a verbatim notice on stderr.
func TestResolve_BundledFallback(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-02 (contract-resolution)")
	/*
		dir := t.TempDir() // empty — no contract.json
		var stderr bytes.Buffer
		_, src, err := Resolve(ResolveOpts{
			Env:       func(string) string { return "" },
			ConfigDir: dir,
			Stderr:    &stderr,
		})
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if src != SourceEmbedded {
			t.Fatalf("expected SourceEmbedded, got %q", src)
		}
		s := stderr.String()
		if !strings.Contains(s, "Note: using bundled contract") {
			t.Fatalf("expected bundled-fallback notice, got: %s", s)
		}
		if !strings.Contains(s, "Run `burrow contracts sync` to fetch latest.") {
			t.Fatalf("expected sync hint in notice, got: %s", s)
		}
	*/
}

// TestResolve_BundledNoticeOnce pins CONT-03: when the same *sync.Once is
// passed across two Resolve calls, the bundled-fallback notice fires only
// on the first call. Distinct *sync.Once instances each get their own
// notice.
func TestResolve_BundledNoticeOnce(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-02 (contract-resolution)")
	/*
		dir := t.TempDir() // empty
		shared := &sync.Once{}

		var s1, s2 bytes.Buffer
		if _, _, err := Resolve(ResolveOpts{Env: func(string) string { return "" }, ConfigDir: dir, Stderr: &s1, NoticeOnce: shared}); err != nil {
			t.Fatalf("Resolve 1: %v", err)
		}
		if _, _, err := Resolve(ResolveOpts{Env: func(string) string { return "" }, ConfigDir: dir, Stderr: &s2, NoticeOnce: shared}); err != nil {
			t.Fatalf("Resolve 2: %v", err)
		}
		if !strings.Contains(s1.String(), "bundled contract") {
			t.Fatalf("expected notice on first call, got: %s", s1.String())
		}
		if strings.Contains(s2.String(), "bundled contract") {
			t.Fatalf("expected NO notice on second call with shared sync.Once, got: %s", s2.String())
		}

		// Distinct sync.Once → notice on each.
		var s3, s4 bytes.Buffer
		if _, _, err := Resolve(ResolveOpts{Env: func(string) string { return "" }, ConfigDir: dir, Stderr: &s3, NoticeOnce: &sync.Once{}}); err != nil {
			t.Fatalf("Resolve 3: %v", err)
		}
		if _, _, err := Resolve(ResolveOpts{Env: func(string) string { return "" }, ConfigDir: dir, Stderr: &s4, NoticeOnce: &sync.Once{}}); err != nil {
			t.Fatalf("Resolve 4: %v", err)
		}
		if !strings.Contains(s3.String(), "bundled contract") || !strings.Contains(s4.String(), "bundled contract") {
			t.Fatalf("expected notice on each distinct-Once call, got s3=%q s4=%q", s3.String(), s4.String())
		}
	*/
}

// TestResolve_FlagMissingFileErrors pins CONT-03: a non-existent
// --contract path is a hard error (does NOT silently fall back).
func TestResolve_FlagMissingFileErrors(t *testing.T) {
	t.Skip("RED — turns GREEN in 02-02 (contract-resolution)")
	/*
		_, _, err := Resolve(ResolveOpts{
			FlagPath: "/does/not/exist/contract.json",
			Env:      func(string) string { return "" },
			Stderr:   &bytes.Buffer{},
		})
		if err == nil {
			t.Fatalf("expected error for missing flag path")
		}
		if !strings.Contains(err.Error(), "/does/not/exist/contract.json") {
			t.Fatalf("expected error to mention the path, got: %v", err)
		}
	*/
}
