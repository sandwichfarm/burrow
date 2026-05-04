package bunny

import (
	"testing"

	"github.com/sandwich/burrow/internal/contracts"
)

// TestBaseURLFor_PrecedenceChain pins CONT-06: BaseURLFor implements the
// 5-level precedence chain documented in 02-CONTEXT:
//  1. per-call --base-url flag
//  2. service-specific env (BURROW_STREAM_BASE_URL / BURROW_STORAGE_BASE_URL)
//  3. endpoint.BaseURL field in the contract
//  4. global BURROW_BASE_URL env
//  5. hardcoded scope-default (Default{Account,Storage,Stream}BaseURL)
func TestBaseURLFor_PrecedenceChain(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name          string
		flag          string
		scope         KeyScope
		endpointBase  string
		env           map[string]string
		configBaseURL string
		want          string
	}{
		{
			name:         "1. flag wins over everything",
			flag:         "https://flag.example.test",
			scope:        ScopeStream,
			endpointBase: "https://video.bunnycdn.com",
			env: map[string]string{
				EnvStreamBaseURL:  "https://stream-env.example.test",
				"BURROW_BASE_URL": "https://global-env.example.test",
			},
			configBaseURL: "https://cfg.example.test",
			want:          "https://flag.example.test",
		},
		{
			name:         "2a. stream env wins over endpoint+global+config when scope=stream",
			scope:        ScopeStream,
			endpointBase: "https://video.bunnycdn.com",
			env: map[string]string{
				EnvStreamBaseURL:  "https://stream-env.example.test",
				"BURROW_BASE_URL": "https://global-env.example.test",
			},
			configBaseURL: "https://cfg.example.test",
			want:          "https://stream-env.example.test",
		},
		{
			name:         "2b. storage env wins when scope=storage",
			scope:        ScopeStorage,
			endpointBase: "https://storage.bunnycdn.com",
			env: map[string]string{
				EnvStorageBaseURL: "https://storage-env.example.test",
			},
			want: "https://storage-env.example.test",
		},
		{
			name:         "3. endpoint base_url wins when no flag/service env",
			scope:        ScopeStream,
			endpointBase: "https://endpoint.example.test",
			env: map[string]string{
				"BURROW_BASE_URL": "https://global-env.example.test",
			},
			configBaseURL: "https://cfg.example.test",
			want:          "https://endpoint.example.test",
		},
		{
			name:  "4. global BURROW_BASE_URL wins when no flag/service env/endpoint",
			scope: ScopeAccount,
			env: map[string]string{
				"BURROW_BASE_URL": "https://global-env.example.test",
			},
			configBaseURL: "https://cfg.example.test",
			want:          "https://global-env.example.test",
		},
		{
			name:          "5. config base_url wins when nothing else set",
			scope:         ScopeAccount,
			configBaseURL: "https://cfg.example.test",
			want:          "https://cfg.example.test",
		},
		{
			name:  "6. storage default for storage scope",
			scope: ScopeStorage,
			want:  DefaultStorageBaseURL,
		},
		{
			name:  "7. stream default for stream scope",
			scope: ScopeStream,
			want:  DefaultStreamBaseURL,
		},
		{
			name:  "8. account default for account scope",
			scope: ScopeAccount,
			want:  DefaultAccountBaseURL,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ep := contracts.Endpoint{KeyScope: string(tc.scope), BaseURL: tc.endpointBase}
			envFn := func(k string) string {
				if tc.env == nil {
					return ""
				}
				return tc.env[k]
			}
			got := BaseURLFor(tc.flag, ep, envFn, tc.configBaseURL)
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

// TestBaseURLFor_StreamEnvIgnoredForStorageScope pins CONT-06: service-
// specific env vars are scope-gated. BURROW_STREAM_BASE_URL must NOT
// affect a storage-scoped endpoint.
func TestBaseURLFor_StreamEnvIgnoredForStorageScope(t *testing.T) {
	t.Parallel()

	// BURROW_STREAM_BASE_URL set but endpoint is storage-scoped → stream env ignored.
	ep := contracts.Endpoint{KeyScope: string(ScopeStorage)}
	env := map[string]string{
		EnvStreamBaseURL: "https://stream-env.example.test",
	}
	got := BaseURLFor("", ep, func(k string) string { return env[k] }, "")
	if got == "https://stream-env.example.test" {
		t.Fatalf("storage-scoped endpoint must not be routed to stream env: got %q", got)
	}
	if got != DefaultStorageBaseURL {
		t.Fatalf("expected storage default, got %q", got)
	}

	// Symmetric: BURROW_STORAGE_BASE_URL set, endpoint is stream-scoped → storage env ignored.
	ep2 := contracts.Endpoint{KeyScope: string(ScopeStream)}
	env2 := map[string]string{
		EnvStorageBaseURL: "https://storage-env.example.test",
	}
	got2 := BaseURLFor("", ep2, func(k string) string { return env2[k] }, "")
	if got2 == "https://storage-env.example.test" {
		t.Fatalf("stream-scoped endpoint must not be routed to storage env: got %q", got2)
	}
	if got2 != DefaultStreamBaseURL {
		t.Fatalf("expected stream default, got %q", got2)
	}
}

// TestBaseURLFor_EmptyScopeFallsToAccount pins CONT-06: an endpoint with
// no KeyScope is treated as account scope.
func TestBaseURLFor_EmptyScopeFallsToAccount(t *testing.T) {
	t.Parallel()

	ep := contracts.Endpoint{} // no KeyScope, no BaseURL
	got := BaseURLFor("", ep, func(string) string { return "" }, "")
	if got != DefaultAccountBaseURL {
		t.Fatalf("expected account default for empty scope, got %q", got)
	}

	// Whitespace-only scope is also normalized to empty (account default).
	ep2 := contracts.Endpoint{KeyScope: "  "}
	got2 := BaseURLFor("", ep2, nil, "")
	if got2 != DefaultAccountBaseURL {
		t.Fatalf("whitespace-only scope: expected DefaultAccountBaseURL, got %q", got2)
	}
}
