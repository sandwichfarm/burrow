package burrow

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/sandwich/burrow/internal/bunny"
	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/contracts"
	"github.com/sandwich/burrow/internal/format"
	"github.com/sandwich/burrow/internal/httputil"
)

// endpointTableRow is the Tabler adapter used by `endpoints list` and
// `endpoints resolve` when emitting --output table or --output tsv.
// Renders the 4-column METHOD | PATH | SCOPE | BASE_URL view (per
// CONTEXT.md decision). Unknown values render as "-" so columns stay
// rectangular.
type endpointTableRow struct{ Method, Path, Scope, BaseURL string }

func (e endpointTableRow) Headers() []string { return []string{"METHOD", "PATH", "SCOPE", "BASE_URL"} }
func (e endpointTableRow) Row() []string {
	scope := e.Scope
	if scope == "" {
		scope = "-"
	}
	base := e.BaseURL
	if base == "" {
		base = "-"
	}
	return []string{e.Method, e.Path, scope, base}
}

// resolveOutputName reduces (--output, legacy --json, default) into a
// single canonical formatter name. Used by every read command.
//   - explicit --output wins
//   - else legacy --json sets json
//   - else default (typically "table") wins
func resolveOutputName(outputFlag string, legacyJSON bool, defaultName string) string {
	if outputFlag != "" {
		return outputFlag
	}
	if legacyJSON {
		return "json"
	}
	return defaultName
}

// formatRead is the canonical write path for read commands. It picks
// the formatter by name (with a NoColor + IsTTY check for the table
// case) and writes data to a.Out. Errors fall through to the runner's
// handleError, where ExitCodeError-wrapped usage errors render with
// exit code 2.
func formatRead(a *App, name string, data any) error {
	var f format.Formatter
	if name == "table" {
		color := !a.NoColor && format.IsTTY(a.Out)
		f = format.NewTable(color, 0)
	} else {
		var err error
		f, err = format.For(name)
		if err != nil {
			return cli.ExitCodeError{Code: cli.ExitUsage, Err: err}
		}
	}
	return f.Format(a.Out, data)
}

// endpointTablerSlice converts a []contracts.Endpoint to a
// []format.Tabler ready for the table/tsv formatters. JSON/YAML
// formatters consume the raw []contracts.Endpoint directly so their
// snake_case JSON tags drive the field names.
func endpointTablerSlice(eps []contracts.Endpoint) []format.Tabler {
	rows := make([]format.Tabler, len(eps))
	for i, e := range eps {
		rows[i] = endpointTableRow{Method: e.Method, Path: e.Path, Scope: e.KeyScope, BaseURL: e.BaseURL}
	}
	return rows
}

// endpointsResolveOnce gates the one-time bundled-fallback stderr notice
// emitted by contracts.Resolve when the read commands fall back to the
// embedded contract. Shared across list/resolve/call so a single burrow
// invocation emits the notice at most once even if multiple subcommands
// run in the same process (rare in CLI use; correct for tests).
var endpointsResolveOnce sync.Once

func endpointsCommand(a *App, deps appDeps) *cli.Command {
	var listPath string
	var listMethod string
	var listPrefix string
	var listSearch string
	var listJSON bool
	var listOutput string

	var resolvePath string
	var resolveJSON bool
	var resolveOutput string

	var callContractPath string
	var callBaseURL string
	var callNoAuth bool
	var callVerbose bool
	var callTimeout time.Duration
	var callJSONBody string
	var callBodyFile string
	var callBodyStdin bool
	var callOutPath string
	var callPrettyJSON bool
	var callHeaders stringList
	var callParams stringList
	var callQuery stringList
	var callIgnoreScope bool

	return &cli.Command{
		Name:    "endpoints",
		Summary: "Discover endpoints from the local contract",
		Subcommands: []*cli.Command{
			{
				Name:    "list",
				Summary: "List endpoints in the contract",
				Usage:   "burrow endpoints list [--path <file>] [--method GET] [--prefix /x] [--search text] [--json]",
				Examples: []string{
					"burrow endpoints list",
					"burrow endpoints list --method GET --prefix /pullzone",
					"burrow endpoints list --json | jq '.[].path'",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&listPath, "path", "", "Contract file path (overrides resolution chain)")
					fs.StringVar(&listMethod, "method", "", "Filter by HTTP method")
					fs.StringVar(&listPrefix, "prefix", "", "Filter by path prefix")
					fs.StringVar(&listSearch, "search", "", "Substring match against method/path/docs")
					fs.BoolVar(&listJSON, "json", false, "Print JSON (deprecated: use --output json)")
					fs.StringVar(&listOutput, "output", "", "Output format: json|yaml|table|tsv (default table)")
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}

					resolveOpts := contracts.ResolveOpts{
						FlagPath:   listPath,
						Env:        a.Env,
						ConfigDir:  deps.Config.Dir,
						Stderr:     a.Err,
						NoticeOnce: &endpointsResolveOnce,
					}
					c, _, err := contracts.Resolve(resolveOpts)
					if err != nil {
						return err
					}
					if err := contracts.Validate(c); err != nil {
						return cli.ExitCodeError{Code: cli.ExitError, Err: err}
					}

					eps := filterEndpoints(c.Endpoints, listMethod, listPrefix, listSearch)
					name := resolveOutputName(listOutput, listJSON, "table")

					// JSON/YAML formatters: hand the typed slice directly so
					// snake_case JSON tags drive field names. Force a
					// non-nil empty slice so json.Marshal emits "[]"
					// (not "null") when nothing matched.
					if name == "json" || name == "yaml" {
						if eps == nil {
							eps = []contracts.Endpoint{}
						}
						return formatRead(a, name, eps)
					}
					// Table/TSV: project to the 4-column Tabler view.
					if err := formatRead(a, name, endpointTablerSlice(eps)); err != nil {
						return err
					}
					// UX-03: human courtesy on stderr only — stdout stays
					// pure. The legacy "(none)" line previously polluted
					// stdout (broke `--output json` consumers).
					if len(eps) == 0 && name == "table" {
						_, _ = fmt.Fprintln(a.Err, "(none)")
					}
					return nil
				},
			},
			{
				Name:    "resolve",
				Summary: "Find the best matching endpoint for a concrete path",
				Usage:   "burrow endpoints resolve <METHOD> <PATH> [--path <file>] [--json]",
				Examples: []string{
					"burrow endpoints resolve GET /pullzone/123",
					"burrow endpoints resolve POST /storagezone --json",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&resolvePath, "path", "", "Contract file path (overrides resolution chain)")
					fs.BoolVar(&resolveJSON, "json", false, "Print JSON of matches (deprecated: use --output json)")
					fs.StringVar(&resolveOutput, "output", "", "Output format: json|yaml|table|tsv (default table)")
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 2 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("expected METHOD and PATH")}
					}
					method := strings.ToUpper(strings.TrimSpace(args[0]))
					path := strings.TrimSpace(args[1])
					if method == "" || path == "" {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("method/path is empty")}
					}

					actualPath := stripQuery(path)

					resolveOpts := contracts.ResolveOpts{
						FlagPath:   resolvePath,
						Env:        a.Env,
						ConfigDir:  deps.Config.Dir,
						Stderr:     a.Err,
						NoticeOnce: &endpointsResolveOnce,
					}
					c, _, err := contracts.Resolve(resolveOpts)
					if err != nil {
						return err
					}
					if err := contracts.Validate(c); err != nil {
						return cli.ExitCodeError{Code: cli.ExitError, Err: err}
					}

					var matches []contracts.Endpoint
					for _, e := range c.Endpoints {
						if strings.ToUpper(e.Method) != method {
							continue
						}
						if endpointMatches(e.Path, actualPath) {
							matches = append(matches, e)
						}
					}

					name := resolveOutputName(resolveOutput, resolveJSON, "table")

					// Always emit the formatter output for the chosen format
					// (even when matches==0 — JSON callers expect "[]"
					// rather than the legacy "(no matches)" stdout token).
					if name == "json" || name == "yaml" {
						if matches == nil {
							matches = []contracts.Endpoint{}
						}
						if err := formatRead(a, name, matches); err != nil {
							return err
						}
					} else {
						if err := formatRead(a, name, endpointTablerSlice(matches)); err != nil {
							return err
						}
					}
					// Empty-result behavior: human courtesy on stderr; exit
					// code remains ExitError so script consumers detect the
					// condition without parsing stdout.
					if len(matches) == 0 {
						if name == "table" {
							_, _ = fmt.Fprintln(a.Err, "(no matches)")
						}
						return cli.ExitCodeError{Code: cli.ExitError}
					}
					return nil
				},
			},
			{
				Name:    "call",
				Summary: "Call an endpoint template with params (wraps the generic API caller)",
				Usage:   "burrow endpoints call <METHOD> <PATH_TEMPLATE> [--param k=v] [--query k=v] [--json <body>|--file <path>|--stdin] [--header <k:v>]",
				Examples: []string{
					"burrow endpoints call GET /pullzone/{id} --param id=123",
					"burrow endpoints call POST /pullzone --json '{\"Name\":\"test\"}'",
					"burrow endpoints call GET /pullzone --query page=1 --query perPage=50",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&callContractPath, "contract", "", "Contract file path (overrides resolution chain; used to infer base URL for services like Stream/Storage)")
					fs.StringVar(&callBaseURL, "base-url", "", "Override base URL (default from config, or BURROW_BASE_URL)")
					fs.BoolVar(&callNoAuth, "no-auth", false, "Do not add Bunny.net AccessKey header")
					fs.BoolVar(&callVerbose, "v", false, "Verbose (prints request URL and status to stderr)")
					fs.DurationVar(&callTimeout, "timeout", 30*time.Second, "HTTP timeout")

					fs.StringVar(&callJSONBody, "json", "", "JSON request body, or '-' to read from stdin")
					fs.StringVar(&callBodyFile, "file", "", "Read request body from file (use '-' for stdin)")
					fs.BoolVar(&callBodyStdin, "stdin", false, "Read request body from stdin")

					fs.StringVar(&callOutPath, "out", "", "Write response body to file (default stdout; use '-' for stdout)")
					fs.BoolVar(&callPrettyJSON, "pretty", false, "Pretty-print JSON responses")

					fs.Var(&callHeaders, "header", "Extra header (repeatable), e.g. --header 'Accept: application/json'")
					fs.Var(&callParams, "param", "Path param for templates like /x/{id} (repeatable), e.g. --param id=123")
					fs.Var(&callQuery, "query", "Query param (repeatable), e.g. --query limit=100")
					fs.BoolVar(&callIgnoreScope, "ignore-scope", false, "Suppress the key-scope mismatch warning before the request")
				},
				Run: func(ctx context.Context, args []string) error {
					if len(args) != 2 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("expected METHOD and PATH_TEMPLATE")}
					}
					method := strings.ToUpper(strings.TrimSpace(args[0]))
					pathTemplate := strings.TrimSpace(args[1])
					if method == "" || pathTemplate == "" {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("method/path is empty")}
					}

					cfg, err := deps.Config.Load()
					if err != nil {
						return err
					}

					// Phase 2 CONT-06: unconditional contract scan. We need the
					// matched endpoint for (a) base-URL resolution via
					// bunny.BaseURLFor and (b) scope/deprecated warnings (added
					// in 02-04). Earlier --base-url gating was removed: BaseURLFor
					// itself honors flagBaseURL as the highest-precedence input,
					// so a single scan covers both concerns cleanly.
					var matchedEndpoint *contracts.Endpoint
					resolveOpts := contracts.ResolveOpts{
						FlagPath:   callContractPath,
						Env:        a.Env,
						ConfigDir:  deps.Config.Dir,
						Stderr:     a.Err,
						NoticeOnce: &endpointsResolveOnce,
					}
					contract, _, err := contracts.Resolve(resolveOpts)
					if err != nil {
						return err
					}
					if err := contracts.Validate(contract); err != nil {
						return cli.ExitCodeError{Code: cli.ExitError, Err: err}
					}
					for i, e := range contract.Endpoints {
						if strings.ToUpper(strings.TrimSpace(e.Method)) != method {
							continue
						}
						if e.Path != pathTemplate {
							continue
						}
						matchedEndpoint = &contract.Endpoints[i]
						break
					}

					// Resolve effective base URL via bunny.BaseURLFor (CONT-06
					// 5-step precedence chain). Empty Endpoint{} when no
					// matched endpoint — falls through to global/config/default.
					var ep contracts.Endpoint
					if matchedEndpoint != nil {
						ep = *matchedEndpoint
					}
					effectiveBaseURL := bunny.BaseURLFor(callBaseURL, ep, a.Env, cfg.BaseURL)

					body, contentType, err := buildRequestBody(a.In, callJSONBody, callBodyFile, callBodyStdin)
					if err != nil {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: err}
					}

					accessKey := ""
					if !callNoAuth {
						res, err := deps.Creds.ResolveAPIKey(ctx)
						if err != nil {
							return err
						}
						accessKey = res.Value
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
					if callTimeout > 0 {
						c := *httpClient
						c.Timeout = callTimeout
						httpClient = &c
					}

					finalPath, err := applyPathParams(pathTemplate, []string(callParams))
					if err != nil {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: err}
					}
					finalPath, err = applyQueryParams(finalPath, []string(callQuery))
					if err != nil {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: err}
					}

					client, err := bunny.NewClient(effectiveBaseURL, accessKey, httpClient)
					if err != nil {
						return err
					}
					client.UserAgent = fmt.Sprintf("burrow/%s", a.Build.Version)

					req, err := client.NewRequest(ctx, method, finalPath, body)
					if err != nil {
						return err
					}
					for _, hv := range callHeaders {
						k, v, err := parseHeader(hv)
						if err != nil {
							return cli.ExitCodeError{Code: cli.ExitUsage, Err: err}
						}
						req.Header.Set(k, v)
					}
					if contentType != "" && req.Header.Get("Content-Type") == "" {
						req.Header.Set("Content-Type", contentType)
					}

					// Phase 2 CONT-05: pre-dispatch warnings.
					// Per RESEARCH.md "Key-Scope Mismatch Detection": v1 has only one
					// credential (account key). Treat the active credential as scope
					// "account" by default and warn when the matched endpoint expects
					// a different scope. Empty scope = unknown = no warning.
					if matchedEndpoint != nil {
						if !callNoAuth && !callIgnoreScope {
							scope := strings.TrimSpace(matchedEndpoint.KeyScope)
							if scope != "" && scope != "account" {
								_, _ = fmt.Fprintf(a.Err,
									"Warning: this endpoint requires a `%s` credential, but burrow's active credential is your Bunny account API key. The request will likely fail with 401.\n",
									scope)
								_, _ = fmt.Fprintln(a.Err, "See https://docs.bunny.net/reference/storage-api for storage zone passwords.")
								_, _ = fmt.Fprintln(a.Err, "Use --ignore-scope to suppress this warning.")
							}
						}
						// Deprecated warning fires regardless of scope/auth flags;
						// --ignore-scope is scope-only and does NOT suppress this.
						if matchedEndpoint.Deprecated {
							reason := strings.TrimSpace(matchedEndpoint.DeprecatedReason)
							if reason == "" {
								reason = "no reason given"
							}
							_, _ = fmt.Fprintf(a.Err, "Warning: endpoint %s %s is marked deprecated (%s).\n", method, pathTemplate, reason)
						}
					}

					if callVerbose {
						_, _ = fmt.Fprintf(a.Err, "> %s %s\n", method, req.URL.String())
					}
					resp, err := httpClient.Do(req)
					if err != nil {
						return err
					}
					defer resp.Body.Close()

					respBody, err := httputil.BoundedRead(resp.Body, httputil.MaxBodySize(a.Env))
					if err != nil {
						if errors.Is(err, httputil.ErrTruncated) {
							return cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("response too large: %w", err)}
						}
						return err
					}

					if callVerbose {
						_, _ = fmt.Fprintf(a.Err, "< %s\n", resp.Status)
					}

					out := a.Out
					if callOutPath != "" && callOutPath != "-" {
						if err := os.WriteFile(callOutPath, respBody, 0o644); err != nil {
							return err
						}
						out = io.Discard
					}

					if out != io.Discard {
						toWrite := respBody
						if callPrettyJSON && looksLikeJSON(resp.Header.Get("Content-Type"), respBody) {
							if p, ok := tryPrettyJSON(respBody); ok {
								toWrite = p
							}
						}
						_, _ = out.Write(toWrite)
						if len(toWrite) > 0 && toWrite[len(toWrite)-1] != '\n' {
							_, _ = fmt.Fprintln(out)
						}
					}

					if resp.StatusCode >= 400 {
						if !callVerbose {
							_, _ = fmt.Fprintf(a.Err, "< %s\n", resp.Status)
						}
						return cli.ExitCodeError{Code: cli.ExitError}
					}
					return nil
				},
			},
		},
	}
}

func filterEndpoints(in []contracts.Endpoint, method string, prefix string, search string) []contracts.Endpoint {
	method = strings.ToUpper(strings.TrimSpace(method))
	prefix = strings.TrimSpace(prefix)
	search = strings.ToLower(strings.TrimSpace(search))

	out := make([]contracts.Endpoint, 0, len(in))
	for _, e := range in {
		if method != "" && strings.ToUpper(e.Method) != method {
			continue
		}
		if prefix != "" && !strings.HasPrefix(e.Path, prefix) {
			continue
		}
		if search != "" {
			hay := strings.ToLower(e.Method + " " + e.Path + " " + e.BaseURL + " " + e.DocsURL + " " + e.Description)
			if !strings.Contains(hay, search) {
				continue
			}
		}
		out = append(out, e)
	}
	return out
}

func stripQuery(p string) string {
	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
		u, err := url.Parse(p)
		if err == nil {
			return u.Path
		}
	}
	if i := strings.IndexByte(p, '?'); i >= 0 {
		return p[:i]
	}
	return p
}

func endpointMatches(template string, actual string) bool {
	if template == actual {
		return true
	}
	tSegs := splitPath(template)
	aSegs := splitPath(actual)
	if len(tSegs) != len(aSegs) {
		return false
	}
	for i := range tSegs {
		ts := tSegs[i]
		as := aSegs[i]
		if isWildcardSegment(ts) {
			if as == "" {
				return false
			}
			continue
		}
		if ts != as {
			return false
		}
	}
	return true
}

func splitPath(p string) []string {
	p = strings.TrimSpace(p)
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

func isWildcardSegment(seg string) bool {
	if seg == "" {
		return false
	}
	if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") && len(seg) >= 3 {
		return true
	}
	if strings.HasPrefix(seg, ":") && len(seg) >= 2 {
		return true
	}
	return false
}

func applyPathParams(pathTemplate string, params []string) (string, error) {
	values := make(map[string]string, len(params))
	for _, p := range params {
		k, v, err := parseKV(p)
		if err != nil {
			return "", err
		}
		values[k] = v
	}

	u, err := url.Parse(pathTemplate)
	if err != nil {
		return "", err
	}

	segments := splitPath(u.Path)
	for i, seg := range segments {
		name := ""
		switch {
		case strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") && len(seg) >= 3:
			name = seg[1 : len(seg)-1]
		case strings.HasPrefix(seg, ":") && len(seg) >= 2:
			name = seg[1:]
		}
		if name == "" {
			continue
		}
		v, ok := values[name]
		if !ok || v == "" {
			return "", fmt.Errorf("missing --param %s=...", name)
		}
		segments[i] = url.PathEscape(v)
	}

	u.Path = "/" + strings.Join(segments, "/")
	return u.String(), nil
}

func applyQueryParams(path string, pairs []string) (string, error) {
	if len(pairs) == 0 {
		return path, nil
	}
	u, err := url.Parse(path)
	if err != nil {
		return "", err
	}
	q := u.Query()
	for _, p := range pairs {
		k, v, err := parseKV(p)
		if err != nil {
			return "", err
		}
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func parseKV(s string) (key string, value string, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", "", fmt.Errorf("empty key/value")
	}
	parts := strings.SplitN(s, "=", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("expected key=value, got %q", s)
	}
	key = strings.TrimSpace(parts[0])
	value = strings.TrimSpace(parts[1])
	if key == "" {
		return "", "", fmt.Errorf("empty key in %q", s)
	}
	return key, value, nil
}
