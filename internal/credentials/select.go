package credentials

import (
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

func SelectStore(opts SelectOptions) Store {
	env := opts.Env
	if env == nil {
		env = os.Getenv
	}

	forced := strings.TrimSpace(env("BURROW_CREDENTIAL_STORE"))
	if forced != "" {
		return forcedStore(forced, opts)
	}

	switch opts.GOOS {
	case "darwin":
		if hasExe(opts.Runner, "security") {
			return KeychainStore{Runner: opts.Runner, Service: "burrow"}
		}
	case "windows":
		if hasExe(opts.Runner, "reg") && hasExe(opts.Runner, "powershell") {
			return RegistryStore{Runner: opts.Runner, KeyPath: `HKCU\Software\burrow`, ValueName: "BunnyApiKey"}
		}
	case "linux":
		if hasExe(opts.Runner, "secret-tool") {
			return SecretToolStore{Runner: opts.Runner, Service: "burrow"}
		}
		if hasExe(opts.Runner, "pass") {
			return PassStore{Runner: opts.Runner, Prefix: "burrow"}
		}
	}

	return FileStore{Path: filepath.Join(opts.ConfigDir, "credentials.json")}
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
