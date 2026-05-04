package burrow

import (
	"bytes"
	"net/http"
	"testing"
)

// TestDebugTransport_LogsMethodAndURL: DebugTransport writes
// "DEBUG > GET https://api.bunny.net/x\n" to W when wrapping a
// roundTripperFunc that returns 200. Asserted in 03-05.
func TestDebugTransport_LogsMethodAndURL(t *testing.T) {
	t.Skip("PLAN_3-05: implementation pending")
	t.Parallel()
	var buf bytes.Buffer
	dt := &DebugTransport{Base: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return newResponse(r, 200, "application/json", "{}"), nil
	}), W: &buf}
	_ = dt
}

// TestDebugTransport_RedactsAccessKey: a request with header
// "AccessKey: secret123" logs as "DEBUG >   AccessKey: [REDACTED]\n" —
// the literal value never appears in W output. Pins UX-05 redaction.
// Asserted in 03-05.
func TestDebugTransport_RedactsAccessKey(t *testing.T) {
	t.Skip("PLAN_3-05: implementation pending")
	t.Parallel()
	var buf bytes.Buffer
	dt := &DebugTransport{W: &buf}
	_ = dt
}

// TestDebugTransport_RedactsAuthorization: a request with header
// "Authorization: Bearer xyz" logs redacted. Match is case-insensitive.
// Asserted in 03-05.
func TestDebugTransport_RedactsAuthorization(t *testing.T) {
	t.Skip("PLAN_3-05: implementation pending")
	t.Parallel()
}

// TestDebugTransport_RedactsCookieTokenPasswordSecretApiKey: every header
// in the redaction list — cookie, token, password, secret, api_key,
// api-key, apikey — is masked (case-insensitive). Asserted in 03-05.
func TestDebugTransport_RedactsCookieTokenPasswordSecretApiKey(t *testing.T) {
	t.Skip("PLAN_3-05: implementation pending")
	t.Parallel()
}

// TestDebugTransport_LogsResponseStatusAndContentLength: a 200 response
// with Content-Length: 1234 logs "DEBUG < 200 OK\n" then
// "DEBUG < body: 1234 bytes\n". Asserted in 03-05.
func TestDebugTransport_LogsResponseStatusAndContentLength(t *testing.T) {
	t.Skip("PLAN_3-05: implementation pending")
	t.Parallel()
}

// TestDebugTransport_DoesNotLogResponseBody: response body content
// (e.g. "sensitive") never appears in W output — only the byte length.
// Pins privacy invariant from CONTEXT.md "What's logged" decision.
// Asserted in 03-05.
func TestDebugTransport_DoesNotLogResponseBody(t *testing.T) {
	t.Skip("PLAN_3-05: implementation pending")
	t.Parallel()
}

// TestDebugTransport_StdoutUnaffected: through a full App.Run with
// --debug --output json, stdout contains valid JSON only — no DEBUG
// bytes leak to stdout. Pins UX-05 cross-stream guarantee. Asserted in
// 03-05.
func TestDebugTransport_StdoutUnaffected(t *testing.T) {
	t.Skip("PLAN_3-05: implementation pending")
	t.Parallel()
}

// TestRedactHeaders_PatternList: redactHeaders helper masks AccessKey,
// Authorization, Cookie, X-Api-Key, ApiKey, Api-Key, secret, token,
// password (all case-insensitive). Unrelated headers (Content-Type,
// Accept, User-Agent) pass through unchanged. Asserted in 03-05.
func TestRedactHeaders_PatternList(t *testing.T) {
	t.Skip("PLAN_3-05: implementation pending")
	t.Parallel()
	h := http.Header{}
	_ = redactHeaders(h)
}
