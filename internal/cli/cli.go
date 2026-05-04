package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
)

const (
	ExitOK    = 0
	ExitUsage = 2
	ExitError = 1
)

type ExitCodeError struct {
	Code int
	Err  error
}

func (e ExitCodeError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("exit %d", e.Code)
	}
	return e.Err.Error()
}

func (e ExitCodeError) Unwrap() error { return e.Err }

type Command struct {
	Name        string
	Aliases     []string
	Summary     string
	Usage       string
	Examples    []string // UX-07 — concrete invocations rendered in --help.
	Flags       func(fs *flag.FlagSet)
	Run         func(ctx context.Context, args []string) error
	Subcommands []*Command
	// Hidden suppresses this command from `burrow --help` output (both
	// grouped sections and the Other fallback). The command remains
	// fully routable via `burrow <name>`. Used for internal helpers
	// like `__complete` (D-07).
	Hidden bool
}

type Runner struct {
	Name    string
	Summary string

	Version string

	Out io.Writer
	Err io.Writer

	Commands  []*Command
	ExtraHelp func(w io.Writer)
}

func (r Runner) Run(ctx context.Context, args []string) int {
	if r.Out == nil {
		r.Out = io.Discard
	}
	if r.Err == nil {
		r.Err = io.Discard
	}

	global, rest, showHelp, showVersion, code := r.parseGlobal(args)
	_ = global
	if code != ExitOK {
		return code
	}
	if showVersion {
		r.printVersion()
		return ExitOK
	}
	if showHelp || len(rest) == 0 {
		r.printRootHelp()
		return ExitOK
	}

	cmdName := rest[0]
	cmd := r.findCommand(r.Commands, cmdName)
	if cmd == nil {
		_, _ = fmt.Fprintf(r.Err, "%s: unknown command %q\n\n", r.Name, cmdName)
		r.printRootHelp()
		return ExitUsage
	}

	if err := r.runCommand(ctx, cmd, rest[1:]); err != nil {
		return r.handleError(err)
	}
	return ExitOK
}

func (r Runner) parseGlobal(args []string) (fs *flag.FlagSet, rest []string, help bool, version bool, code int) {
	fs = flag.NewFlagSet(r.Name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&help, "help", false, "Show help")
	fs.BoolVar(&help, "h", false, "Show help (shorthand)")
	fs.BoolVar(&version, "version", false, "Show version")

	rest = args
	for len(rest) > 0 && strings.HasPrefix(rest[0], "-") {
		if err := fs.Parse(rest); err != nil {
			_, _ = fmt.Fprintf(r.Err, "%s: %v\n", r.Name, err)
			return fs, nil, false, false, ExitUsage
		}
		rest = fs.Args()
		break
	}
	return fs, rest, help, version, ExitOK
}

func (r Runner) runCommand(ctx context.Context, cmd *Command, args []string) error {
	fs := flag.NewFlagSet(cmd.Name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	help := false
	fs.BoolVar(&help, "help", false, "Show help")
	fs.BoolVar(&help, "h", false, "Show help (shorthand)")

	if cmd.Flags != nil {
		cmd.Flags(fs)
	}

	var rest []string
	if len(cmd.Subcommands) > 0 {
		if err := fs.Parse(args); err != nil {
			return ExitCodeError{Code: ExitUsage, Err: err}
		}
		rest = fs.Args()
	} else {
		var err error
		rest, err = parseInterspersed(fs, args)
		if err != nil {
			return ExitCodeError{Code: ExitUsage, Err: err}
		}
	}

	if help {
		r.printCommandHelp(cmd)
		return ExitCodeError{Code: ExitOK}
	}

	if len(rest) > 0 && len(cmd.Subcommands) > 0 {
		sub := r.findCommand(cmd.Subcommands, rest[0])
		if sub != nil {
			return r.runCommand(ctx, sub, rest[1:])
		}
	}

	if cmd.Run == nil {
		r.printCommandHelp(cmd)
		return ExitCodeError{Code: ExitOK}
	}
	return cmd.Run(ctx, rest)
}

func (r Runner) handleError(err error) int {
	var exit ExitCodeError
	if ok := asExitCodeError(err, &exit); ok {
		if exit.Code == ExitOK {
			return ExitOK
		}
		if exit.Err != nil {
			_, _ = fmt.Fprintf(r.Err, "%s\n", exit.Err)
		}
		return exit.Code
	}
	_, _ = fmt.Fprintf(r.Err, "%s\n", err)
	return ExitError
}

func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positionals []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if a == "" || a == "-" || !strings.HasPrefix(a, "-") {
			positionals = append(positionals, a)
			continue
		}

		name, value, hasValue := splitFlagToken(a)
		if name == "" {
			positionals = append(positionals, a)
			continue
		}

		f := fs.Lookup(name)
		if f == nil {
			return nil, fmt.Errorf("unknown flag %q", a)
		}

		if hasValue {
			if err := fs.Set(name, value); err != nil {
				return nil, err
			}
			continue
		}

		if isBoolFlag(f) {
			if err := fs.Set(name, "true"); err != nil {
				return nil, err
			}
			continue
		}

		if i+1 >= len(args) {
			return nil, fmt.Errorf("flag %q needs a value", a)
		}
		i++
		if err := fs.Set(name, args[i]); err != nil {
			return nil, err
		}
	}
	return positionals, nil
}

func splitFlagToken(a string) (name string, value string, hasValue bool) {
	s := strings.TrimLeft(a, "-")
	if s == "" {
		return "", "", false
	}
	if strings.Contains(s, "=") {
		parts := strings.SplitN(s, "=", 2)
		return parts[0], parts[1], true
	}
	return s, "", false
}

func isBoolFlag(f *flag.Flag) bool {
	type boolFlag interface{ IsBoolFlag() bool }
	v, ok := f.Value.(boolFlag)
	return ok && v.IsBoolFlag()
}

func asExitCodeError(err error, target *ExitCodeError) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(ExitCodeError); ok {
		*target = e
		return true
	}
	if e, ok := err.(*ExitCodeError); ok {
		*target = *e
		return true
	}
	type unwrapper interface{ Unwrap() error }
	if u, ok := err.(unwrapper); ok {
		return asExitCodeError(u.Unwrap(), target)
	}
	return false
}

func (r Runner) findCommand(cmds []*Command, name string) *Command {
	for _, c := range cmds {
		if c == nil {
			continue
		}
		if c.Name == name {
			return c
		}
		for _, a := range c.Aliases {
			if a == name {
				return c
			}
		}
	}
	return nil
}

func (r Runner) printVersion() {
	v := r.Version
	if v == "" {
		v = "dev"
	}
	_, _ = fmt.Fprintf(r.Out, "%s %s\n", r.Name, v)
}

// rootHelpGroups defines the static area groupings used when rendering
// `burrow --help` (UX-07). Commands not assigned to any group fall back
// to an "Other" section, which protects future additions like
// `completion` from silently disappearing from the help output.
type rootHelpGroup struct {
	Name     string
	Commands []string
}

var rootHelpGroups = []rootHelpGroup{
	{"Authentication", []string{"auth"}},
	{"API Calls", []string{"api", "endpoints"}},
	{"Contracts", []string{"contracts", "scrape"}},
	{"Diagnostics", []string{"doctor", "version"}},
	{"Configuration", []string{"config"}},
}

func (r Runner) printRootHelp() {
	_, _ = fmt.Fprintf(r.Out, "%s - %s\n\n", r.Name, r.Summary)
	_, _ = fmt.Fprintf(r.Out, "Usage:\n  %s [--help] [--version] <command> [<args>]\n\n", r.Name)

	byName := make(map[string]*Command, len(r.Commands))
	for _, c := range r.Commands {
		if c == nil {
			continue
		}
		byName[c.Name] = c
	}

	placed := make(map[string]bool, len(byName))
	for _, g := range rootHelpGroups {
		var present []*Command
		for _, n := range g.Commands {
			c, ok := byName[n]
			if !ok {
				continue
			}
			placed[n] = true
			if c.Hidden {
				continue // routable but suppressed from --help (D-07)
			}
			present = append(present, c)
		}
		if len(present) == 0 {
			continue
		}
		_, _ = fmt.Fprintf(r.Out, "%s:\n", g.Name)
		for _, c := range present {
			_, _ = fmt.Fprintf(r.Out, "  %-12s %s\n", c.Name, c.Summary)
		}
		_, _ = fmt.Fprintln(r.Out)
	}

	// Fallback: any command not assigned to a group renders under "Other".
	var leftover []*Command
	for _, c := range r.Commands {
		if c == nil || placed[c.Name] || c.Hidden {
			continue
		}
		leftover = append(leftover, c)
	}
	if len(leftover) > 0 {
		sort.Slice(leftover, func(i, j int) bool { return leftover[i].Name < leftover[j].Name })
		_, _ = fmt.Fprintln(r.Out, "Other:")
		for _, c := range leftover {
			_, _ = fmt.Fprintf(r.Out, "  %-12s %s\n", c.Name, c.Summary)
		}
		_, _ = fmt.Fprintln(r.Out)
	}

	_, _ = fmt.Fprintf(r.Out, "Run \"%s <command> --help\" for details.\n", r.Name)
	if r.ExtraHelp != nil {
		_, _ = fmt.Fprintln(r.Out)
		r.ExtraHelp(r.Out)
	}
}

func (r Runner) printCommandHelp(cmd *Command) {
	usage := cmd.Usage
	if usage == "" {
		usage = r.Name + " " + cmd.Name
	}
	_, _ = fmt.Fprintf(r.Out, "%s\n\nUsage:\n  %s\n\n", cmd.Summary, usage)

	if len(cmd.Subcommands) > 0 {
		_, _ = fmt.Fprintf(r.Out, "Subcommands:\n")
		subs := append([]*Command(nil), cmd.Subcommands...)
		sort.Slice(subs, func(i, j int) bool { return subs[i].Name < subs[j].Name })
		for _, s := range subs {
			_, _ = fmt.Fprintf(r.Out, "  %-12s %s\n", s.Name, s.Summary)
		}
		_, _ = fmt.Fprintln(r.Out)
	}

	fs := flag.NewFlagSet(cmd.Name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	help := false
	fs.BoolVar(&help, "help", false, "Show help")
	fs.BoolVar(&help, "h", false, "Show help (shorthand)")
	if cmd.Flags != nil {
		cmd.Flags(fs)
	}
	if hasFlags(fs) {
		_, _ = fmt.Fprintf(r.Out, "Flags:\n")
		printDefaults(r.Out, fs)
	}

	if len(cmd.Examples) > 0 {
		_, _ = fmt.Fprintln(r.Out)
		_, _ = fmt.Fprintln(r.Out, "Examples:")
		for _, ex := range cmd.Examples {
			_, _ = fmt.Fprintf(r.Out, "  %s\n", ex)
		}
	}
}

func hasFlags(fs *flag.FlagSet) bool {
	any := false
	fs.VisitAll(func(f *flag.Flag) {
		if f.Name == "help" || f.Name == "h" {
			return
		}
		any = true
	})
	return any
}

func printDefaults(w io.Writer, fs *flag.FlagSet) {
	var lines []string
	fs.VisitAll(func(f *flag.Flag) {
		if f.Name == "help" || f.Name == "h" {
			return
		}
		def := f.DefValue
		if def != "" && def != "0" && def != "false" {
			lines = append(lines, fmt.Sprintf("  --%-14s %s (default %q)", f.Name, f.Usage, def))
			return
		}
		lines = append(lines, fmt.Sprintf("  --%-14s %s", f.Name, f.Usage))
	})
	sort.Strings(lines)
	for _, l := range lines {
		_, _ = fmt.Fprintln(w, l)
	}
}
