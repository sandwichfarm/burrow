package burrow

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/sandwich/burrow/internal/cli"
)

// newHelpTestApp constructs an App suitable for help-output assertions.
// All I/O is captured via bytes.Buffer; Env returns empty so credential
// store selection picks the file-store fallback (no OS-level prompts).
func newHelpTestApp(out *bytes.Buffer, errBuf *bytes.Buffer) *App {
	a := NewApp(BuildInfo{Version: "test", Commit: "deadbeef", Date: "2026-05-04T00:00:00Z"})
	a.Out = out
	a.Err = errBuf
	a.In = bytes.NewReader(nil)
	a.Now = func() time.Time { return time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC) }
	a.Env = func(string) string { return "" }
	return a
}

// walkLeafCommands returns every leaf cli.Command (where Run != nil) in
// the App's command tree. Subcommand parents are NOT considered leaves.
func walkLeafCommands(cmds []*cli.Command) []*cli.Command {
	var out []*cli.Command
	for _, c := range cmds {
		if c == nil {
			continue
		}
		if len(c.Subcommands) > 0 {
			out = append(out, walkLeafCommands(c.Subcommands)...)
			continue
		}
		if c.Run != nil {
			out = append(out, c)
		}
	}
	return out
}

// commandTreeForApp mirrors App.Run's command construction so tests can
// inspect the tree without invoking it. Keep in sync with app.go.
func commandTreeForApp(a *App) []*cli.Command {
	deps, err := a.initDeps()
	if err != nil {
		return nil
	}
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

// TestHelp_AllLeafCommandsHaveExamples: every leaf cli.Command in the
// burrow command tree must declare at least one Examples entry. Pins
// UX-07 — every command's --help must include at least one example.
func TestHelp_AllLeafCommandsHaveExamples(t *testing.T) {
	t.Parallel()

	var out, errBuf bytes.Buffer
	a := newHelpTestApp(&out, &errBuf)
	tree := commandTreeForApp(a)
	if len(tree) == 0 {
		t.Fatalf("commandTreeForApp returned empty tree")
	}

	leaves := walkLeafCommands(tree)
	if len(leaves) < 12 {
		t.Fatalf("expected at least 12 leaf commands, got %d", len(leaves))
	}

	var missing []string
	for _, c := range leaves {
		if len(c.Examples) == 0 {
			missing = append(missing, c.Name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("leaf commands missing Examples: %v", missing)
	}
}

// TestHelp_ExamplesRenderedInHelpOutput: running
// `burrow endpoints list --help` outputs an "Examples:" section
// followed by at least one indented example line. Pins UX-07 render
// hook in cli.printCommandHelp.
func TestHelp_ExamplesRenderedInHelpOutput(t *testing.T) {
	t.Parallel()

	var out, errBuf bytes.Buffer
	a := newHelpTestApp(&out, &errBuf)
	code := a.Run(context.Background(), []string{"endpoints", "list", "--help"})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%s)", code, errBuf.String())
	}
	got := out.String()
	if !strings.Contains(got, "Examples:") {
		t.Fatalf("expected 'Examples:' section in help output, got:\n%s", got)
	}
	// At least one indented "  burrow " line must follow Examples:.
	idx := strings.Index(got, "Examples:")
	if idx < 0 {
		t.Fatalf("Examples: not found")
	}
	tail := got[idx:]
	if !strings.Contains(tail, "\n  burrow ") {
		t.Fatalf("expected at least one indented '  burrow ' example after 'Examples:'\ntail=%q", tail)
	}
}

// TestRootHelp_GroupedByArea: `burrow --help` groups subcommands by area
// headings. Each command appears under exactly one group. Pins UX-07
// root-help organization.
func TestRootHelp_GroupedByArea(t *testing.T) {
	t.Parallel()

	var out, errBuf bytes.Buffer
	a := newHelpTestApp(&out, &errBuf)
	code := a.Run(context.Background(), []string{"--help"})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%s)", code, errBuf.String())
	}
	got := out.String()

	wantHeadings := []string{
		"Authentication:",
		"API Calls:",
		"Contracts:",
		"Diagnostics:",
		"Configuration:",
	}
	for _, h := range wantHeadings {
		if !strings.Contains(got, h) {
			t.Fatalf("expected heading %q in root help, got:\n%s", h, got)
		}
	}

	// Headings must appear in order, and `auth` must appear under
	// Authentication: — i.e. between Authentication: and the next heading.
	authIdx := strings.Index(got, "Authentication:")
	apiIdx := strings.Index(got, "API Calls:")
	if authIdx < 0 || apiIdx < 0 || authIdx >= apiIdx {
		t.Fatalf("expected Authentication: before API Calls:, got auth=%d api=%d", authIdx, apiIdx)
	}
	authSection := got[authIdx:apiIdx]
	if !strings.Contains(authSection, "auth ") && !strings.Contains(authSection, "auth\t") && !strings.Contains(authSection, "  auth") {
		t.Fatalf("expected 'auth' under Authentication: section, got:\n%s", authSection)
	}

	// `api` and `endpoints` belong under API Calls:.
	contractsIdx := strings.Index(got, "Contracts:")
	if contractsIdx < apiIdx {
		t.Fatalf("expected API Calls: before Contracts:, got api=%d contracts=%d", apiIdx, contractsIdx)
	}
	apiSection := got[apiIdx:contractsIdx]
	if !strings.Contains(apiSection, "  api") {
		t.Fatalf("expected 'api' under API Calls:, got:\n%s", apiSection)
	}
	if !strings.Contains(apiSection, "  endpoints") {
		t.Fatalf("expected 'endpoints' under API Calls:, got:\n%s", apiSection)
	}
}
