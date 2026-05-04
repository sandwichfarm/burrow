package burrow

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sandwich/burrow/internal/cli"
)

func authCommand(a *App, deps appDeps) *cli.Command {
	var loginKey string
	var loginFromStdin bool

	return &cli.Command{
		Name:    "auth",
		Summary: "Authenticate and manage credentials",
		Subcommands: []*cli.Command{
			{
				Name:    "login",
				Summary: "Store Bunny.net API key securely",
				Usage:   "burrow auth login",
				Examples: []string{
					"burrow auth login",
					"BUNNY_API_KEY=xyz burrow auth login",
					"burrow auth login --stdin < ./key.txt",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&loginKey, "key", "", "API key (not recommended; use --stdin)")
					fs.BoolVar(&loginFromStdin, "stdin", false, "Read API key from stdin")
				},
				Run: func(ctx context.Context, args []string) error {
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}

					var apiKey string
					switch {
					case strings.TrimSpace(loginKey) != "":
						apiKey = loginKey
					case loginFromStdin:
						b, err := io.ReadAll(a.In)
						if err != nil {
							return err
						}
						apiKey = string(b)
					case strings.TrimSpace(a.Env("BUNNY_API_KEY")) != "":
						apiKey = a.Env("BUNNY_API_KEY")
					default:
						k, err := promptSecret(ctx, a.In, a.Err, a.Exec)
						if err != nil {
							_, _ = fmt.Fprintln(a.Err, "No interactive input available. Use one of:")
							_, _ = fmt.Fprintln(a.Err, "  burrow auth login --key <key>")
							_, _ = fmt.Fprintln(a.Err, "  burrow auth login --stdin < <file-with-key>")
							_, _ = fmt.Fprintln(a.Err, "  BUNNY_API_KEY=... burrow auth login")
							return cli.ExitCodeError{Code: cli.ExitError}
						}
						apiKey = k
					}

					if err := deps.Creds.SetAPIKey(ctx, apiKey); err != nil {
						return err
					}
					storeName := deps.Creds.Store.Name()
					_, _ = fmt.Fprintf(a.Out, "Stored API key in %s\n", storeName)
					if deps.Diagnostics.AutoFellBackToFile {
						_, _ = fmt.Fprintf(a.Err, "Warning: using file credential storage fallback (plaintext) — %s\n", deps.Diagnostics.Reason)
					} else if storeName == "file" {
						// User explicitly forced file store via BURROW_CREDENTIAL_STORE=file.
						// Still note plaintext, but softer — they already know.
						_, _ = fmt.Fprintln(a.Err, "Note: file credential storage selected (plaintext, BURROW_CREDENTIAL_STORE=file).")
					}
					return nil
				},
			},
			{
				Name:    "logout",
				Summary: "Remove stored Bunny.net API key",
				Usage:   "burrow auth logout",
				Examples: []string{
					"burrow auth logout",
				},
				Run: func(ctx context.Context, args []string) error {
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					if err := deps.Creds.DeleteAPIKey(ctx); err != nil {
						return err
					}
					_, _ = fmt.Fprintln(a.Out, "Removed stored API key")
					return nil
				},
			},
			{
				Name:    "status",
				Summary: "Show whether an API key is available",
				Usage:   "burrow auth status",
				Examples: []string{
					"burrow auth status",
				},
				Run: func(ctx context.Context, args []string) error {
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}

					res, err := deps.Creds.ResolveAPIKey(ctx)
					if err != nil {
						_, _ = fmt.Fprintln(a.Out, "API key: not set")
						return cli.ExitCodeError{Code: cli.ExitError}
					}
					_, _ = fmt.Fprintf(a.Out, "API key: set (%s)\n", res.Source)
					return nil
				},
			},
		},
	}
}

func promptSecret(ctx context.Context, in io.Reader, prompt io.Writer, runner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, name string, args []string, stdin io.Reader) (stdout []byte, stderr []byte, err error)
}) (string, error) {
	if tty, ok := in.(*os.File); ok {
		if isTerminal(tty) {
			_, _ = fmt.Fprint(prompt, "Bunny API key: ")
			return readSecretLine(ctx, tty, prompt, runner)
		}
	}

	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", err
	}
	defer tty.Close()

	_, _ = fmt.Fprint(prompt, "Bunny API key: ")
	return readSecretLine(ctx, tty, prompt, runner)
}

func readSecretLine(ctx context.Context, tty *os.File, prompt io.Writer, runner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, name string, args []string, stdin io.Reader) (stdout []byte, stderr []byte, err error)
}) (string, error) {
	sttyAvailable := false
	if runner != nil {
		if _, err := runner.LookPath("stty"); err == nil {
			sttyAvailable = true
		}
	}

	if sttyAvailable {
		_, _, _ = runner.Run(ctx, "stty", []string{"-echo"}, tty)
		defer runner.Run(ctx, "stty", []string{"echo"}, tty)
	}

	br := bufio.NewReader(tty)
	line, err := br.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	if sttyAvailable {
		_, _ = fmt.Fprintln(prompt)
	}
	return strings.TrimSpace(line), nil
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
