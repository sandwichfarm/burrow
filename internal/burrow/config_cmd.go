package burrow

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"

	"github.com/sandwich/burrow/internal/cli"
)

func configCommand(a *App, deps appDeps) *cli.Command {
	var baseURL string

	return &cli.Command{
		Name:    "config",
		Summary: "Configure defaults (base URL, paths)",
		Subcommands: []*cli.Command{
			{
				Name:    "show",
				Summary: "Print config as JSON",
				Usage:   "burrow config show",
				Examples: []string{
					"burrow config show",
					"burrow config show | jq .base_url",
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					cfg, err := deps.Config.Load()
					if err != nil {
						return err
					}
					b, err := json.MarshalIndent(cfg, "", "  ")
					if err != nil {
						return err
					}
					b = append(b, '\n')
					_, _ = a.Out.Write(b)
					return nil
				},
			},
			{
				Name:    "path",
				Summary: "Print config file path",
				Usage:   "burrow config path",
				Examples: []string{
					"burrow config path",
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					_, _ = fmt.Fprintln(a.Out, deps.Config.Path())
					return nil
				},
			},
			{
				Name:    "set",
				Summary: "Update config values",
				Usage:   "burrow config set --base-url <url>",
				Examples: []string{
					"burrow config set --base-url https://api.bunny.net",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&baseURL, "base-url", "", "Base URL for Bunny.net API (default: https://api.bunny.net)")
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					if baseURL == "" {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("--base-url is required")}
					}
					cfg, err := deps.Config.Load()
					if err != nil {
						return err
					}
					cfg.BaseURL = baseURL
					if err := deps.Config.Save(cfg); err != nil {
						return err
					}
					_, _ = fmt.Fprintf(a.Out, "Saved %s\n", deps.Config.Path())
					return nil
				},
			},
		},
	}
}
