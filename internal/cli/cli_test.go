package cli

import (
	"bytes"
	"context"
	"flag"
	"testing"
)

func TestRunner_PrintsHelpWhenNoArgs(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	var errBuf bytes.Buffer
	r := Runner{
		Name:    "burrow",
		Summary: "test",
		Out:     &out,
		Err:     &errBuf,
		Commands: []*Command{
			{Name: "ok", Summary: "ok", Run: func(ctx context.Context, args []string) error { return nil }},
		},
	}

	code := r.Run(context.Background(), nil)
	if code != ExitOK {
		t.Fatalf("expected ExitOK, got %d", code)
	}
	if !bytes.Contains(out.Bytes(), []byte("Usage:")) {
		t.Fatalf("expected help output, got: %s", out.String())
	}
}

func TestRunner_UnknownCommand(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	var errBuf bytes.Buffer
	r := Runner{
		Name:    "burrow",
		Summary: "test",
		Out:     &out,
		Err:     &errBuf,
	}

	code := r.Run(context.Background(), []string{"nope"})
	if code != ExitUsage {
		t.Fatalf("expected ExitUsage, got %d", code)
	}
	if !bytes.Contains(errBuf.Bytes(), []byte("unknown command")) {
		t.Fatalf("expected unknown command error, got: %s", errBuf.String())
	}
}

func TestRunner_Version(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	r := Runner{
		Name:    "burrow",
		Summary: "test",
		Out:     &out,
		Version: "1.2.3",
	}

	code := r.Run(context.Background(), []string{"--version"})
	if code != ExitOK {
		t.Fatalf("expected ExitOK, got %d", code)
	}
	if got := out.String(); got != "burrow 1.2.3\n" {
		t.Fatalf("unexpected version output: %q", got)
	}
}

func TestRunner_Subcommand(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	r := Runner{
		Name:    "burrow",
		Summary: "test",
		Out:     &out,
		Commands: []*Command{
			{
				Name:    "parent",
				Summary: "parent",
				Subcommands: []*Command{
					{
						Name:    "child",
						Summary: "child",
						Run: func(ctx context.Context, args []string) error {
							_, _ = out.WriteString("child\n")
							return nil
						},
					},
				},
			},
		},
	}

	code := r.Run(context.Background(), []string{"parent", "child"})
	if code != ExitOK {
		t.Fatalf("expected ExitOK, got %d", code)
	}
	if got := out.String(); got != "child\n" {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestRunner_InterspersedFlagsForLeafCommands(t *testing.T) {
	t.Parallel()

	var gotName string

	var out bytes.Buffer
	r := Runner{
		Name:    "burrow",
		Summary: "test",
		Out:     &out,
		Commands: []*Command{
			{
				Name:    "leaf",
				Summary: "leaf",
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&gotName, "name", "", "name")
				},
				Run: func(ctx context.Context, args []string) error {
					if len(args) != 1 || args[0] != "pos" {
						t.Fatalf("unexpected args: %#v", args)
					}
					_, _ = out.WriteString(gotName)
					return nil
				},
			},
		},
	}

	code := r.Run(context.Background(), []string{"leaf", "pos", "--name", "x"})
	if code != ExitOK {
		t.Fatalf("expected ExitOK, got %d", code)
	}
	if gotName != "x" {
		t.Fatalf("expected flag to parse, got %q", gotName)
	}
	if got := out.String(); got != "x" {
		t.Fatalf("unexpected output: %q", got)
	}
}

// TestRunner_HiddenCommandNotInRootHelp pins D-07: a Command with
// Hidden:true is filtered from `printRootHelp` (both grouped sections
// and the Other fallback). Visible commands still render.
func TestRunner_HiddenCommandNotInRootHelp(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	var errBuf bytes.Buffer
	r := Runner{
		Name:    "burrow",
		Summary: "test",
		Out:     &out,
		Err:     &errBuf,
		Commands: []*Command{
			{Name: "visible", Summary: "visible-cmd", Run: func(ctx context.Context, args []string) error { return nil }},
			{Name: "__hidden", Summary: "hidden-cmd", Hidden: true, Run: func(ctx context.Context, args []string) error { return nil }},
		},
	}

	code := r.Run(context.Background(), []string{"--help"})
	if code != ExitOK {
		t.Fatalf("expected ExitOK, got %d", code)
	}
	got := out.String()
	if !bytes.Contains(out.Bytes(), []byte("visible")) {
		t.Fatalf("expected visible command in help, got: %s", got)
	}
	if bytes.Contains(out.Bytes(), []byte("__hidden")) {
		t.Fatalf("D-07: hidden command must NOT appear in root help, got: %s", got)
	}
}

// TestRunner_HiddenCommandStillRoutable pins D-07 second half: Hidden
// only suppresses the help listing; the command must still be reachable
// via `burrow <name>` dispatch.
func TestRunner_HiddenCommandStillRoutable(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	var errBuf bytes.Buffer
	r := Runner{
		Name:    "burrow",
		Summary: "test",
		Out:     &out,
		Err:     &errBuf,
		Commands: []*Command{
			{
				Name:    "__hidden",
				Summary: "hidden-cmd",
				Hidden:  true,
				Run: func(ctx context.Context, args []string) error {
					_, _ = out.WriteString("ok")
					return nil
				},
			},
		},
	}

	code := r.Run(context.Background(), []string{"__hidden"})
	if code != ExitOK {
		t.Fatalf("expected ExitOK, got %d (stderr=%s)", code, errBuf.String())
	}
	if got := out.String(); !bytes.Contains([]byte(got), []byte("ok")) {
		t.Fatalf("expected hidden command to run, got %q", got)
	}
}
