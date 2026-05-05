// Command burrow-manpages generates the man/man1/burrow.1 roff manpage
// from the burrow CLI command tree.
//
// This binary is BUILD-TIME ONLY. It is never shipped to end users; it
// is invoked by the `make manpages` Makefile target and (in Plan 09) by
// goreleaser as a pre-build hook. The runtime cmd/burrow closure stays
// stdlib + golang.org/x/net only — verified via
// `go list -deps ./cmd/burrow | grep muesli` returning 0.
//
// Output is roff source written to stdout. Callers redirect to
// `man/man1/burrow.1`. Output is byte-deterministic across runs:
//   - Build/version metadata is fixed (Version="1.0.0", Date="2026-05-05")
//   - The roff title heading timestamp is injected via a wrapper Builder
//     that intercepts mango's `time.Now()` call inside ManPage.Build().
//
// Idempotency matters because Plan 09's goreleaser pre-build hook can
// run `make manpages` repeatedly during release; non-deterministic output
// would create dirty git diffs and break reproducible-build claims.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/muesli/mango"
	"github.com/muesli/roff"
	"github.com/sandwich/burrow/internal/burrow"
	"github.com/sandwich/burrow/internal/cli"
)

const (
	progName    = "burrow"
	progSummary = "Bunny.net CLI"
	manSection  = uint(1)

	// fixedDate is the manpage timestamp baked into the roff title heading.
	// Pinning a literal date instead of time.Now() keeps `make manpages`
	// output byte-identical run-to-run (idempotency requirement: REL-07).
	// Bumped manually at v1 tag time; a stale date is harmless.
	fixedDate = "2026-05-05"

	// fixedVersion is the BuildInfo.Version stamped onto the manpage's
	// example shell snippets and footer. The actual binary version is
	// injected via ldflags at link time and is independent of this string.
	fixedVersion = "1.0.0"
)

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "burrow-manpages: %v\n", err)
		os.Exit(1)
	}
}

func run(out *os.File) error {
	app := burrow.NewApp(burrow.BuildInfo{
		Version: fixedVersion,
		Commit:  "manpage",
		Date:    fixedDate,
	})

	doc := mango.NewManPage(manSection, progName, progSummary).
		WithLongDescription(longDescription()).
		WithSection("Environment Variables", envVarsSection()).
		WithSection("Files", filesSection()).
		WithSection("Reporting Bugs", reportingBugsSection()).
		WithSection("See Also", "cosign(1), goreleaser(1), bunny.net(7)").
		WithSection("Author", "sandwich <sandwich.farm@protonmail.com>").
		WithSection("Copyright", "Copyright (C) 2026 sandwich. Released under the MIT License.")

	// Walk the burrow CLI tree (top-level + one level of subcommands)
	// and register each as a mango.Command on the manpage root. Hidden
	// commands (e.g., `__complete`) are filtered: they are routable but
	// must not appear in user-facing documentation.
	for _, c := range app.Commands() {
		if c == nil || c.Hidden {
			continue
		}
		if err := doc.Root.AddCommand(toMangoCommand(c)); err != nil {
			return fmt.Errorf("register %q: %w", c.Name, err)
		}
	}

	// Emit roff. The fixedTimeBuilder wrapper replaces mango's internal
	// time.Now() call (mango.go:216) with our pinned date so output is
	// deterministic across runs.
	parsed, err := time.Parse("2006-01-02", fixedDate)
	if err != nil {
		return fmt.Errorf("parse fixed date: %w", err)
	}
	builder := &fixedTimeBuilder{Document: roff.NewDocument(), fixedTime: parsed}

	rendered := doc.Build(builder)
	if _, err := fmt.Fprint(out, rendered); err != nil {
		return fmt.Errorf("write roff: %w", err)
	}
	return nil
}

// toMangoCommand converts a burrow cli.Command into a mango.Command,
// preserving Name, Summary (mango.Short), Usage, and Examples, plus any
// non-hidden subcommands one level deep. The burrow CLI tree is
// effectively two-level (`burrow contracts init`, `burrow scrape sitemap`,
// etc.); deeper nesting is not used today and would render awkwardly in
// roff regardless.
func toMangoCommand(c *cli.Command) *mango.Command {
	mc := mango.NewCommand(c.Name, c.Summary, c.Usage)
	mc.Example = strings.Join(c.Examples, "\n")
	for _, sc := range c.Subcommands {
		if sc == nil || sc.Hidden {
			continue
		}
		smc := mango.NewCommand(sc.Name, sc.Summary, sc.Usage)
		smc.Example = strings.Join(sc.Examples, "\n")
		// Best-effort: AddCommand only fails on duplicate names, which
		// would already be a CLI bug surfaced by the test suite.
		_ = mc.AddCommand(smc)
	}
	return mc
}

// fixedTimeBuilder wraps roff.Document and intercepts Heading() to use a
// pinned timestamp instead of the real-time clock. mango.ManPage.Build
// calls w.Heading(... time.Now()) at line 216 of mango.go; this wrapper
// substitutes our fixed time, making the rendered roff byte-identical
// across runs.
type fixedTimeBuilder struct {
	*roff.Document
	fixedTime time.Time
}

func (b *fixedTimeBuilder) Heading(section uint, title, description string, _ time.Time) {
	b.Document.Heading(section, title, description, b.fixedTime)
}

func longDescription() string {
	return strings.TrimSpace(`
burrow is a public, open-source command-line tool for the Bunny.net
platform. It provides typed, contract-driven endpoint invocation
alongside a generic API caller, with secure credential storage,
structured output formats (json/yaml/table/tsv), and shell completions
for bash/zsh/fish/PowerShell. Configuration lives under
$BURROW_CONFIG_DIR (typically ~/.config/burrow); credentials are stored
in OS-native secure storage where available and fall back to a plaintext
file with a clear warning.
`)
}

func envVarsSection() string {
	return strings.TrimSpace(`
BUNNY_API_KEY: Bunny.net API key. Optional; burrow prompts via 'auth login' if unset.

BURROW_CONFIG_DIR: Override the config directory (default $HOME/.config/burrow on Linux/macOS).

BURROW_CREDENTIAL_STORE: Force a specific credential store: keychain, secret-tool, pass, registry, or file.

BURROW_BASE_URL: Override the default Bunny.net API base URL (default https://api.bunny.net).

BURROW_STREAM_BASE_URL: Override the Stream service base URL (default https://video.bunnycdn.com).

BURROW_STORAGE_BASE_URL: Override the Storage service base URL.

BURROW_LLM_ANALYZER: Optional path to an external analyzer executable used by 'burrow scrape run'.

BURROW_CONTRACT_PATH: Path to a contract.json file (overrides config-dir lookup; bundled fallback applies if unset).

BURROW_MAX_RESPONSE_SIZE: Maximum bytes a single HTTP response body will be read (positive int64; default 100 MB).

NO_COLOR: When set (any value), disables ANSI color in human-readable output.

CI / GITHUB_ACTIONS: When set to true, burrow auto-skips the macOS Keychain credential store.
`)
}

func filesSection() string {
	return strings.TrimSpace(`
$BURROW_CONFIG_DIR/config.json: JSON config file (currently holds optional base_url override).

$BURROW_CONFIG_DIR/credentials.json: File-store credentials (only used when no native OS credential store is available).

$BURROW_CONFIG_DIR/scrape-queue.json: Persistent queue used by 'burrow scrape enqueue / sitemap / run'.
`)
}

func reportingBugsSection() string {
	return strings.TrimSpace(`
Issues: https://github.com/sandwich/burrow/issues

Security advisories: https://github.com/sandwich/burrow/security/advisories/new
`)
}
