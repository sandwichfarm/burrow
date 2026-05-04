package burrow

import (
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

// probeResult captures the outcome of a single connectivity probe.
type probeResult struct {
	BaseURL string
	Status  int           // 0 if no response (timeout / DNS / network error)
	Err     error         // non-nil on timeout or network error
	Elapsed time.Duration // time spent dialing+sending+receiving
}

// OK returns true if the probe got a 2xx or 4xx response (anything in
// [200, 500)). 5xx, network error, and timeout are not OK.
//
// Bunny.net's `/` paths return non-200 codes (e.g., 401 from api.bunny.net,
// 400 from storage.bunnycdn.com) — those are still "service is reachable",
// hence the broad acceptance window.
func (p probeResult) OK() bool {
	if p.Err != nil {
		return false
	}
	return p.Status >= 200 && p.Status < 500
}

// probeMaxInFlight bounds concurrent probes. Doctor probes 3-4 services
// by default; cap at 4 to avoid bursting Bunny with parallel HEADs even
// if more URLs are passed in future expansions.
const probeMaxInFlight = 4

// probeTimeout is the per-probe deadline. Independent of the parent ctx
// so a slow service doesn't make doctor hang for >5s.
const probeTimeout = 5 * time.Second

// probeBaseURLs concurrently probes urls with HEAD / requests, capped at
// probeMaxInFlight in flight at once. Each probe has a 5-second timeout
// independent of ctx (so doctor never hangs on a slow service).
//
// The httpClient SHOULD be the App.HTTP (Phase 1 transport-equipped) so
// probes inherit retry/rate-limit/bounded-reads behavior. The function
// does NOT inject any AccessKey header — probes are unauthenticated by
// design (RESEARCH.md Pitfall 6: leaking the access key via probe trace).
//
// Results are returned in the SAME ORDER as input urls.
func probeBaseURLs(ctx context.Context, httpClient *http.Client, urls []string) []probeResult {
	results := make([]probeResult, len(urls))
	if len(urls) == 0 {
		return results
	}

	sem := make(chan struct{}, probeMaxInFlight)
	var wg sync.WaitGroup

	for i, u := range urls {
		wg.Add(1)
		go func(i int, u string) {
			defer wg.Done()

			// Acquire semaphore — bounds concurrency.
			sem <- struct{}{}
			defer func() { <-sem }()

			// Independent per-probe timeout. Doctor never hangs >5s
			// per probe regardless of parent ctx.
			probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
			defer cancel()

			req, err := http.NewRequestWithContext(probeCtx, http.MethodHead, u, nil)
			if err != nil {
				results[i] = probeResult{BaseURL: u, Err: err}
				return
			}
			// Explicitly do NOT set AccessKey or any auth header.

			start := time.Now()
			resp, err := httpClient.Do(req)
			elapsed := time.Since(start)
			if err != nil {
				results[i] = probeResult{BaseURL: u, Err: err, Elapsed: elapsed}
				return
			}
			defer resp.Body.Close()
			// Drain so the connection can be reused. Bound at 4 KB —
			// HEAD responses should be empty, but be defensive.
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

			results[i] = probeResult{
				BaseURL: u,
				Status:  resp.StatusCode,
				Elapsed: elapsed,
			}
		}(i, u)
	}
	wg.Wait()
	return results
}
