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

	r.Commands = []*cli.Command{
		authCommand(a, deps),
		configCommand(a, deps),
		doctorCommand(a, deps),
		apiCommand(a, deps),
		contractsCommand(a, deps),
		endpointsCommand(a, deps),
		scrapeCommand(a, deps),
		versionCommand(a),
	}

	r.ExtraHelp = func(w io.Writer) {
		fmt.Fprintf(w, "Build: %s (%s, %s)\n", a.Build.Version, a.Build.Commit, a.Build.Date)
	}

	return r.Run(ctx, args)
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
