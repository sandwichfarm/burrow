package contracts

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Source identifies where a loaded contract came from.
type Source string

const (
	SourceFlag     Source = "flag"     // --contract <path>
	SourceEnv      Source = "env"      // BURROW_CONTRACT_PATH
	SourceConfig   Source = "config"   // $BURROW_CONFIG_DIR/contract.json
	SourceEmbedded Source = "embedded" // bundled fallback
)

// EnvContractPath is the env var consulted by Resolve for the on-disk
// contract path (precedence step 2). Centralized so doctor and tests
// reference the same literal.
const EnvContractPath = "BURROW_CONTRACT_PATH"

// ResolveOpts captures the inputs for the contract resolution chain.
type ResolveOpts struct {
	// FlagPath is the value of --contract <path>; empty means unset.
	FlagPath string
	// Env is the env-var lookup function; nil → os.Getenv.
	Env func(string) string
	// ConfigDir is $BURROW_CONFIG_DIR (no trailing /contract.json); empty
	// means skip the config-dir step.
	ConfigDir string
	// Stderr is where the one-time bundled-fallback notice goes; nil → os.Stderr.
	Stderr io.Writer
	// NoticeOnce gates the one-time stderr notice. nil → use package-level
	// bundledNoticeOnce. Tests should pass &sync.Once{} for isolation.
	NoticeOnce *sync.Once
}

// bundledNoticeOnce is the package-level default for the bundled-fallback
// notice. Tests should pass an explicit ResolveOpts.NoticeOnce to avoid
// cross-test leakage (the package-level Once persists across t.Run blocks
// in the same process).
var bundledNoticeOnce sync.Once

// Resolve walks the contract resolution chain and returns the loaded
// Contract along with the Source that produced it.
//
// Chain (most-specific first):
//  1. opts.FlagPath        (--contract <path>)
//  2. BURROW_CONTRACT_PATH (env)
//  3. opts.ConfigDir + "/contract.json" (config)
//  4. embedded             (bundled fallback — emits one-time notice)
//
// Steps 1 and 2 treat a missing file as an ERROR (the user explicitly
// pointed at it). Step 3 treats os.ErrNotExist as silent fallthrough to
// step 4 — this is the intended "fresh install" UX.
func Resolve(opts ResolveOpts) (Contract, Source, error) {
	envFn := opts.Env
	if envFn == nil {
		envFn = os.Getenv
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}
	once := opts.NoticeOnce
	if once == nil {
		once = &bundledNoticeOnce
	}

	// Step 1: --contract flag.
	if p := strings.TrimSpace(opts.FlagPath); p != "" {
		if _, err := os.Stat(p); err != nil {
			return Contract{}, "", fmt.Errorf("--contract %s: %w", p, err)
		}
		c, err := Load(p)
		if err != nil {
			return Contract{}, "", fmt.Errorf("--contract %s: %w", p, err)
		}
		return c, SourceFlag, nil
	}

	// Step 2: BURROW_CONTRACT_PATH env.
	if p := strings.TrimSpace(envFn(EnvContractPath)); p != "" {
		if _, err := os.Stat(p); err != nil {
			return Contract{}, "", fmt.Errorf("%s=%s: %w", EnvContractPath, p, err)
		}
		c, err := Load(p)
		if err != nil {
			return Contract{}, "", fmt.Errorf("%s=%s: %w", EnvContractPath, p, err)
		}
		return c, SourceEnv, nil
	}

	// Step 3: ConfigDir/contract.json.
	var searched []string
	if d := strings.TrimSpace(opts.ConfigDir); d != "" {
		p := filepath.Join(d, "contract.json")
		searched = append(searched, p)
		if _, err := os.Stat(p); err == nil {
			c, err := Load(p)
			if err != nil {
				return Contract{}, "", fmt.Errorf("%s: %w", p, err)
			}
			return c, SourceConfig, nil
		} else if !os.IsNotExist(err) {
			return Contract{}, "", fmt.Errorf("stat %s: %w", p, err)
		}
	}

	// Step 4: bundled fallback. Emit one-time notice, then return embedded.
	once.Do(func() {
		paths := strings.Join(searched, ", ")
		if paths == "" {
			paths = "(no config dir set)"
		}
		fmt.Fprintf(stderr,
			"Note: using bundled contract (no on-disk contract found at %s). "+
				"Run `burrow contracts sync` to fetch latest.\n", paths)
	})
	c, err := Bundled()
	if err != nil {
		return Contract{}, "", err
	}
	return c, SourceEmbedded, nil
}

// SearchedPaths returns the on-disk paths Resolve would consult (in order)
// without loading or stat-ing them. Used by `burrow doctor` for the
// contract source diagnostic.
func SearchedPaths(opts ResolveOpts) []string {
	envFn := opts.Env
	if envFn == nil {
		envFn = os.Getenv
	}
	var paths []string
	if p := strings.TrimSpace(opts.FlagPath); p != "" {
		paths = append(paths, p)
	}
	if p := strings.TrimSpace(envFn(EnvContractPath)); p != "" {
		paths = append(paths, p)
	}
	if d := strings.TrimSpace(opts.ConfigDir); d != "" {
		paths = append(paths, filepath.Join(d, "contract.json"))
	}
	return paths
}
