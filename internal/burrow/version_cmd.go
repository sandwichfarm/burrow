package burrow

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"runtime"

	"github.com/sandwich/burrow/internal/cli"
)

// versionCommand returns the `burrow version` subcommand.
//
// Without --json: prints a single human-readable line of the form
//
//	burrow <version> (commit <commit>, built <date>)
//
// With --json: emits a JSON object with EXACTLY four keys —
// version, commit, date, go_version — followed by a single \n.
// The go_version field comes from runtime.Version() (e.g.,
// "go1.21.5"). Tests pin the prefix only; never the exact value.
//
// Pins UX-04. The legacy global --version flag (handled by
// cli.Runner.printVersion) continues to work for backwards compat.
func versionCommand(a *App) *cli.Command {
	var jsonOut bool
	return &cli.Command{
		Name:    "version",
		Summary: "Print burrow version information",
		Usage:   "burrow version [--json]",
		Examples: []string{
			"burrow version",
			"burrow version --json | jq -r .version",
		},
		Flags: func(fs *flag.FlagSet) {
			fs.BoolVar(&jsonOut, "json", false, "Print structured JSON")
		},
		Run: func(ctx context.Context, args []string) error {
			_ = ctx
			if len(args) != 0 {
				return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("version: unexpected args: %v", args)}
			}
			if jsonOut {
				payload := struct {
					Version   string `json:"version"`
					Commit    string `json:"commit"`
					Date      string `json:"date"`
					GoVersion string `json:"go_version"`
				}{
					Version:   a.Build.Version,
					Commit:    a.Build.Commit,
					Date:      a.Build.Date,
					GoVersion: runtime.Version(),
				}
				b, err := json.Marshal(payload)
				if err != nil {
					return err
				}
				b = append(b, '\n')
				_, err = a.Out.Write(b)
				return err
			}
			_, _ = fmt.Fprintf(a.Out, "burrow %s (commit %s, built %s)\n",
				a.Build.Version, a.Build.Commit, a.Build.Date)
			return nil
		},
	}
}
