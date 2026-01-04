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

func TestScrape_EnqueueThenRun_UpdatesContract(t *testing.T) {
	t.Parallel()

	docURL := "https://docs.example.test/page"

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
			if r.URL.String() == docURL {
				return newResponse(r, 200, "text/html", "<pre>GET /pullzone</pre>"), nil
			}
			return newResponse(r, 404, "text/plain", "not found"), nil
		}),
	}

	if code := app.Run(context.Background(), []string{"scrape", "enqueue", "--url", docURL}); code != 0 {
		t.Fatalf("enqueue failed: %d (stderr: %s)", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := app.Run(context.Background(), []string{"scrape", "run", "--max", "1"}); code != 0 {
		t.Fatalf("run failed: %d (stderr: %s)", code, errBuf.String())
	}

	contractPath := filepath.Join(cfgDir, "contract.json")
	contract, err := contracts.Load(contractPath)
	if err != nil {
		t.Fatalf("Load contract: %v", err)
	}
	if err := contracts.Validate(contract); err != nil {
		t.Fatalf("Validate contract: %v", err)
	}
	found := false
	for _, e := range contract.Endpoints {
		if e.Method == "GET" && e.Path == "/pullzone" {
			found = true
			break
		}
	}
	if !found {
		b, _ := json.Marshal(contract)
		t.Fatalf("expected endpoint GET /pullzone, got: %s", string(b))
	}

	queuePath := filepath.Join(cfgDir, "scrape-queue.json")
	q, err := scrape.Load(queuePath)
	if err != nil {
		t.Fatalf("Load queue: %v", err)
	}
	if len(q.Jobs) != 1 || q.Jobs[0].Status != scrape.StatusDone {
		t.Fatalf("expected 1 done job, got: %#v", q.Jobs)
	}
}
