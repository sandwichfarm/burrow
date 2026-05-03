package credentials

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sandwich/burrow/internal/executil"
)

type SelectOptions struct {
	GOOS      string
	Runner    executil.Runner
	ConfigDir string
	Env       func(string) string
}

// SelectStore selects the most-secure available credential store for the
// given OS, falling back to a plaintext FileStore as a last resort.
// Preserves the original signature; callers needing fallback diagnostics
// should use SelectStoreWithDiagnostics.
func SelectStore(opts SelectOptions) Store {
	s, _ := SelectStoreWithDiagnostics(opts)
	return s
}

// SelectStoreWithDiagnostics returns the selected Store along with a
// Diagnostics record describing whether the OS-default path auto-fell-back
// to plaintext FileStore (and why). User-forced BURROW_CREDENTIAL_STORE
// selections are NOT marked as fallbacks (deliberate choice).
func SelectStoreWithDiagnostics(opts SelectOptions) (Store, Diagnostics) {
	env := opts.Env
	if env == nil {
		env = os.Getenv
	}

	forced := strings.TrimSpace(env("BURROW_CREDENTIAL_STORE"))
	if forced != "" {
		return forcedStore(forced, opts), Diagnostics{}
	}

	switch opts.GOOS {
	case "darwin":
		if IsCI(env) {
			return FileStore{Path: filepath.Join(opts.ConfigDir, "credentials.json")},
				Diagnostics{
					AutoFellBackToFile: true,
					Reason:             "skipping macOS Keychain in CI environment (CI=true or GITHUB_ACTIONS=true); set BUNNY_API_KEY for headless auth",
				}
		}
		if hasExe(opts.Runner, "security") {
			return KeychainStore{Runner: opts.Runner, Service: "burrow"}, Diagnostics{}
		}
	case "windows":
		if hasExe(opts.Runner, "reg") && hasExe(opts.Runner, "powershell") {
			return RegistryStore{Runner: opts.Runner, KeyPath: `HKCU\Software\burrow`, ValueName: "BunnyApiKey"}, Diagnostics{}
		}
	case "linux":
		if hasExe(opts.Runner, "secret-tool") {
			return SecretToolStore{Runner: opts.Runner, Service: "burrow"}, Diagnostics{}
		}
		if hasExe(opts.Runner, "pass") {
			return PassStore{Runner: opts.Runner, Prefix: "burrow"}, Diagnostics{}
		}
	}

	return FileStore{Path: filepath.Join(opts.ConfigDir, "credentials.json")},
		Diagnostics{
			AutoFellBackToFile: true,
			Reason:             fmt.Sprintf("no native credential store available on %s; install secret-tool, keyring, or pass for OS-native storage", opts.GOOS),
		}
}

func forcedStore(name string, opts SelectOptions) Store {
	switch name {
	case "keychain":
		return KeychainStore{Runner: opts.Runner, Service: "burrow"}
	case "secret-tool":
		return SecretToolStore{Runner: opts.Runner, Service: "burrow"}
	case "pass":
		return PassStore{Runner: opts.Runner, Prefix: "burrow"}
	case "registry":
		return RegistryStore{Runner: opts.Runner, KeyPath: `HKCU\Software\burrow`, ValueName: "BunnyApiKey"}
	case "file":
		return FileStore{Path: filepath.Join(opts.ConfigDir, "credentials.json")}
	default:
		return FileStore{Path: filepath.Join(opts.ConfigDir, "credentials.json")}
	}
}

func hasExe(r executil.Runner, name string) bool {
	if r == nil {
		return false
	}
	_, err := r.LookPath(name)
	return err == nil
}
