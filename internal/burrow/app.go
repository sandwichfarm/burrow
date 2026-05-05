package burrow

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/config"
	"github.com/sandwich/burrow/internal/credentials"
	"github.com/sandwich/burrow/internal/executil"
	"github.com/sandwich/burrow/internal/httputil"
)

type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

type App struct {
	Build BuildInfo

	Out io.Writer
	Err io.Writer
	In  io.Reader

	Now func() time.Time

	GOOS string
	Env  func(string) string

	UserConfigDir func() (string, error)
	Exec          executil.Runner
	HTTP          *http.Client

	// Debug is set when the global --debug flag is present. App.Run
	// re-wraps App.HTTP.Transport with DebugTransport (outermost) so each
	// on-the-wire attempt logs to App.Err. Set by extractGlobalFlags.
	Debug bool
	// NoColor is set when the global --no-color flag is present. Read by
	// read commands when constructing the table formatter to suppress
	// ANSI bold on header rows regardless of TTY state. Set by
	// extractGlobalFlags.
	NoColor bool
}

func NewApp(build BuildInfo) *App {
	env := os.Getenv
	return &App{
		Build: build,
		Out:   os.Stdout,
		Err:   os.Stderr,
		In:    os.Stdin,
		Now:   time.Now,
		GOOS:  runtime.GOOS,
		Env:   env,

		UserConfigDir: os.UserConfigDir,
		Exec:          executil.OSRunner{},
		HTTP: &http.Client{
			Timeout: 30 * time.Second,
			Transport: httputil.NewTransport(httputil.Options{
				Rate: httputil.RateLimitOptions{
					Rate:  httputil.EnvRate(env),
					Burst: httputil.EnvBurst(env),
				},
				Retry: httputil.RetryOptions{},
			}),
		},
	}
}

func (a *App) Run(ctx context.Context, args []string) int {
	// UX-05/UX-06: extract --debug and --no-color BEFORE subcommand
	// dispatch. They are recognized at any position in the argument list
	// (before, between, or after the subcommand) by stripping them from
	// args here and stashing on the App. Tokens after "--" pass through
	// verbatim — that terminator is part of the existing CLI contract for
	// raw-arg subcommands.
	filtered, debug, noColor := extractGlobalFlags(args)
	a.Debug = debug
	a.NoColor = noColor

	// UX-05: when --debug is set, wrap App.HTTP.Transport with
	// DebugTransport as the OUTERMOST layer so each retry attempt logs
	// independently. Done BEFORE initDeps so deps.HTTP captures the
	// wrapped client (initDeps does deps.HTTP = a.HTTP — see below).
	if a.Debug && a.HTTP != nil {
		base := a.HTTP.Transport
		if base == nil {
			base = http.DefaultTransport
		}
		a.HTTP = &http.Client{
			Transport: &DebugTransport{Base: base, W: a.Err},
			Timeout:   a.HTTP.Timeout,
		}
	}

	deps, err := a.initDeps()
	if err != nil {
		_, _ = fmt.Fprintf(a.Err, "init: %v\n", err)
		return cli.ExitError
	}

	r := cli.Runner{
		Name:    "burrow",
		Summary: "Bunny.net CLI (burrow)",
		Out:     a.Out,
		Err:     a.Err,
		Version: a.Build.Version,
	}

	r.Commands = a.buildCommands(deps)

	r.ExtraHelp = func(w io.Writer) {
		fmt.Fprintf(w, "Build: %s (%s, %s)\n", a.Build.Version, a.Build.Commit, a.Build.Date)
	}

	return r.Run(ctx, filtered)
}

// extractGlobalFlags scans args for --debug and --no-color (recognized
// in any position) and returns (filtered, debug, noColor). The "--"
// terminator is preserved in filtered AND switches the scanner to
// passthrough mode — every subsequent token (including a literal
// "--debug") is appended verbatim. This matches the existing
// parseInterspersed contract in internal/cli/cli.go.
//
// filtered is always non-nil; an empty input produces an empty (not nil)
// slice so reflect.DeepEqual comparisons in tests behave predictably.
func extractGlobalFlags(args []string) (filtered []string, debug bool, noColor bool) {
	filtered = make([]string, 0, len(args))
	passthrough := false
	for _, a := range args {
		if passthrough {
			filtered = append(filtered, a)
			continue
		}
		if a == "--" {
			passthrough = true
			filtered = append(filtered, a)
			continue
		}
		switch a {
		case "--debug":
			debug = true
		case "--no-color":
			noColor = true
		default:
			filtered = append(filtered, a)
		}
	}
	return filtered, debug, noColor
}

// buildCommands constructs the burrow CLI command tree. The deps argument
// is captured by the closures stored on cli.Command.Run/Flags fields; for
// callers that only need to read static metadata (Name, Summary, Usage,
// Examples, Subcommands) — e.g., the manpage generator at
// cmd/burrow-manpages — passing a zero appDeps{} is safe because the
// closures never fire.
func (a *App) buildCommands(deps appDeps) []*cli.Command {
	return []*cli.Command{
		authCommand(a, deps),
		configCommand(a, deps),
		doctorCommand(a, deps),
		apiCommand(a, deps),
		contractsCommand(a, deps),
		endpointsCommand(a, deps),
		scrapeCommand(a, deps),
		versionCommand(a),
		completionCommand(a),
		internalCompleteCommand(a, deps),
	}
}

// Commands returns the burrow CLI command tree for static introspection
// (e.g., manpage generation). Run-time dependencies are zero-valued; the
// returned commands are safe to read for Name/Summary/Usage/Examples but
// MUST NOT have their Run/Flags closures invoked — those will dereference
// uninitialized fields and panic.
func (a *App) Commands() []*cli.Command {
	return a.buildCommands(appDeps{})
}

type appDeps struct {
	Config      config.Manager
	Creds       credentials.Manager
	HTTP        *http.Client
	Diagnostics credentials.Diagnostics
}

func (a *App) initDeps() (appDeps, error) {
	dir := strings.TrimSpace(a.Env("BURROW_CONFIG_DIR"))
	if dir == "" {
		base, err := a.UserConfigDir()
		if err != nil {
			return appDeps{}, err
		}
		dir = filepath.Join(base, config.AppName)
	}

	cfg := config.Manager{Dir: dir}

	store, diag := credentials.SelectStoreWithDiagnostics(credentials.SelectOptions{
		GOOS:      a.GOOS,
		Runner:    a.Exec,
		ConfigDir: dir,
		Env:       a.Env,
	})

	creds := credentials.Manager{
		Store: store,
		Env:   a.Env,
	}

	return appDeps{
		Config:      cfg,
		Creds:       creds,
		HTTP:        a.HTTP,
		Diagnostics: diag,
	}, nil
}
