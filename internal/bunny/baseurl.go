package bunny

import (
	"strings"

	"github.com/sandwich/burrow/internal/contracts"
)

// KeyScope mirrors the JSON `key_scope` field on contract endpoints.
type KeyScope string

const (
	ScopeAccount KeyScope = "account"
	ScopeStorage KeyScope = "storage"
	ScopeStream  KeyScope = "stream"
)

// Default base URLs per Bunny.net service. These are the LAST step of the
// BaseURLFor precedence chain — only used when no flag, no service env,
// no endpoint.BaseURL, no global env, and no config base URL is set.
const (
	DefaultAccountBaseURL = "https://api.bunny.net"
	DefaultStorageBaseURL = "https://storage.bunnycdn.com"
	DefaultStreamBaseURL  = "https://video.bunnycdn.com"
)

// Env-var names. Defined here so doctor and other consumers reference one
// source of truth (RESEARCH.md Pitfall 7: spelling drift across multiple
// sites is a real risk).
const (
	EnvGlobalBaseURL  = "BURROW_BASE_URL"
	EnvStreamBaseURL  = "BURROW_STREAM_BASE_URL"
	EnvStorageBaseURL = "BURROW_STORAGE_BASE_URL"
)

// BaseURLFor returns the resolved base URL for an endpoint call.
//
// Precedence (most specific first):
//  1. flagBaseURL (--base-url <url>)        — explicit per-call override
//  2. service-specific env                   — BURROW_STREAM_BASE_URL or BURROW_STORAGE_BASE_URL
//  3. ep.BaseURL                             — what's stored in the contract
//  4. global env (BURROW_BASE_URL)           — for backwards compatibility
//  5. configBaseURL                          — from $BURROW_CONFIG_DIR/config.json
//  6. hardcoded default per scope            — DefaultAccountBaseURL / DefaultStreamBaseURL / DefaultStorageBaseURL
//
// Scope is derived from ep.KeyScope (case-insensitive). Empty/unknown scope
// falls through to account-style defaults.
func BaseURLFor(flagBaseURL string, ep contracts.Endpoint, env func(string) string, configBaseURL string) string {
	if env == nil {
		env = func(string) string { return "" }
	}

	if v := strings.TrimSpace(flagBaseURL); v != "" {
		return v
	}

	scope := KeyScope(strings.ToLower(strings.TrimSpace(ep.KeyScope)))
	if envVar := scopeEnvVar(scope); envVar != "" {
		if v := strings.TrimSpace(env(envVar)); v != "" {
			return v
		}
	}

	if v := strings.TrimSpace(ep.BaseURL); v != "" {
		return v
	}

	if v := strings.TrimSpace(env(EnvGlobalBaseURL)); v != "" {
		return v
	}

	if v := strings.TrimSpace(configBaseURL); v != "" {
		return v
	}

	switch scope {
	case ScopeStorage:
		return DefaultStorageBaseURL
	case ScopeStream:
		return DefaultStreamBaseURL
	default:
		return DefaultAccountBaseURL
	}
}

// scopeEnvVar returns the service-specific env var for a scope, or "" if
// no service env applies (account scope and unknown scope have no override).
func scopeEnvVar(s KeyScope) string {
	switch s {
	case ScopeStream:
		return EnvStreamBaseURL
	case ScopeStorage:
		return EnvStorageBaseURL
	default:
		return ""
	}
}
