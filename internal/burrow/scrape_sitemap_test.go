package burrow

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/sandwich/burrow/internal/contracts"
	"github.com/sandwich/burrow/internal/scrape"
)

func TestScrape_SitemapThenRun_UpdatesContract(t *testing.T) {
	t.Parallel()

	base := "https://docs.example.test"
	sitemapURL := base + "/sitemap.xml"
	page1 := base + "/page1"
	page2 := base + "/page2"

	cfgDir := t.TempDir()
	env := map[string]string{
		"BURROW_CONFIG_DIR": cfgDir,
	}

	var out bytes.Buffer
	var errBuf bytes.Buffer
	app := NewApp(BuildInfo{Version: "test"})
	app.Out = &out
	app.Err = &errBuf
	app.Env = func(k string) string { return env[k] }
	app.HTTP = &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.String() {
			case sitemapURL:
				return newResponse(r, 200, "application/xml", `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>`+page1+`</loc></url>
  <url><loc>`+page2+`</loc></url>
</urlset>`), nil
			case page1:
				return newResponse(r, 200, "text/html", "<pre>GET /a\nGET /c?x=y</pre>"), nil
			case page2:
				return newResponse(r, 200, "text/html", "<pre>POST https://api.bunny.net/b</pre>"), nil
			default:
				return newResponse(r, 404, "text/plain", "not found"), nil
			}
		}),
	}

	if code := app.Run(context.Background(), []string{"scrape", "sitemap", "--url", sitemapURL}); code != 0 {
		t.Fatalf("sitemap enqueue failed: %d (stderr: %s)", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := app.Run(context.Background(), []string{"scrape", "run"}); code != 0 {
		t.Fatalf("run failed: %d (stderr: %s)", code, errBuf.String())
	}

	contract, err := contracts.Load(filepath.Join(cfgDir, "contract.json"))
	if err != nil {
		t.Fatalf("Load contract: %v", err)
	}

	want := map[string]bool{
		"GET /a":  false,
		"POST /b": false,
		"GET /c":  false,
	}
	for _, e := range contract.Endpoints {
		want[e.Method+" "+e.Path] = true
	}
	for k, ok := range want {
		if !ok {
			b, _ := json.Marshal(contract)
			t.Fatalf("missing %s, got: %s", k, string(b))
		}
	}

	q, err := scrape.Load(filepath.Join(cfgDir, "scrape-queue.json"))
	if err != nil {
		t.Fatalf("Load queue: %v", err)
	}
	if len(q.Jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %#v", q.Jobs)
	}
	for _, j := range q.Jobs {
		if j.Status != scrape.StatusDone {
			t.Fatalf("expected all jobs done, got %#v", q.Jobs)
		}
	}
}
