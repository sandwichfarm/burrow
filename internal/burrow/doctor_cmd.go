package burrow

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/credentials"
)

func doctorCommand(a *App, deps appDeps) *cli.Command {
	var checkAuth bool

	return &cli.Command{
		Name:    "doctor",
		Summary: "Check burrow setup and environment",
		Usage:   "burrow doctor [--check-auth]",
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
			_, _ = fmt.Fprintf(a.Out, "Contract: %s\n", defaultContractPath(a, deps))
			_, _ = fmt.Fprintf(a.Out, "Scrape queue: %s\n", defaultScrapeQueuePath(a, deps))
			_, _ = fmt.Fprintf(a.Out, "Scrape snapshots: %s\n", defaultScrapeSnapshotDir(a, deps))

			storeName := "(none)"
			if deps.Creds.Store != nil {
				storeName = deps.Creds.Store.Name()
			}
			_, _ = fmt.Fprintf(a.Out, "Credential store: %s\n", storeName)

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

			return nil
		},
	}
}

