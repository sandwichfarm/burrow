package burrow

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/sandwich/burrow/internal/bunny"
	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/contracts"
	"github.com/sandwich/burrow/internal/credentials"
)

func doctorCommand(a *App, deps appDeps) *cli.Command {
	var checkAuth bool

	return &cli.Command{
		Name:    "doctor",
		Summary: "Check burrow setup and environment",
		Usage:   "burrow doctor [--check-auth]",
		Examples: []string{
			"burrow doctor",
			"burrow doctor --check-auth",
		},
		Flags: func(fs *flag.FlagSet) {
			fs.BoolVar(&checkAuth, "check-auth", false, "Attempt to resolve API key (may prompt via OS keychain)")
		},
		Run: func(ctx context.Context, args []string) error {
			if len(args) != 0 {
				return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
			}

			cfg, err := deps.Config.Load()
			if err != nil {
				return err
			}

			_, _ = fmt.Fprintf(a.Out, "OS: %s\n", a.GOOS)
			_, _ = fmt.Fprintf(a.Out, "Config dir: %s\n", deps.Config.Dir)
			_, _ = fmt.Fprintf(a.Out, "Config file: %s\n", deps.Config.Path())
			_, _ = fmt.Fprintf(a.Out, "Base URL: %s\n", cfg.BaseURL)

			// Contract resolution and reporting (CONT-07).
			resolveOpts := contracts.ResolveOpts{
				Env:       a.Env,
				ConfigDir: deps.Config.Dir,
				Stderr:    a.Err, // bundled-fallback notice (if applicable) goes to stderr
			}
			activeContract, contractSource, contractErr := contracts.Resolve(resolveOpts)
			var sourceDisplay string
			switch contractSource {
			case contracts.SourceFlag, contracts.SourceEnv, contracts.SourceConfig:
				// Show the resolved on-disk path (most-specific entry from SearchedPaths).
				paths := contracts.SearchedPaths(resolveOpts)
				if len(paths) > 0 {
					sourceDisplay = paths[0]
				} else {
					sourceDisplay = string(contractSource)
				}
			case contracts.SourceEmbedded:
				sourceDisplay = "bundled"
			default:
				sourceDisplay = "(unknown)"
			}

			if contractErr != nil {
				_, _ = fmt.Fprintf(a.Out, "Contract source: ERROR — %v\n", contractErr)
			} else {
				_, _ = fmt.Fprintf(a.Out, "Contract source: %s\n", sourceDisplay)
				// Per-scope endpoint counts.
				var account, storage, stream, unknown int
				for _, e := range activeContract.Endpoints {
					switch strings.ToLower(strings.TrimSpace(e.KeyScope)) {
					case "account":
						account++
					case "storage":
						storage++
					case "stream":
						stream++
					default:
						unknown++
					}
				}
				_, _ = fmt.Fprintf(a.Out,
					"Contract endpoints: %d (account=%d, storage=%d, stream=%d, unknown=%d)\n",
					len(activeContract.Endpoints), account, storage, stream, unknown)
				// Validation report (aggregate, never aborts).
				if vErr := contracts.Validate(activeContract); vErr != nil {
					_, _ = fmt.Fprintf(a.Out, "Contract validation: FAIL: %v\n", vErr)
				} else {
					_, _ = fmt.Fprintf(a.Out, "Contract validation: OK (%d endpoints)\n", len(activeContract.Endpoints))
				}
			}

			_, _ = fmt.Fprintf(a.Out, "Scrape queue: %s\n", defaultScrapeQueuePath(a, deps))
			_, _ = fmt.Fprintf(a.Out, "Scrape snapshots: %s\n", defaultScrapeSnapshotDir(a, deps))

			storeName := "(none)"
			if deps.Creds.Store != nil {
				storeName = deps.Creds.Store.Name()
			}
			_, _ = fmt.Fprintf(a.Out, "Credential store: %s\n", storeName)
			if storeName == "file" || deps.Diagnostics.AutoFellBackToFile {
				_, _ = fmt.Fprintln(a.Out, "  WARNING: plaintext storage — install secret-tool, keyring, or pass for OS-native storage")
				if deps.Diagnostics.Reason != "" {
					_, _ = fmt.Fprintf(a.Out, "  (reason: %s)\n", deps.Diagnostics.Reason)
				}
			}

			if strings.TrimSpace(a.Env(credentials.EnvAPIKey)) != "" {
				_, _ = fmt.Fprintf(a.Out, "API key: set (%s)\n", "env:"+credentials.EnvAPIKey)
			} else if checkAuth {
				res, err := deps.Creds.ResolveAPIKey(ctx)
				if err != nil {
					_, _ = fmt.Fprintln(a.Out, "API key: not set")
				} else {
					_, _ = fmt.Fprintf(a.Out, "API key: set (%s)\n", res.Source)
				}
			} else {
				_, _ = fmt.Fprintln(a.Out, "API key: (not checked)")
			}

			if a.Env("BURROW_CONFIG_DIR") != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: BURROW_CONFIG_DIR=%s\n", a.Env("BURROW_CONFIG_DIR"))
			}
			if a.Env("BURROW_CREDENTIAL_STORE") != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: BURROW_CREDENTIAL_STORE=%s\n", a.Env("BURROW_CREDENTIAL_STORE"))
			}
			if a.Env("BURROW_BASE_URL") != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: BURROW_BASE_URL=%s\n", a.Env("BURROW_BASE_URL"))
			}
			if a.Env("BURROW_LLM_ANALYZER") != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: BURROW_LLM_ANALYZER=%s\n", a.Env("BURROW_LLM_ANALYZER"))
			}
			// Per-service base URL env vars (CONT-06 surface, RESEARCH.md Pitfall 7:
			// reference the bunny.* constants — do NOT spell out literals here).
			if v := a.Env(bunny.EnvStreamBaseURL); v != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: %s=%s\n", bunny.EnvStreamBaseURL, v)
			}
			if v := a.Env(bunny.EnvStorageBaseURL); v != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: %s=%s\n", bunny.EnvStorageBaseURL, v)
			}

			if credentials.IsCI(a.Env) {
				_, _ = fmt.Fprintln(a.Out, "CI mode detected (CI=true or GITHUB_ACTIONS=true)")
				_, _ = fmt.Fprintln(a.Out, "For headless auth, set BUNNY_API_KEY env var.")
			}

			if a.Exec != nil {
				_, _ = fmt.Fprintln(a.Out, "Tools:")
				for _, tool := range []string{"security", "secret-tool", "pass", "reg", "powershell", "stty"} {
					avail := "no"
					if _, err := a.Exec.LookPath(tool); err == nil {
						avail = "yes"
					}
					_, _ = fmt.Fprintf(a.Out, "  %s: %s\n", tool, avail)
				}
			}

			// Connectivity probes (CONT-07). Probes run via App.HTTP (transport-equipped
			// from Phase 1) so they inherit retry/rate-limit/bounded-reads. probeBaseURLs
			// explicitly does NOT inject AccessKey — probes are unauthenticated by design.
			if deps.HTTP != nil {
				urls := []string{
					bunny.DefaultAccountBaseURL,
					bunny.DefaultStreamBaseURL,
					bunny.DefaultStorageBaseURL,
				}
				// Add service-env overrides if distinct from defaults.
				if v := strings.TrimSpace(a.Env(bunny.EnvStreamBaseURL)); v != "" && v != bunny.DefaultStreamBaseURL {
					urls = append(urls, v)
				}
				if v := strings.TrimSpace(a.Env(bunny.EnvStorageBaseURL)); v != "" && v != bunny.DefaultStorageBaseURL {
					urls = append(urls, v)
				}

				results := probeBaseURLs(ctx, deps.HTTP, urls)
				_, _ = fmt.Fprintln(a.Out, "Connectivity:")
				for _, r := range results {
					mark := "✓"
					if !r.OK() {
						mark = "✗"
					}
					var detail string
					switch {
					case r.Err != nil && r.Status == 0:
						detail = r.Err.Error()
					default:
						detail = fmt.Sprintf("%d (%dms)", r.Status, r.Elapsed.Milliseconds())
					}
					_, _ = fmt.Fprintf(a.Out, "  %s %s  %s\n", mark, r.BaseURL, detail)
				}
			}

			return nil
		},
	}
}
