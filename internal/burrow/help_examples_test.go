package burrow

import "testing"

// TestHelp_AllLeafCommandsHaveExamples: iterate over every leaf
// cli.Command in App.Run's command tree; assert len(cmd.Examples) >= 1.
// Pins UX-07 — every command's --help must include at least one example.
// Asserted in 03-07 once cli.Command grows the Examples field.
func TestHelp_AllLeafCommandsHaveExamples(t *testing.T) {
	t.Skip("PLAN_3-07: implementation pending")
	t.Parallel()
}

// TestHelp_ExamplesRenderedInHelpOutput: running
// `burrow endpoints list --help` outputs an "Examples:" section
// followed by at least one indented example line. Pins UX-07 render
// hook in cli.printCommandHelp. Asserted in 03-07.
func TestHelp_ExamplesRenderedInHelpOutput(t *testing.T) {
	t.Skip("PLAN_3-07: implementation pending")
	t.Parallel()
}

// TestRootHelp_GroupedByArea: `burrow --help` groups subcommands by area
// headings (Authentication, API Calls, Contracts, Diagnostics,
// Configuration). Each command appears under exactly one group. Pins
// UX-07 root-help organization. Asserted in 03-07.
func TestRootHelp_GroupedByArea(t *testing.T) {
	t.Skip("PLAN_3-07: implementation pending")
	t.Parallel()
}
