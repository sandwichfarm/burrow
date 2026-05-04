package burrow

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"sort"
	"sync"

	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/contracts"
)

// Embedded shell completion templates. Each template is a static script
// emitted byte-for-byte to a.Out by its leaf subcommand. NO Go template
// expansion — keeping them static means tests can grep for substrings
// reliably and shells see exactly what is shipped (D-02 stdout-purity).

//go:embed templates/bash.sh
var bashTemplate string

//go:embed templates/zsh.zsh
var zshTemplate string

//go:embed templates/fish.fish
var fishTemplate string

//go:embed templates/powershell.ps1
var powershellTemplate string

// completionCommand returns the visible `burrow completion` subcommand
// tree (D-01). Children: bash, zsh, fish, powershell. Each leaf writes
// its embedded template to a.Out only — never to a.Err (D-02).
func completionCommand(a *App) *cli.Command {
	emit := func(tpl string) func(ctx context.Context, args []string) error {
		return func(ctx context.Context, args []string) error {
			_ = ctx
			if len(args) != 0 {
				return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args: %v", args)}
			}
			_, err := io.WriteString(a.Out, tpl)
			return err
		}
	}

	return &cli.Command{
		Name:    "completion",
		Summary: "Generate shell completion scripts",
		Usage:   "burrow completion <bash|zsh|fish|powershell>",
		Examples: []string{
			"burrow completion bash > /etc/bash_completion.d/burrow",
			"burrow completion zsh > \"${fpath[1]}/_burrow\"",
			"burrow completion fish > ~/.config/fish/completions/burrow.fish",
			"burrow completion powershell | Out-String | Invoke-Expression",
		},
		Subcommands: []*cli.Command{
			{
				Name:     "bash",
				Summary:  "Print bash completion script to stdout",
				Usage:    "burrow completion bash",
				Examples: []string{"burrow completion bash > /etc/bash_completion.d/burrow"},
				Run:      emit(bashTemplate),
			},
			{
				Name:     "zsh",
				Summary:  "Print zsh completion script to stdout",
				Usage:    "burrow completion zsh",
				Examples: []string{"burrow completion zsh > \"${fpath[1]}/_burrow\""},
				Run:      emit(zshTemplate),
			},
			{
				Name:     "fish",
				Summary:  "Print fish completion script to stdout",
				Usage:    "burrow completion fish",
				Examples: []string{"burrow completion fish > ~/.config/fish/completions/burrow.fish"},
				Run:      emit(fishTemplate),
			},
			{
				Name:     "powershell",
				Summary:  "Print PowerShell completion script to stdout",
				Usage:    "burrow completion powershell",
				Examples: []string{"burrow completion powershell | Out-String | Invoke-Expression"},
				Run:      emit(powershellTemplate),
			},
		},
	}
}

// internalCompleteCommand returns the hidden `__complete` subcommand
// (D-03). Hidden:true keeps it out of `burrow --help` (D-07) while
// remaining fully routable so shell scripts can call
// `burrow __complete endpoints` lazily at TAB time.
//
// The single child `endpoints` is offline by construction (D-06):
// it ONLY uses contracts.Resolve and never touches a.HTTP or
// deps.Creds. A caller-private *sync.Once is passed to Resolve so the
// bundled-fallback notice never reaches stderr (D-04).
func internalCompleteCommand(a *App, deps appDeps) *cli.Command {
	return &cli.Command{
		Name:    "__complete",
		Summary: "Internal completion helper (do not invoke directly)",
		Usage:   "burrow __complete <subcommand>",
		Hidden:  true,
		Subcommands: []*cli.Command{
			{
				Name:    "endpoints",
				Summary: "List all endpoint paths from the active contract (one per line)",
				Usage:   "burrow __complete endpoints",
				Examples: []string{
					"burrow __complete endpoints",
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args: %v", args)}
					}

					// D-04 + D-06: caller-private Once + Stderr=io.Discard
					// guarantee zero stderr writes from Resolve. Belt-and-
					// suspenders against any future Resolve change.
					contract, _, err := contracts.Resolve(contracts.ResolveOpts{
						Env:        a.Env,
						ConfigDir:  deps.Config.Dir,
						NoticeOnce: &sync.Once{},
						Stderr:     io.Discard,
					})
					if err != nil {
						return fmt.Errorf("__complete endpoints: %w", err)
					}

					// Stable ordering: sort paths alphabetically so
					// shell completions don't shuffle between runs.
					// Placeholders ({paramName}) are preserved verbatim
					// (D-05) — no string mutation anywhere on Path.
					paths := make([]string, 0, len(contract.Endpoints))
					for _, ep := range contract.Endpoints {
						paths = append(paths, ep.Path)
					}
					sort.Strings(paths)

					for _, p := range paths {
						if _, err := fmt.Fprintln(a.Out, p); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	}
}
