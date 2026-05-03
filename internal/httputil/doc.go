// Package httputil provides bounded HTTP body reads, a per-host token-bucket
// rate limiter, and a method-gated retry transport with full-jitter exponential
// backoff. All transport pieces compose as http.RoundTripper middleware.
package httputil
