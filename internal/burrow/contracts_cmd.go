package burrow

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/contracts"
	"github.com/sandwich/burrow/internal/httputil"
	"github.com/sandwich/burrow/internal/openapi"
	"github.com/sandwich/burrow/internal/readme"
)

// contractsValidateReport is the structured payload `contracts validate
// --output json|yaml|tsv` emits. JSON tags drive the field names; YAML
// inherits via JSON round-trip in the formatter.
type contractsValidateReport struct {
	OK        bool   `json:"ok"`
	Error     string `json:"error,omitempty"`
	Endpoints int    `json:"endpoints"`
}

// contractsResolveOnce gates the one-time bundled-fallback stderr notice
// for the read-only contracts subcommands (show, validate). Sync, init,
// and import-openapi keep contracts.Load because they target a specific
// on-disk path (writes); the bundled fallback would be incorrect there.
var contractsResolveOnce sync.Once

func contractsCommand(a *App, deps appDeps) *cli.Command {
	defaultPath := defaultContractPath(a, deps)

	var showPath string
	var showJSON bool
	var showOutput string

	var validatePath string
	var validateOutput string

	var initPath string
	var initForce bool

	var importPath string
	var importFile string
	var importURL string
	var importDocsURL string

	var syncPath string
	var syncHubURL string
	var syncTimeout time.Duration

	return &cli.Command{
		Name:    "contracts",
		Summary: "Manage local API contracts (for 100% API coverage)",
		Subcommands: []*cli.Command{
			{
				Name:    "show",
				Summary: "Print contract (or summary)",
				Usage:   "burrow contracts show [--path <file>] [--json]",
				Examples: []string{
					"burrow contracts show",
					"burrow contracts show --json",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&showPath, "path", "", "Contract file path (overrides resolution chain)")
					fs.BoolVar(&showJSON, "json", false, "Print full contract JSON (deprecated: use --output json)")
					fs.StringVar(&showOutput, "output", "", "Output format: json|yaml|table|tsv (default human summary)")
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					resolveOpts := contracts.ResolveOpts{
						FlagPath:   showPath,
						Env:        a.Env,
						ConfigDir:  deps.Config.Dir,
						Stderr:     a.Err,
						NoticeOnce: &contractsResolveOnce,
					}
					c, source, err := contracts.Resolve(resolveOpts)
					if err != nil {
						return err
					}
					name := resolveOutputName(showOutput, showJSON, "table")
					// JSON/YAML/TSV: hand the entire Contract to the
					// formatter (snake_case JSON tags drive field names).
					if name == "json" || name == "yaml" || name == "tsv" {
						return formatRead(a, name, c)
					}
					// "table" / default: preserve the existing human path
					// verbatim — a Contract doesn't fit a row-grid model
					// cleanly and the existing layout is well-tested.
					var displayPath string
					if source == contracts.SourceEmbedded {
						displayPath = "(bundled)"
					} else {
						paths := contracts.SearchedPaths(resolveOpts)
						if len(paths) > 0 {
							displayPath = paths[0]
						} else {
							displayPath = string(source)
						}
					}
					_, _ = fmt.Fprintf(a.Out, "path: %s\n", displayPath)
					_, _ = fmt.Fprintf(a.Out, "version: %d\n", c.Version)
					_, _ = fmt.Fprintf(a.Out, "endpoints: %d\n", len(c.Endpoints))
					_, _ = fmt.Fprintf(a.Out, "sources: %d\n", len(c.Sources))
					return nil
				},
			},
			{
				Name:    "validate",
				Summary: "Validate contract file",
				Usage:   "burrow contracts validate [--path <file>]",
				Examples: []string{
					"burrow contracts validate",
					"burrow contracts validate --path ./my-contract.json",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&validatePath, "path", "", "Contract file path (overrides resolution chain)")
					fs.StringVar(&validateOutput, "output", "", "Output format: json|yaml|table|tsv (default human OK message)")
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					resolveOpts := contracts.ResolveOpts{
						FlagPath:   validatePath,
						Env:        a.Env,
						ConfigDir:  deps.Config.Dir,
						Stderr:     a.Err,
						NoticeOnce: &contractsResolveOnce,
					}
					c, _, err := contracts.Resolve(resolveOpts)
					if err != nil {
						return err
					}
					vErr := contracts.Validate(c)
					name := resolveOutputName(validateOutput, false, "table")
					// Structured paths emit a contractsValidateReport AND
					// preserve the existing exit code semantics: failure
					// returns ExitError so script consumers detect via $? .
					if name == "json" || name == "yaml" || name == "tsv" {
						report := contractsValidateReport{
							OK:        vErr == nil,
							Endpoints: len(c.Endpoints),
						}
						if vErr != nil {
							report.Error = vErr.Error()
						}
						if err := formatRead(a, name, report); err != nil {
							return err
						}
						if vErr != nil {
							return cli.ExitCodeError{Code: cli.ExitError}
						}
						return nil
					}
					if vErr != nil {
						return cli.ExitCodeError{Code: cli.ExitError, Err: vErr}
					}
					_, _ = fmt.Fprintf(a.Out, "OK (%d endpoints)\n", len(c.Endpoints))
					return nil
				},
			},
			{
				Name:    "init",
				Summary: "Create a new empty contract file",
				Usage:   "burrow contracts init [--path <file>] [--force]",
				Examples: []string{
					"burrow contracts init",
					"burrow contracts init --force",
					"burrow contracts init --path ./contract.json",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&initPath, "path", defaultPath, "Contract file path")
					fs.BoolVar(&initForce, "force", false, "Overwrite existing file")
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					if !initForce {
						if _, err := os.Stat(initPath); err == nil {
							return cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("file exists: %s (use --force)", initPath)}
						}
					}
					c := contracts.Default()
					c.UpdatedAt = a.Now().UTC()
					if err := contracts.Save(initPath, c); err != nil {
						return err
					}
					_, _ = fmt.Fprintf(a.Out, "Wrote %s\n", initPath)
					return nil
				},
			},
			{
				Name:    "import-openapi",
				Summary: "Import endpoints from an OpenAPI JSON document (file or URL)",
				Usage:   "burrow contracts import-openapi --path <contract.json> (--file <openapi.json> | --url <openapi.json>)",
				Examples: []string{
					"burrow contracts import-openapi --file ./openapi.json",
					"burrow contracts import-openapi --url https://example.com/spec.json --docs-url https://docs.example.com",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&importPath, "path", defaultPath, "Contract file path to update")
					fs.StringVar(&importFile, "file", "", "OpenAPI JSON file path")
					fs.StringVar(&importURL, "url", "", "OpenAPI JSON URL")
					fs.StringVar(&importDocsURL, "docs-url", "", "Docs URL to attach to imported endpoints (default: --url)")
				},
				Run: func(ctx context.Context, args []string) error {
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					set := 0
					if strings.TrimSpace(importFile) != "" {
						set++
					}
					if strings.TrimSpace(importURL) != "" {
						set++
					}
					if set != 1 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("set exactly one of --file or --url")}
					}

					docURL := strings.TrimSpace(importDocsURL)
					if docURL == "" {
						docURL = strings.TrimSpace(importURL)
					}

					var b []byte
					var err error
					sourceID := ""
					switch {
					case strings.TrimSpace(importFile) != "":
						b, err = os.ReadFile(importFile)
						sourceID = "file:" + importFile
					case strings.TrimSpace(importURL) != "":
						sourceID = importURL
						httpClient := deps.HTTP
						if httpClient == nil {
							httpClient = &http.Client{
								Transport: httputil.NewTransport(httputil.Options{
									Rate: httputil.RateLimitOptions{
										Rate:  httputil.EnvRate(a.Env),
										Burst: httputil.EnvBurst(a.Env),
									},
								}),
							}
						}
						req, err := http.NewRequestWithContext(ctx, http.MethodGet, importURL, nil)
						if err != nil {
							return err
						}
						req.Header.Set("Accept", "application/json")
						resp, err := httpClient.Do(req)
						if err != nil {
							return err
						}
						defer resp.Body.Close()
						if resp.StatusCode >= 400 {
							body, _ := httputil.BoundedRead(resp.Body, 4*1024)
							return cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("fetch %s: %s (%s)", importURL, resp.Status, strings.TrimSpace(string(body)))}
						}
						b, err = httputil.BoundedRead(resp.Body, httputil.MaxBodySize(a.Env))
						if err != nil {
							if errors.Is(err, httputil.ErrTruncated) {
								return cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("fetch %s: %w", importURL, err)}
							}
							return err
						}
					}
					if err != nil {
						return err
					}

					sum := sha256.Sum256(b)
					sha := hex.EncodeToString(sum[:])

					endpoints, err := openapi.ExtractEndpoints(b, docURL)
					if err != nil {
						return cli.ExitCodeError{Code: cli.ExitError, Err: err}
					}

					contract, err := contracts.Load(importPath)
					if err != nil {
						return err
					}
					added, updated := contract.UpsertEndpoints(endpoints)
					contract.UpdatedAt = a.Now().UTC()
					if sourceID != "" {
						contract.UpsertSource(contracts.SourceSpec{
							URL:       sourceID,
							FetchedAt: contract.UpdatedAt,
							SHA256:    sha,
						})
					}

					if err := contracts.Validate(contract); err != nil {
						return cli.ExitCodeError{Code: cli.ExitError, Err: err}
					}
					if err := contracts.Save(importPath, contract); err != nil {
						return err
					}
					_, _ = fmt.Fprintf(a.Out, "Imported %d endpoints (%d added, %d updated)\n", len(endpoints), added, updated)
					_, _ = fmt.Fprintf(a.Out, "Wrote %s\n", importPath)
					return nil
				},
			},
			{
				Name:    "sync",
				Summary: "Sync endpoints from Bunny.net docs (ReadMe SSR props)",
				Usage:   "burrow contracts sync [--path <contract.json>] [--hub-url <url>]",
				Examples: []string{
					"burrow contracts sync",
					"burrow contracts sync --hub-url https://docs.bunny.net/reference/bunnynet-api-overview",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&syncPath, "path", defaultPath, "Contract file path to update")
					fs.StringVar(&syncHubURL, "hub-url", "https://docs.bunny.net/reference/bunnynet-api-overview", "ReadMe hub reference URL to sync from")
					fs.DurationVar(&syncTimeout, "timeout", 60*time.Second, "HTTP timeout")
				},
				Run: func(ctx context.Context, args []string) error {
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}

					hubURL := strings.TrimSpace(syncHubURL)
					if hubURL == "" {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("--hub-url is empty")}
					}

					u, err := url.Parse(hubURL)
					if err != nil {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("parse --hub-url: %w", err)}
					}
					if u.Scheme == "" || u.Host == "" {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("--hub-url must include scheme and host: %q", hubURL)}
					}

					httpClient := deps.HTTP
					if httpClient == nil {
						httpClient = &http.Client{
							Transport: httputil.NewTransport(httputil.Options{
								Rate: httputil.RateLimitOptions{
									Rate:  httputil.EnvRate(a.Env),
									Burst: httputil.EnvBurst(a.Env),
								},
							}),
						}
					}
					if syncTimeout > 0 {
						c := *httpClient
						c.Timeout = syncTimeout

						desired := syncTimeout
						if desired > 0 {
							if c.Transport == nil {
								if dt, ok := http.DefaultTransport.(*http.Transport); ok {
									t := dt.Clone()
									t.TLSHandshakeTimeout = desired
									c.Transport = t
								}
							} else if t, ok := c.Transport.(*http.Transport); ok {
								tt := t.Clone()
								tt.TLSHandshakeTimeout = desired
								c.Transport = tt
							}
						}

						httpClient = &c
					}

					rootHTML, err := fetchURL(ctx, httpClient, a.Env, hubURL)
					if err != nil {
						return err
					}
					rootProps, err := readme.ParseInitialProps(rootHTML)
					if err != nil {
						return cli.ExitCodeError{Code: cli.ExitError, Err: err}
					}
					if rawSSR, errExtract := readme.ExtractRawProps(rootHTML); errExtract == nil {
						if changed, got, errShape := readme.CheckShape(rawSSR); errShape == nil && changed {
							_, _ = fmt.Fprintf(a.Err, "Warning: Bunny docs SSR shape changed (got %s, expected %s) — sync may be incomplete\n", got, readme.ExpectedShapeHash())
						}
					}

					refPrefix := referencePrefix(u.Path)
					apiDefsByURI := make(map[string]readme.APIDefinition, len(rootProps.APIDefinitions))
					for _, d := range rootProps.APIDefinitions {
						if strings.TrimSpace(d.URI) == "" {
							continue
						}
						apiDefsByURI[d.URI] = d
					}

					contract, err := contracts.Load(syncPath)
					if err != nil {
						return err
					}

					var upstreamCollected []contracts.Endpoint
					var upstreamSources []contracts.SourceSpec
					totalImported := 0

					for _, sec := range rootProps.Sidebar {
						overviewURL := hubURL
						if len(sec.Pages) > 0 && strings.TrimSpace(sec.Pages[0].Slug) != "" {
							overviewURL = referenceURL(u, refPrefix, sec.Pages[0].Slug)
						}

						endpointSlug := readme.FindFirstEndpointSlug(sec.Pages)
						if endpointSlug == "" {
							continue
						}

						endpointPageURL := referenceURL(u, refPrefix, endpointSlug)
						pageHTML, err := fetchURL(ctx, httpClient, a.Env, endpointPageURL)
						if err != nil {
							return err
						}
						pageProps, err := readme.ParseInitialProps(pageHTML)
						if err != nil {
							return cli.ExitCodeError{Code: cli.ExitError, Err: err}
						}

						apiURI := strings.TrimSpace(pageProps.Document.API.URI)
						apiDef, hasDef := apiDefsByURI[apiURI]

						var specBytes []byte
						sourceID := ""
						if hasDef && strings.TrimSpace(apiDef.Source.SyncURL) != "" {
							specURL := strings.TrimSpace(apiDef.Source.SyncURL)
							specBytes, err = fetchURL(ctx, httpClient, a.Env, specURL)
							if err != nil {
								return err
							}
							sourceID = specURL
						} else {
							specBytes = pageProps.Document.API.Schema
							sourceID = "readme:ssr-props:" + endpointPageURL
						}

						sum := sha256.Sum256(specBytes)
						sha := hex.EncodeToString(sum[:])

						endpoints, err := openapi.ExtractEndpoints(specBytes, overviewURL)
						if err != nil {
							return cli.ExitCodeError{Code: cli.ExitError, Err: err}
						}

						upstreamCollected = append(upstreamCollected, endpoints...)
						totalImported += len(endpoints)

						if strings.TrimSpace(sourceID) != "" {
							upstreamSources = append(upstreamSources, contracts.SourceSpec{
								URL:       sourceID,
								FetchedAt: a.Now().UTC(),
								SHA256:    sha,
							})
						}
					}

					upstream := contracts.Contract{
						Version:   contracts.CurrentVersion,
						UpdatedAt: a.Now().UTC(),
						Endpoints: upstreamCollected,
						Sources:   upstreamSources,
					}
					merged, report := contracts.Merge(contract, upstream, contracts.MergeOpts{PreserveDeprecated: true})

					for _, ref := range report.UpstreamReplaced {
						_, _ = fmt.Fprintf(a.Err, "Warning: %s %s @ %s changed upstream — local entry replaced\n", ref.Method, ref.Path, ref.BaseURL)
					}
					for _, ref := range report.Deprecated {
						_, _ = fmt.Fprintf(a.Err, "Warning: %s %s @ %s no longer in upstream — marked deprecated\n", ref.Method, ref.Path, ref.BaseURL)
					}

					contract = merged
					contract.UpdatedAt = a.Now().UTC()
					if err := contracts.Validate(contract); err != nil {
						return cli.ExitCodeError{Code: cli.ExitError, Err: err}
					}
					if err := contracts.Save(syncPath, contract); err != nil {
						return err
					}
					totalAdded := len(report.Added)
					totalUpdated := len(report.UpstreamReplaced) + len(report.UndeprecatedAgain)
					_, _ = fmt.Fprintf(a.Out, "Imported %d endpoints (%d added, %d updated)\n", totalImported, totalAdded, totalUpdated)
					_, _ = fmt.Fprintf(a.Out, "Wrote %s\n", syncPath)
					return nil
				},
			},
		},
	}
}

// fetchURL issues a GET against u and returns the response body. Retries are
// handled by the rate-limited / method-gated retry transport installed on
// App.HTTP via httputil.NewTransport (see internal/burrow/app.go); this helper
// no longer wraps a manual retry loop.
func fetchURL(ctx context.Context, httpClient *http.Client, env func(string) string, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "*/*")
	req.Header.Set("User-Agent", "burrow")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := httputil.BoundedRead(resp.Body, 4*1024)
		return nil, cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("fetch %s: %s (%s)", u, resp.Status, strings.TrimSpace(string(body)))}
	}
	body, err := httputil.BoundedRead(resp.Body, httputil.MaxBodySize(env))
	if err != nil {
		if errors.Is(err, httputil.ErrTruncated) {
			return nil, cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("fetch %s: %w", u, err)}
		}
		return nil, err
	}
	return body, nil
}

func referencePrefix(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if i := strings.Index(path, "/reference/"); i >= 0 {
		return path[:i]
	}
	return ""
}

func referenceURL(base *url.URL, prefix string, slug string) string {
	slug = strings.TrimSpace(slug)
	prefix = strings.TrimRight(strings.TrimSpace(prefix), "/")

	u := *base
	u.RawQuery = ""
	u.Fragment = ""
	u.Path = prefix + "/reference/" + url.PathEscape(slug)
	return u.String()
}

func defaultContractPath(a *App, deps appDeps) string {
	if v := strings.TrimSpace(a.Env("BURROW_CONTRACT_PATH")); v != "" {
		return v
	}
	return filepath.Join(deps.Config.Dir, "contract.json")
}
