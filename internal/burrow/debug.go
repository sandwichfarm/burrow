package burrow

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// DebugTransport wraps an http.RoundTripper and logs each request/response
// pair to W (typically a.Err / os.Stderr). Body content is NEVER read or
// logged — only the response Content-Length is reported. Auth headers are
// redacted via redactHeaders / shouldRedact.
//
// DebugTransport must sit OUTERMOST in the middleware stack so each
// on-the-wire retry attempt produces an independent log entry. See
// .planning/phases/03-output-formatter-ux-polish/03-RESEARCH.md
// (Pattern 7) for the composition rationale.
type DebugTransport struct {
	Base http.RoundTripper
	W    io.Writer
}

// redactRE matches (case-insensitive) the standard secret-bearing header
// names. AccessKey is handled by a separate case-insensitive equality
// check below because Go's net/http canonicalizes headers (Set("AccessKey",
// ...) stores under "Accesskey"), so a strict-case test wouldn't catch
// the canonical form that the bunny.Client actually emits on the wire.
var redactRE = regexp.MustCompile(`(?i)^(authorization|cookie|api[-_]?key|secret|token|password)$`)

// shouldRedact reports whether a header name should have its value masked.
// Match is case-insensitive for both the explicit AccessKey check and the
// regex-driven list — this matches the behavior callers expect regardless
// of whether the header was added via Set() (canonicalized) or via direct
// map assignment (preserves caller casing).
func shouldRedact(name string) bool {
	if strings.EqualFold(name, "AccessKey") {
		return true
	}
	return redactRE.MatchString(name)
}

// redactHeaders returns a shallow copy of h with secret-bearing values
// replaced by "[REDACTED]". The original h is not mutated.
func redactHeaders(h http.Header) http.Header {
	out := make(http.Header, len(h))
	for k, vs := range h {
		if shouldRedact(k) {
			out[k] = []string{"[REDACTED]"}
			continue
		}
		// Defensive copy of the slice — caller may mutate later.
		cp := make([]string, len(vs))
		copy(cp, vs)
		out[k] = cp
	}
	return out
}

// RoundTrip logs the request line + headers (redacted), invokes the base
// transport, then logs the response status + headers (redacted) +
// Content-Length. The response body is never read.
func (d *DebugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if d.W != nil {
		fmt.Fprintf(d.W, "DEBUG > %s %s\n", req.Method, req.URL.String())
		// Sort header keys for deterministic output (helps tests/golden files).
		keys := make([]string, 0, len(req.Header))
		for k := range req.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if shouldRedact(k) {
				fmt.Fprintf(d.W, "DEBUG >   %s: [REDACTED]\n", k)
				continue
			}
			for _, v := range req.Header[k] {
				fmt.Fprintf(d.W, "DEBUG >   %s: %s\n", k, v)
			}
		}
	}
	base := d.Base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if err != nil {
		if d.W != nil {
			fmt.Fprintf(d.W, "DEBUG < error: %v\n", err)
		}
		return resp, err
	}
	if d.W != nil {
		fmt.Fprintf(d.W, "DEBUG < %s\n", resp.Status)
		keys := make([]string, 0, len(resp.Header))
		for k := range resp.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if shouldRedact(k) {
				fmt.Fprintf(d.W, "DEBUG <   %s: [REDACTED]\n", k)
				continue
			}
			for _, v := range resp.Header[k] {
				fmt.Fprintf(d.W, "DEBUG <   %s: %s\n", k, v)
			}
		}
		fmt.Fprintf(d.W, "DEBUG < body: %d bytes\n", resp.ContentLength)
	}
	return resp, nil
}
