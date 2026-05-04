// Phase 3 placeholder declarations — Approach B (godoc-as-active-code).
// Real implementations land in:
//   - DebugTransport / redactHeaders → 03-05
//   - DoctorReport (and sub-structs)  → 03-08
//   - versionCommand                  → 03-06
//
// This file exists so internal/burrow/*_test.go RED stubs added in 03-00
// compile against named symbols that downstream plans introduce. Each
// stub returns a zero/no-op value; callers only need the symbols to
// resolve — behavior is exercised once Wave 1/2/3 land real bodies.
package burrow

import (
	"io"
	"net/http"

	"github.com/sandwich/burrow/internal/cli"
)

// DebugTransport wraps an http.RoundTripper and (in 03-05) logs each
// request/response pair to W with auth headers redacted. The body is
// never read or logged. This stub forwards transparently.
type DebugTransport struct {
	Base http.RoundTripper
	W    io.Writer
}

// RoundTrip forwards to Base (or http.DefaultTransport if unset). The
// 03-05 implementation will print "DEBUG > METHOD URL" + redacted headers
// to W before calling Base, then "DEBUG < STATUS" + headers + body byte
// count after. Body content is NOT read.
func (d *DebugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if d.Base == nil {
		return http.DefaultTransport.RoundTrip(req)
	}
	return d.Base.RoundTrip(req)
} // PLAN_3-05: redaction not yet implemented

// redactHeaders masks values for AccessKey, Authorization, Cookie,
// X-Api-Key, ApiKey, Api-Key, secret, token, password (case-insensitive)
// and passes through unrelated headers. The 03-05 implementation uses a
// case-insensitive regex; this stub returns the input unchanged.
func redactHeaders(h http.Header) http.Header { return h } // PLAN_3-05: implementation pending

// DoctorReport is the structured payload doctor emits when --output
// json|yaml is set (UX-02 / Q10 RESEARCH). All sub-structs use snake_case
// JSON tags so YAML emission inherits the same keys via JSON round-trip.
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
// by doctor's existing human output.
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

// versionCommand returns the `burrow version` subcommand. The 03-06
// implementation accepts --json and emits {version, commit, date,
// go_version}; without --json it prints the existing one-liner. This
// stub returns nil so the symbol resolves at compile time.
func versionCommand(a *App) *cli.Command { _ = a; return nil } // PLAN_3-06: implementation pending
