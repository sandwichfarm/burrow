package httputil

import "net/http"

// Options configures the composed transport returned by NewTransport.
//
// Base is an optional override for the innermost http.RoundTripper. In
// production callers leave it nil and NewTransport clones
// http.DefaultTransport. Tests inject a mock RoundTripper here to observe
// the post-middleware request stream without hitting the network.
type Options struct {
	Base  http.RoundTripper
	Rate  RateLimitOptions
	Retry RetryOptions
}

// NewTransport returns the standard burrow HTTP transport: a per-host
// rate-limited middleware wrapping a method-gated retry middleware
// wrapping a base RoundTripper.
//
// Wrap order matters:
//
//   - outer = RateLimitedTransport — delays before each (re)attempt so
//     retries pay the rate-limit cost.
//   - inner = RetryTransport       — observes only post-rate-limit RoundTrips.
//   - base  = opts.Base if set, else a clone of http.DefaultTransport
//     (we Clone so we never mutate the package-global transport).
func NewTransport(opts Options) http.RoundTripper {
	base := opts.Base
	if base == nil {
		if dt, ok := http.DefaultTransport.(*http.Transport); ok {
			base = dt.Clone()
		}
	}
	retry := &RetryTransport{Base: base, Opts: opts.Retry}
	rate := &RateLimitedTransport{
		Base:  retry,
		Rate:  opts.Rate.Rate,
		Burst: opts.Rate.Burst,
		Now:   opts.Rate.Now,
	}
	return rate
}
