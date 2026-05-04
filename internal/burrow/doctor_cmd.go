package burrow

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/sandwich/burrow/internal/bunny"
	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/contracts"
	"github.com/sandwich/burrow/internal/credentials"
)

// DoctorReport is the structured payload doctor emits when --output
// json|yaml|tsv is set (UX-02 / RESEARCH.md Q10). All sub-structs use
// snake_case JSON tags so YAML emission inherits the same keys via JSON
// round-trip in the formatter. The default --output table preserves the
// existing human render path verbatim — this struct is populated even on
// the human path so future readers can see the full data shape.
type DoctorReport struct {
	Credential   DoctorCredential  `json:"credential"`
	Contract     DoctorContract    `json:"contract"`
	Connectivity []DoctorConnect   `json:"connectivity"`
	ScopeCounts  DoctorScopeCounts `json:"scope_counts"`
	EnvVars      map[string]string `json:"env_vars"`
}

// DoctorCredential mirrors the credential-store + key-resolution view
// used by doctor's existing human output.
type DoctorCredential struct {
	Store          string `json:"store"`
	IsFileFallback bool   `json:"is_file_fallback"`
	Warning        string `json:"warning"`
	APIKeySet      bool   `json:"api_key_set"`
	APIKeySource   string `json:"api_key_source"`
}

// DoctorContract mirrors the contract-resolution + validation view used
// by doctor's existing human output. Source is one of the resolution
// chain enums ("flag", "env", "config", "embedded") or the literal
// "(unknown)" if doctor couldn't categorize. Path is the on-disk path
// for non-bundled sources or "(bundled)" for the embedded fallback.
type DoctorContract struct {
	Source     string           `json:"source"`
	Path       string           `json:"path"`
	Endpoints  int              `json:"endpoints"`
	Validation DoctorValidation `json:"validation"`
}

// DoctorValidation captures the aggregate contracts.Validate() result.
type DoctorValidation struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

// DoctorConnect is a single base-URL probe result. Populated from
// probeBaseURLs; no AccessKey is sent (matches Phase 2 Pitfall 6).
type DoctorConnect struct {
	BaseURL   string `json:"base_url"`
	OK        bool   `json:"ok"`
	Status    int    `json:"status"`
	ElapsedMS int64  `json:"elapsed_ms"`
	Error     string `json:"error"`
}

// DoctorScopeCounts splits the active contract's endpoints by KeyScope.
type DoctorScopeCounts struct {
	Account int `json:"account"`
	Storage int `json:"storage"`
	Stream  int `json:"stream"`
	Unknown int `json:"unknown"`
}

func doctorCommand(a *App, deps appDeps) *cli.Command {
	var checkAuth bool
	var output string

	return &cli.Command{
		Name:    "doctor",
		Summary: "Check burrow setup and environment",
		Usage:   "burrow doctor [--check-auth] [--output json|yaml|table|tsv]",
		Examples: []string{
			"burrow doctor",
			"burrow doctor --check-auth",
			"burrow doctor --output json | jq .credential.store",
		},
		Flags: func(fs *flag.FlagSet) {
			fs.BoolVar(&checkAuth, "check-auth", false, "Attempt to resolve API key (may prompt via OS keychain)")
			fs.StringVar(&output, "output", "", "Output format: json|yaml|table|tsv (default human report)")
		},
		Run: func(ctx context.Context, args []string) error {
			if len(args) != 0 {
				return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
			}

			cfg, err := deps.Config.Load()
			if err != nil {
				return err
			}

			// ---- Data-collection phase. Populates report; the human
			// path (default --output table) renders verbatim using the
			// same locals so the existing layout is unchanged.

			// Contract resolution (CONT-07). The bundled-fallback notice
			// always goes to stderr — never stdout — regardless of
			// --output value.
			resolveOpts := contracts.ResolveOpts{
				Env:       a.Env,
				ConfigDir: deps.Config.Dir,
				Stderr:    a.Err,
			}
			activeContract, contractSource, contractErr := contracts.Resolve(resolveOpts)

			report := DoctorReport{
				EnvVars:      collectDoctorEnvVars(a.Env),
				Connectivity: []DoctorConnect{},
			}

			// Source resolution: human-display + structured-display
			// converge here. The structured form uses canonical enum
			// values ("flag"|"env"|"config"|"embedded"|"(unknown)");
			// the human form prefers the resolved on-disk path for
			// non-bundled sources.
			var sourceDisplay string // human path
			var sourcePath string    // structured path (for DoctorContract.Path)
			switch contractSource {
			case contracts.SourceFlag, contracts.SourceEnv, contracts.SourceConfig:
				paths := contracts.SearchedPaths(resolveOpts)
				if len(paths) > 0 {
					sourceDisplay = paths[0]
					sourcePath = paths[0]
				} else {
					sourceDisplay = string(contractSource)
					sourcePath = string(contractSource)
				}
			case contracts.SourceEmbedded:
				sourceDisplay = "bundled"
				sourcePath = "(bundled)"
			default:
				sourceDisplay = "(unknown)"
				sourcePath = "(unknown)"
			}

			// Per-scope counts.
			var account, storage, stream, unknown int
			if contractErr == nil {
				for _, e := range activeContract.Endpoints {
					switch strings.ToLower(strings.TrimSpace(e.KeyScope)) {
					case "account":
						account++
					case "storage":
						storage++
					case "stream":
						stream++
					default:
						unknown++
					}
				}
				report.ScopeCounts = DoctorScopeCounts{
					Account: account, Storage: storage, Stream: stream, Unknown: unknown,
				}
				report.Contract = DoctorContract{
					Source:    string(contractSource),
					Path:      sourcePath,
					Endpoints: len(activeContract.Endpoints),
				}
				if vErr := contracts.Validate(activeContract); vErr != nil {
					report.Contract.Validation = DoctorValidation{OK: false, Error: vErr.Error()}
				} else {
					report.Contract.Validation = DoctorValidation{OK: true}
				}
			} else {
				report.Contract = DoctorContract{
					Source: "error",
					Path:   contractErr.Error(),
				}
			}

			// Credential store + key resolution.
			storeName := "(none)"
			if deps.Creds.Store != nil {
				storeName = deps.Creds.Store.Name()
			}
			report.Credential.Store = storeName
			report.Credential.IsFileFallback = deps.Diagnostics.AutoFellBackToFile
			report.Credential.Warning = deps.Diagnostics.Reason
			if strings.TrimSpace(a.Env(credentials.EnvAPIKey)) != "" {
				report.Credential.APIKeySet = true
				report.Credential.APIKeySource = "env:" + credentials.EnvAPIKey
			} else if checkAuth {
				res, err := deps.Creds.ResolveAPIKey(ctx)
				if err == nil {
					report.Credential.APIKeySet = true
					report.Credential.APIKeySource = res.Source
				}
			}

			// Connectivity probes (CONT-07).
			var probeResults []probeResult
			if deps.HTTP != nil {
				urls := []string{
					bunny.DefaultAccountBaseURL,
					bunny.DefaultStreamBaseURL,
					bunny.DefaultStorageBaseURL,
				}
				if v := strings.TrimSpace(a.Env(bunny.EnvStreamBaseURL)); v != "" && v != bunny.DefaultStreamBaseURL {
					urls = append(urls, v)
				}
				if v := strings.TrimSpace(a.Env(bunny.EnvStorageBaseURL)); v != "" && v != bunny.DefaultStorageBaseURL {
					urls = append(urls, v)
				}
				probeResults = probeBaseURLs(ctx, deps.HTTP, urls)
				for _, r := range probeResults {
					c := DoctorConnect{
						BaseURL:   r.BaseURL,
						OK:        r.OK(),
						Status:    r.Status,
						ElapsedMS: r.Elapsed.Milliseconds(),
					}
					if r.Err != nil {
						c.Error = r.Err.Error()
					}
					report.Connectivity = append(report.Connectivity, c)
				}
			}

			// ---- Output dispatch. Structured paths short-circuit the
			// human render; --output table (default) preserves the
			// pre-Phase-3 layout verbatim.
			name := resolveOutputName(output, false, "table")
			if name == "json" || name == "yaml" || name == "tsv" {
				return formatRead(a, name, report)
			}

			// Human path — preserved verbatim modulo the data already
			// collected above. cfg, sourceDisplay, account/storage/etc,
			// storeName, and probeResults are reused.
			_, _ = fmt.Fprintf(a.Out, "OS: %s\n", a.GOOS)
			_, _ = fmt.Fprintf(a.Out, "Config dir: %s\n", deps.Config.Dir)
			_, _ = fmt.Fprintf(a.Out, "Config file: %s\n", deps.Config.Path())
			_, _ = fmt.Fprintf(a.Out, "Base URL: %s\n", cfg.BaseURL)

			if contractErr != nil {
				_, _ = fmt.Fprintf(a.Out, "Contract source: ERROR — %v\n", contractErr)
			} else {
				_, _ = fmt.Fprintf(a.Out, "Contract source: %s\n", sourceDisplay)
				_, _ = fmt.Fprintf(a.Out,
					"Contract endpoints: %d (account=%d, storage=%d, stream=%d, unknown=%d)\n",
					len(activeContract.Endpoints), account, storage, stream, unknown)
				if report.Contract.Validation.OK {
					_, _ = fmt.Fprintf(a.Out, "Contract validation: OK (%d endpoints)\n", len(activeContract.Endpoints))
				} else {
					_, _ = fmt.Fprintf(a.Out, "Contract validation: FAIL: %s\n", report.Contract.Validation.Error)
				}
			}

			_, _ = fmt.Fprintf(a.Out, "Scrape queue: %s\n", defaultScrapeQueuePath(a, deps))
			_, _ = fmt.Fprintf(a.Out, "Scrape snapshots: %s\n", defaultScrapeSnapshotDir(a, deps))

			_, _ = fmt.Fprintf(a.Out, "Credential store: %s\n", storeName)
			if storeName == "file" || deps.Diagnostics.AutoFellBackToFile {
				_, _ = fmt.Fprintln(a.Out, "  WARNING: plaintext storage — install secret-tool, keyring, or pass for OS-native storage")
				if deps.Diagnostics.Reason != "" {
					_, _ = fmt.Fprintf(a.Out, "  (reason: %s)\n", deps.Diagnostics.Reason)
				}
			}

			if strings.TrimSpace(a.Env(credentials.EnvAPIKey)) != "" {
				_, _ = fmt.Fprintf(a.Out, "API key: set (%s)\n", "env:"+credentials.EnvAPIKey)
			} else if checkAuth {
				if report.Credential.APIKeySet {
					_, _ = fmt.Fprintf(a.Out, "API key: set (%s)\n", report.Credential.APIKeySource)
				} else {
					_, _ = fmt.Fprintln(a.Out, "API key: not set")
				}
			} else {
				_, _ = fmt.Fprintln(a.Out, "API key: (not checked)")
			}

			if a.Env("BURROW_CONFIG_DIR") != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: BURROW_CONFIG_DIR=%s\n", a.Env("BURROW_CONFIG_DIR"))
			}
			if a.Env("BURROW_CREDENTIAL_STORE") != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: BURROW_CREDENTIAL_STORE=%s\n", a.Env("BURROW_CREDENTIAL_STORE"))
			}
			if a.Env("BURROW_BASE_URL") != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: BURROW_BASE_URL=%s\n", a.Env("BURROW_BASE_URL"))
			}
			if a.Env("BURROW_LLM_ANALYZER") != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: BURROW_LLM_ANALYZER=%s\n", a.Env("BURROW_LLM_ANALYZER"))
			}
			if v := a.Env(bunny.EnvStreamBaseURL); v != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: %s=%s\n", bunny.EnvStreamBaseURL, v)
			}
			if v := a.Env(bunny.EnvStorageBaseURL); v != "" {
				_, _ = fmt.Fprintf(a.Out, "Env: %s=%s\n", bunny.EnvStorageBaseURL, v)
			}

			if credentials.IsCI(a.Env) {
				_, _ = fmt.Fprintln(a.Out, "CI mode detected (CI=true or GITHUB_ACTIONS=true)")
				_, _ = fmt.Fprintln(a.Out, "For headless auth, set BUNNY_API_KEY env var.")
			}

			if a.Exec != nil {
				_, _ = fmt.Fprintln(a.Out, "Tools:")
				for _, tool := range []string{"security", "secret-tool", "pass", "reg", "powershell", "stty"} {
					avail := "no"
					if _, err := a.Exec.LookPath(tool); err == nil {
						avail = "yes"
					}
					_, _ = fmt.Fprintf(a.Out, "  %s: %s\n", tool, avail)
				}
			}

			if probeResults != nil {
				_, _ = fmt.Fprintln(a.Out, "Connectivity:")
				for _, r := range probeResults {
					mark := "✓"
					if !r.OK() {
						mark = "✗"
					}
					var detail string
					switch {
					case r.Err != nil && r.Status == 0:
						detail = r.Err.Error()
					default:
						detail = fmt.Sprintf("%d (%dms)", r.Status, r.Elapsed.Milliseconds())
					}
					_, _ = fmt.Fprintf(a.Out, "  %s %s  %s\n", mark, r.BaseURL, detail)
				}
			}

			return nil
		},
	}
}

// collectDoctorEnvVars snapshots the env vars doctor reports on. The
// returned map is suitable for direct embedding in DoctorReport.EnvVars
// — values default to "" when the var is unset, so structured consumers
// see the full key set. Order doesn't matter since JSON/YAML formatters
// sort keys deterministically.
func collectDoctorEnvVars(env func(string) string) map[string]string {
	keys := []string{
		"BURROW_CONFIG_DIR",
		"BURROW_CREDENTIAL_STORE",
		"BURROW_BASE_URL",
		"BURROW_LLM_ANALYZER",
		bunny.EnvStreamBaseURL,
		bunny.EnvStorageBaseURL,
	}
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		out[k] = env(k)
	}
	return out
}
