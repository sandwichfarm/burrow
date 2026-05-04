package burrow

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
)

// TestDebugTransport_LogsMethodAndURL: DebugTransport writes
// "DEBUG > GET https://api.bunny.net/x\n" to W when wrapping a
// roundTripperFunc that returns 200.
func TestDebugTransport_LogsMethodAndURL(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	mock := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", "{}"), nil
	})
	dt := &DebugTransport{Base: mock, W: &buf}
	req, err := http.NewRequest("GET", "https://api.bunny.net/pullzone", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if _, err := dt.RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	if !strings.Contains(buf.String(), "DEBUG > GET https://api.bunny.net/pullzone") {
		t.Fatalf("missing method+URL line:\n%s", buf.String())
	}
}

// TestDebugTransport_RedactsAccessKey: a request with header
// "AccessKey: secret123" logs as "DEBUG >   AccessKey: [REDACTED]\n" —
// the literal value never appears in W output.
func TestDebugTransport_RedactsAccessKey(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	mock := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", "{}"), nil
	})
	dt := &DebugTransport{Base: mock, W: &buf}
	req, err := http.NewRequest("GET", "https://api.bunny.net/pullzone", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("AccessKey", "secret123")
	if _, err := dt.RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "secret123") {
		t.Fatalf("AccessKey value leaked:\n%s", out)
	}
	// Go's net/http canonicalizes header names on Set: "AccessKey" is
	// stored under the canonical form "Accesskey". Either casing is
	// acceptable in debug output as long as the value is redacted.
	if !strings.Contains(strings.ToLower(out), "accesskey: [redacted]") {
		t.Fatalf("expected AccessKey redaction marker:\n%s", out)
	}
}

// TestDebugTransport_RedactsAuthorization: a request with header
// "Authorization: Bearer xyz" logs redacted.
func TestDebugTransport_RedactsAuthorization(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	mock := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", "{}"), nil
	})
	dt := &DebugTransport{Base: mock, W: &buf}
	req, err := http.NewRequest("GET", "https://api.bunny.net/pullzone", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer xyz")
	if _, err := dt.RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "xyz") {
		t.Fatalf("Authorization value leaked:\n%s", out)
	}
	if !strings.Contains(out, "Authorization: [REDACTED]") {
		t.Fatalf("expected Authorization redacted:\n%s", out)
	}
}

// TestDebugTransport_RedactsCookieTokenPasswordSecretApiKey: every header
// in the redaction list is masked (case-insensitive).
func TestDebugTransport_RedactsCookieTokenPasswordSecretApiKey(t *testing.T) {
	t.Parallel()
	cases := []struct {
		header string
		value  string
	}{
		{"Cookie", "session=abc"},
		{"Token", "tok_123"},
		{"Password", "p4ssword!"},
		{"Secret", "shh_456"},
		{"Api-Key", "ak_789"},
		{"Api_Key", "ak_underscore"},
		{"ApiKey", "ak_compact"},
		{"COOKIE", "upper_case_cookie"},
		{"authorization", "lower_case_auth"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.header, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			mock := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				return newResponse(r, 200, "application/json", "{}"), nil
			})
			dt := &DebugTransport{Base: mock, W: &buf}
			req, err := http.NewRequest("GET", "https://api.bunny.net/pullzone", nil)
			if err != nil {
				t.Fatalf("new request: %v", err)
			}
			req.Header.Set(tc.header, tc.value)
			if _, err := dt.RoundTrip(req); err != nil {
				t.Fatalf("RoundTrip: %v", err)
			}
			out := buf.String()
			if strings.Contains(out, tc.value) {
				t.Fatalf("%s value %q leaked in output:\n%s", tc.header, tc.value, out)
			}
			if !strings.Contains(out, "[REDACTED]") {
				t.Fatalf("expected [REDACTED] marker for %s:\n%s", tc.header, out)
			}
		})
	}
}

// TestDebugTransport_LogsResponseStatusAndContentLength: a 200 response
// with ContentLength: 1234 logs "DEBUG < 200 OK\n" then
// "DEBUG < body: 1234 bytes\n".
func TestDebugTransport_LogsResponseStatusAndContentLength(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	mock := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		resp := newResponse(r, 200, "application/json", "{}")
		resp.ContentLength = 1234
		return resp, nil
	})
	dt := &DebugTransport{Base: mock, W: &buf}
	req, err := http.NewRequest("GET", "https://api.bunny.net/pullzone", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if _, err := dt.RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "DEBUG < 200 OK") {
		t.Fatalf("missing status line:\n%s", out)
	}
	if !strings.Contains(out, "DEBUG < body: 1234 bytes") {
		t.Fatalf("missing content-length line:\n%s", out)
	}
}

// TestDebugTransport_DoesNotLogResponseBody: response body content
// (e.g. "sensitive_secret_xyz") never appears in W output — only the
// byte length.
func TestDebugTransport_DoesNotLogResponseBody(t *testing.T) {
	t.Parallel()
	const bodyMarker = "sensitive_secret_xyz"
	var buf bytes.Buffer
	mock := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		resp := newResponse(r, 200, "application/json", `{"data":"`+bodyMarker+`"}`)
		resp.ContentLength = int64(len(`{"data":"` + bodyMarker + `"}`))
		return resp, nil
	})
	dt := &DebugTransport{Base: mock, W: &buf}
	req, err := http.NewRequest("GET", "https://api.bunny.net/pullzone", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if _, err := dt.RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	if strings.Contains(buf.String(), bodyMarker) {
		t.Fatalf("body content leaked into debug output:\n%s", buf.String())
	}
}

// TestDebugTransport_StdoutUnaffected: full App.Run integration with
// --debug --output json is wired in 03-08 (TestDebug_OutputJSONStdoutClean).
// This stub remains a placeholder until the wireup plan lands.
func TestDebugTransport_StdoutUnaffected(t *testing.T) {
	t.Skip("PLAN_3-08: covered by TestDebug_OutputJSONStdoutClean once App.Run wires DebugTransport")
}

// TestRedactHeaders_PatternList: redactHeaders helper masks AccessKey,
// Authorization, Cookie, X-Api-Key, ApiKey, Api-Key, secret, token,
// password (all case-insensitive). Unrelated headers (Content-Type,
// Accept, User-Agent) pass through unchanged.
func TestRedactHeaders_PatternList(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input http.Header
		mask  []string // headers expected to be [REDACTED]
		keep  []string // headers expected to pass through
	}{
		{
			"basic auth headers",
			http.Header{"AccessKey": {"x"}, "Authorization": {"y"}, "Content-Type": {"json"}},
			[]string{"AccessKey", "Authorization"},
			[]string{"Content-Type"},
		},
		{
			"case-insensitive",
			http.Header{"COOKIE": {"a"}, "Token": {"b"}, "PASSWORD": {"c"}},
			[]string{"COOKIE", "Token", "PASSWORD"},
			nil,
		},
		{
			"api key variants",
			http.Header{"Api-Key": {"x"}, "API_KEY": {"y"}, "ApiKey": {"z"}},
			[]string{"Api-Key", "API_KEY", "ApiKey"},
			nil,
		},
		{
			"non-secret",
			http.Header{"Content-Type": {"json"}, "User-Agent": {"burrow"}, "Accept": {"*/*"}},
			nil,
			[]string{"Content-Type", "User-Agent", "Accept"},
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out := redactHeaders(tt.input)
			// Raw map access — redactHeaders preserves the caller's key
			// casing exactly (no canonicalization), so a test using
			// non-canonical keys like "COOKIE" must look them up raw.
			for _, k := range tt.mask {
				vs, ok := out[k]
				if !ok || len(vs) == 0 {
					t.Errorf("expected redacted entry for %q, got missing", k)
					continue
				}
				if vs[0] != "[REDACTED]" {
					t.Errorf("expected %q redacted, got %q", k, vs[0])
				}
			}
			for _, k := range tt.keep {
				vs, ok := out[k]
				if !ok || len(vs) == 0 {
					t.Errorf("expected passthrough entry for %q, got missing", k)
					continue
				}
				if vs[0] == "[REDACTED]" {
					t.Errorf("unexpected redaction of %q", k)
				}
				// passthrough preserves original value
				if got, want := vs[0], tt.input[k][0]; got != want {
					t.Errorf("%q passthrough: got %q want %q", k, got, want)
				}
			}
			// caller's input map must not be mutated
			for k, vs := range tt.input {
				for i, v := range vs {
					if got := tt.input[k][i]; got != v {
						t.Errorf("redactHeaders mutated input %q[%d]: got %q want %q", k, i, got, v)
					}
				}
			}
		})
	}
}
