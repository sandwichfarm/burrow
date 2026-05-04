package burrow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/sandwich/burrow/internal/bunny"
	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/httputil"
)

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func apiCommand(a *App, deps appDeps) *cli.Command {
	var (
		baseURL    string
		noAuth     bool
		verbose    bool
		timeout    time.Duration
		jsonBody   string
		bodyFile   string
		bodyStdin  bool
		outPath    string
		prettyJSON bool
		headers    stringList
		output     string
	)

	return &cli.Command{
		Name:    "api",
		Summary: "Call Bunny.net HTTP APIs (generic)",
		Usage:   "burrow api <METHOD> <PATH|URL> [--json <body>|--file <path>|--stdin] [--header <k:v>] [--out <path>] [--pretty] [--output json|yaml]",
		Examples: []string{
			"burrow api GET /pullzone",
			"burrow api POST /pullzone --json '{\"Name\":\"my-zone\"}'",
			"burrow api GET /pullzone --pretty",
			"burrow api GET /pullzone --output yaml",
		},
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&baseURL, "base-url", "", "Override base URL (default from config, or BURROW_BASE_URL)")
			fs.BoolVar(&noAuth, "no-auth", false, "Do not add Bunny.net AccessKey header")
			fs.BoolVar(&verbose, "v", false, "Verbose (prints request URL and status to stderr)")
			fs.DurationVar(&timeout, "timeout", 30*time.Second, "HTTP timeout")

			fs.StringVar(&jsonBody, "json", "", "JSON request body, or '-' to read from stdin")
			fs.StringVar(&bodyFile, "file", "", "Read request body from file (use '-' for stdin)")
			fs.BoolVar(&bodyStdin, "stdin", false, "Read request body from stdin")

			fs.StringVar(&outPath, "out", "", "Write response body to file (default stdout; use '-' for stdout)")
			fs.BoolVar(&prettyJSON, "pretty", false, "Pretty-print JSON responses")

			fs.Var(&headers, "header", "Extra header (repeatable), e.g. --header 'Accept: application/json'")
			fs.StringVar(&output, "output", "", "Reformat JSON response: json|yaml (default: passthrough)")
		},
		Run: func(ctx context.Context, args []string) error {
			if len(args) < 2 {
				return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("expected METHOD and PATH|URL")}
			}
			if len(args) > 2 {
				return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
			}
			method := strings.ToUpper(args[0])
			target := args[1]

			cfg, err := deps.Config.Load()
			if err != nil {
				return err
			}

			effectiveBaseURL := cfg.BaseURL
			if v := strings.TrimSpace(a.Env("BURROW_BASE_URL")); v != "" {
				effectiveBaseURL = v
			}
			if strings.TrimSpace(baseURL) != "" {
				effectiveBaseURL = baseURL
			}

			body, contentType, err := buildRequestBody(a.In, jsonBody, bodyFile, bodyStdin)
			if err != nil {
				return cli.ExitCodeError{Code: cli.ExitUsage, Err: err}
			}

			accessKey := ""
			if !noAuth {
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
			if timeout > 0 {
				c := *httpClient
				c.Timeout = timeout
				httpClient = &c
			}

			client, err := bunny.NewClient(effectiveBaseURL, accessKey, httpClient)
			if err != nil {
				return err
			}
			client.UserAgent = fmt.Sprintf("burrow/%s", a.Build.Version)

			req, err := client.NewRequest(ctx, method, target, body)
			if err != nil {
				return err
			}
			for _, hv := range headers {
				k, v, err := parseHeader(hv)
				if err != nil {
					return cli.ExitCodeError{Code: cli.ExitUsage, Err: err}
				}
				req.Header.Set(k, v)
			}
			if contentType != "" && req.Header.Get("Content-Type") == "" {
				req.Header.Set("Content-Type", contentType)
			}

			if verbose {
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

			if verbose {
				_, _ = fmt.Fprintf(a.Err, "< %s\n", resp.Status)
			}

			// Validate --output value early. table/tsv require structural
			// knowledge the api command lacks (responses can be any
			// arbitrary JSON shape). Politely reject those before doing
			// anything else.
			switch output {
			case "", "json", "yaml":
				// ok
			case "table", "tsv":
				return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("api: --output %s not supported (use json or yaml; structural unknown)", output)}
			default:
				return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("api: unknown --output %q (supported: json, yaml)", output)}
			}

			out := a.Out
			if outPath != "" && outPath != "-" {
				if err := os.WriteFile(outPath, respBody, 0o644); err != nil {
					return err
				}
				out = io.Discard
			}

			if out != io.Discard {
				if output == "json" || output == "yaml" {
					// --output json|yaml: validate response is JSON, then
					// re-emit via the formatter. Per RESEARCH.md Q9
					// Option 3: api participates in the format ecosystem
					// only when the response is JSON; binary/non-JSON
					// payloads stay on the passthrough path (no flag).
					if !json.Valid(respBody) {
						return cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("api: --output %s requires JSON response (got %d bytes of non-JSON)", output, len(respBody))}
					}
					var parsed any
					if err := json.Unmarshal(respBody, &parsed); err != nil {
						return err
					}
					if err := formatRead(a, output, parsed); err != nil {
						return err
					}
				} else {
					// Passthrough (default): preserve pre-Phase-3 behavior.
					toWrite := respBody
					if prettyJSON && looksLikeJSON(resp.Header.Get("Content-Type"), respBody) {
						if p, ok := tryPrettyJSON(respBody); ok {
							toWrite = p
						}
					}
					_, _ = out.Write(toWrite)
					if len(toWrite) > 0 && toWrite[len(toWrite)-1] != '\n' {
						_, _ = fmt.Fprintln(out)
					}
				}
			}

			if resp.StatusCode >= 400 {
				if !verbose {
					_, _ = fmt.Fprintf(a.Err, "< %s\n", resp.Status)
				}
				return cli.ExitCodeError{Code: cli.ExitError}
			}
			return nil
		},
	}
}

func buildRequestBody(in io.Reader, jsonBody string, filePath string, fromStdin bool) (body io.Reader, contentType string, err error) {
	setCount := 0
	if strings.TrimSpace(jsonBody) != "" {
		setCount++
	}
	if strings.TrimSpace(filePath) != "" {
		setCount++
	}
	if fromStdin {
		setCount++
	}
	if setCount > 1 {
		return nil, "", fmt.Errorf("only one of --json, --file, --stdin may be set")
	}

	if strings.TrimSpace(jsonBody) != "" {
		var b []byte
		if jsonBody == "-" {
			b, err = io.ReadAll(in)
			if err != nil {
				return nil, "", err
			}
		} else {
			b = []byte(jsonBody)
		}
		if t := bytes.TrimSpace(b); len(t) > 0 && !json.Valid(t) {
			return nil, "", fmt.Errorf("invalid JSON body")
		}
		return bytes.NewReader(b), "application/json", nil
	}

	if strings.TrimSpace(filePath) != "" {
		if filePath == "-" {
			b, err := io.ReadAll(in)
			if err != nil {
				return nil, "", err
			}
			return bytes.NewReader(b), "", nil
		}
		b, err := os.ReadFile(filePath)
		if err != nil {
			return nil, "", err
		}
		return bytes.NewReader(b), "", nil
	}

	if fromStdin {
		b, err := io.ReadAll(in)
		if err != nil {
			return nil, "", err
		}
		return bytes.NewReader(b), "", nil
	}

	return nil, "", nil
}

func parseHeader(h string) (key string, value string, err error) {
	h = strings.TrimSpace(h)
	if h == "" {
		return "", "", fmt.Errorf("header is empty")
	}

	sep := ":"
	if !strings.Contains(h, ":") && strings.Contains(h, "=") {
		sep = "="
	}

	parts := strings.SplitN(h, sep, 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid header %q (expected key:value)", h)
	}

	key = strings.TrimSpace(parts[0])
	value = strings.TrimSpace(parts[1])
	if key == "" {
		return "", "", fmt.Errorf("invalid header %q (empty key)", h)
	}
	return key, value, nil
}

func looksLikeJSON(contentType string, body []byte) bool {
	ct := strings.ToLower(contentType)
	if strings.Contains(ct, "application/json") || strings.Contains(ct, "+json") {
		return true
	}
	s := bytes.TrimSpace(body)
	return len(s) > 0 && (s[0] == '{' || s[0] == '[')
}

func tryPrettyJSON(body []byte) ([]byte, bool) {
	var out bytes.Buffer
	if err := json.Indent(&out, body, "", "  "); err != nil {
		return nil, false
	}
	b := out.Bytes()
	if len(b) == 0 || b[len(b)-1] == '\n' {
		return b, true
	}
	return append(b, '\n'), true
}
