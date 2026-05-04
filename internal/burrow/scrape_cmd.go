package burrow

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sandwich/burrow/internal/cli"
	"github.com/sandwich/burrow/internal/contracts"
	"github.com/sandwich/burrow/internal/httputil"
	"github.com/sandwich/burrow/internal/scrape"
)

type analyzerInput struct {
	URL      string             `json:"url"`
	HTML     string             `json:"html"`
	Contract contracts.Contract `json:"contract"`
}

func scrapeCommand(a *App, deps appDeps) *cli.Command {
	defaultQueuePath := defaultScrapeQueuePath(a, deps)
	defaultSnapshotDir := defaultScrapeSnapshotDir(a, deps)
	defaultContract := defaultContractPath(a, deps)

	var enqueueURL string
	var enqueueKind string

	var sitemapURL string
	var sitemapKind string
	var sitemapFilter string
	var sitemapMax int
	var sitemapQueuePath string

	var listQueuePath string

	var runQueuePath string
	var runSnapshotDir string
	var runContractPath string
	var runMax int

	return &cli.Command{
		Name:    "scrape",
		Summary: "Queue and run Bunny.net API doc scraping jobs (LLM-assisted optional)",
		Subcommands: []*cli.Command{
			{
				Name:    "enqueue",
				Summary: "Add a scrape job to the queue",
				Usage:   "burrow scrape enqueue --url <docs-url> [--kind api-ref]",
				Examples: []string{
					"burrow scrape enqueue --url https://docs.bunny.net/reference/pullzonepublic_index",
					"burrow scrape enqueue --url https://docs.bunny.net/reference/storagezonepublic_index --kind api-ref",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&enqueueURL, "url", "", "Docs URL to fetch and analyze")
					fs.StringVar(&enqueueKind, "kind", "api-ref", "Job kind label (informational)")
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					if strings.TrimSpace(enqueueURL) == "" {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("--url is required")}
					}

					q, err := scrape.Load(defaultQueuePath)
					if err != nil {
						return err
					}
					job, err := scrape.NewJob(enqueueURL, a.Now().UTC())
					if err != nil {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: err}
					}
					job.Kind = enqueueKind
					q.Jobs = append(q.Jobs, job)
					if err := scrape.Save(defaultQueuePath, q); err != nil {
						return err
					}
					_, _ = fmt.Fprintf(a.Out, "Enqueued %s\n", job.ID)
					_, _ = fmt.Fprintf(a.Out, "Queue: %s\n", defaultQueuePath)
					return nil
				},
			},
			{
				Name:    "sitemap",
				Summary: "Enqueue scrape jobs from a sitemap.xml (URL set or index)",
				Usage:   "burrow scrape sitemap --url <sitemap-url> [--filter <substr>] [--max N] [--kind api-ref] [--queue <file>]",
				Examples: []string{
					"burrow scrape sitemap --url https://docs.bunny.net/sitemap.xml",
					"burrow scrape sitemap --url https://docs.bunny.net/sitemap.xml --filter /reference/ --max 50",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&sitemapURL, "url", "", "Sitemap URL to fetch (usually sitemap.xml)")
					fs.StringVar(&sitemapFilter, "filter", "", "Only enqueue URLs containing this substring")
					fs.IntVar(&sitemapMax, "max", 0, "Max URLs to enqueue (0 = all)")
					fs.StringVar(&sitemapKind, "kind", "api-ref", "Job kind label (informational)")
					fs.StringVar(&sitemapQueuePath, "queue", defaultQueuePath, "Queue file path")
				},
				Run: func(ctx context.Context, args []string) error {
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					if strings.TrimSpace(sitemapURL) == "" {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("--url is required")}
					}
					if sitemapMax < 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("--max must be >= 0")}
					}

					httpClient := deps.HTTP
					if httpClient == nil {
						httpClient = &http.Client{Timeout: 30 * time.Second}
					}

					urls, err := fetchSitemap(ctx, httpClient, a.Env, sitemapURL)
					if err != nil {
						return err
					}
					if len(urls) == 0 {
						return cli.ExitCodeError{Code: cli.ExitError, Err: fmt.Errorf("no URLs found in sitemap")}
					}

					q, err := scrape.Load(sitemapQueuePath)
					if err != nil {
						return err
					}

					existing := make(map[string]struct{}, len(q.Jobs))
					for _, j := range q.Jobs {
						existing[j.URL] = struct{}{}
					}

					filter := strings.TrimSpace(sitemapFilter)
					now := a.Now().UTC()
					added := 0
					for _, u := range urls {
						if filter != "" && !strings.Contains(u, filter) {
							continue
						}
						if _, ok := existing[u]; ok {
							continue
						}
						job, err := scrape.NewJob(u, now)
						if err != nil {
							return err
						}
						job.Kind = sitemapKind
						q.Jobs = append(q.Jobs, job)
						existing[u] = struct{}{}
						added++
						if sitemapMax > 0 && added >= sitemapMax {
							break
						}
					}

					if err := scrape.Save(sitemapQueuePath, q); err != nil {
						return err
					}
					_, _ = fmt.Fprintf(a.Out, "Enqueued %d URLs\n", added)
					_, _ = fmt.Fprintf(a.Out, "Queue: %s\n", sitemapQueuePath)
					return nil
				},
			},
			{
				Name:    "list",
				Summary: "List queued scrape jobs",
				Usage:   "burrow scrape list [--queue <file>]",
				Examples: []string{
					"burrow scrape list",
					"burrow scrape list --queue ./my-queue.json",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.StringVar(&listQueuePath, "queue", defaultQueuePath, "Queue file path")
				},
				Run: func(ctx context.Context, args []string) error {
					_ = ctx
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}
					q, err := scrape.Load(listQueuePath)
					if err != nil {
						return err
					}
					if len(q.Jobs) == 0 {
						_, _ = fmt.Fprintln(a.Out, "(empty)")
						return nil
					}
					for _, j := range q.Jobs {
						_, _ = fmt.Fprintf(a.Out, "%s\t%s\t%s\n", j.ID, j.Status, j.URL)
					}
					return nil
				},
			},
			{
				Name:    "run",
				Summary: "Run queued scrape jobs",
				Usage:   "burrow scrape run [--max N] [--queue <file>] [--snapshots <dir>] [--contract <file>]",
				Examples: []string{
					"burrow scrape run",
					"burrow scrape run --max 10",
					"BURROW_LLM_ANALYZER=/usr/local/bin/burrow-analyzer burrow scrape run",
				},
				Flags: func(fs *flag.FlagSet) {
					fs.IntVar(&runMax, "max", 0, "Max number of pending jobs to process (0 = all)")
					fs.StringVar(&runQueuePath, "queue", defaultQueuePath, "Queue file path")
					fs.StringVar(&runSnapshotDir, "snapshots", defaultSnapshotDir, "Directory to write HTML snapshots")
					fs.StringVar(&runContractPath, "contract", defaultContract, "Contract file path to update")
				},
				Run: func(ctx context.Context, args []string) error {
					if len(args) != 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("unexpected args")}
					}

					q, err := scrape.Load(runQueuePath)
					if err != nil {
						return err
					}

					if runMax < 0 {
						return cli.ExitCodeError{Code: cli.ExitUsage, Err: fmt.Errorf("--max must be >= 0")}
					}

					httpClient := deps.HTTP
					if httpClient == nil {
						httpClient = &http.Client{Timeout: 30 * time.Second}
					}

					analyzerExe := strings.TrimSpace(a.Env("BURROW_LLM_ANALYZER"))
					if analyzerExe != "" {
						_, _ = fmt.Fprintf(a.Err, "Analyzer: %s\n", analyzerExe)
					} else {
						_, _ = fmt.Fprintln(a.Err, "Analyzer: (heuristic)")
					}

					processed := 0
					failed := 0

					for i := range q.Jobs {
						if q.Jobs[i].Status != scrape.StatusPending {
							continue
						}
						if runMax > 0 && processed >= runMax {
							break
						}

						job := &q.Jobs[i]
						job.Status = scrape.StatusRunning
						job.Attempts++
						job.StartedAt = a.Now().UTC()
						job.LastError = ""
						if err := scrape.Save(runQueuePath, q); err != nil {
							return err
						}

						html, sha, snapPath, err := fetchSnapshot(ctx, httpClient, a.Env, runSnapshotDir, job.ID, job.URL)
						if err != nil {
							job.Status = scrape.StatusFailed
							job.LastError = err.Error()
							job.FinishedAt = a.Now().UTC()
							_ = scrape.Save(runQueuePath, q)
							failed++
							continue
						}
						job.SnapshotPath = snapPath

						contract, err := contracts.Load(runContractPath)
						if err != nil {
							job.Status = scrape.StatusFailed
							job.LastError = err.Error()
							job.FinishedAt = a.Now().UTC()
							_ = scrape.Save(runQueuePath, q)
							failed++
							continue
						}

						contract.UpdatedAt = a.Now().UTC()
						contract.UpsertSource(contracts.SourceSpec{
							URL:       job.URL,
							FetchedAt: job.StartedAt,
							SHA256:    sha,
						})

						if analyzerExe != "" && a.Exec != nil {
							updated, err := runExternalAnalyzer(ctx, a.Exec, analyzerExe, job.URL, html, contract)
							if err != nil {
								job.Status = scrape.StatusFailed
								job.LastError = err.Error()
								job.FinishedAt = a.Now().UTC()
								_ = scrape.Save(runQueuePath, q)
								failed++
								continue
							}
							contract = updated
						} else {
							endpoints := scrape.ExtractEndpoints(string(html), job.URL)
							contract.UpsertEndpoints(endpoints)
						}

						if err := contracts.Validate(contract); err != nil {
							job.Status = scrape.StatusFailed
							job.LastError = err.Error()
							job.FinishedAt = a.Now().UTC()
							_ = scrape.Save(runQueuePath, q)
							failed++
							continue
						}
						if err := contracts.Save(runContractPath, contract); err != nil {
							job.Status = scrape.StatusFailed
							job.LastError = err.Error()
							job.FinishedAt = a.Now().UTC()
							_ = scrape.Save(runQueuePath, q)
							failed++
							continue
						}

						job.Status = scrape.StatusDone
						job.FinishedAt = a.Now().UTC()
						if err := scrape.Save(runQueuePath, q); err != nil {
							return err
						}

						processed++
						_, _ = fmt.Fprintf(a.Out, "OK %s (%s)\n", job.ID, job.URL)
					}

					if processed == 0 {
						_, _ = fmt.Fprintln(a.Out, "No pending jobs")
					}
					if failed > 0 {
						return cli.ExitCodeError{Code: cli.ExitError}
					}
					return nil
				},
			},
		},
	}
}

type sitemapURLSet struct {
	URLs []struct {
		Loc string `xml:"loc"`
	} `xml:"url"`
}

type sitemapIndex struct {
	Sitemaps []struct {
		Loc string `xml:"loc"`
	} `xml:"sitemap"`
}

func fetchSitemap(ctx context.Context, httpClient *http.Client, env func(string) string, root string) ([]string, error) {
	type item struct {
		url   string
		depth int
	}
	const maxDepth = 3

	var out []string
	seenPages := map[string]struct{}{}
	seenURLs := map[string]struct{}{}

	queue := []item{{url: root, depth: 0}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.depth > maxDepth {
			continue
		}
		if _, ok := seenPages[cur.url]; ok {
			continue
		}
		seenPages[cur.url] = struct{}{}

		b, err := fetchText(ctx, httpClient, env, cur.url)
		if err != nil {
			return nil, err
		}

		var idx sitemapIndex
		if err := xml.Unmarshal(b, &idx); err == nil && len(idx.Sitemaps) > 0 {
			for _, s := range idx.Sitemaps {
				u := strings.TrimSpace(s.Loc)
				if u == "" {
					continue
				}
				queue = append(queue, item{url: u, depth: cur.depth + 1})
			}
			continue
		}

		var set sitemapURLSet
		if err := xml.Unmarshal(b, &set); err != nil {
			return nil, fmt.Errorf("parse sitemap: %w", err)
		}
		for _, u := range set.URLs {
			loc := strings.TrimSpace(u.Loc)
			if loc == "" {
				continue
			}
			if _, ok := seenURLs[loc]; ok {
				continue
			}
			seenURLs[loc] = struct{}{}
			out = append(out, loc)
		}
	}

	return out, nil
}

func fetchText(ctx context.Context, httpClient *http.Client, env func(string) string, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/xml,text/xml,text/plain;q=0.9,*/*;q=0.8")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := httputil.BoundedRead(resp.Body, 4*1024)
		return nil, fmt.Errorf("fetch %s: %s (%s)", u, resp.Status, strings.TrimSpace(string(b)))
	}
	return httputil.BoundedRead(resp.Body, httputil.MaxBodySize(env))
}

func defaultScrapeQueuePath(a *App, deps appDeps) string {
	if v := strings.TrimSpace(a.Env("BURROW_SCRAPE_QUEUE_PATH")); v != "" {
		return v
	}
	return filepath.Join(deps.Config.Dir, "scrape-queue.json")
}

func defaultScrapeSnapshotDir(a *App, deps appDeps) string {
	if v := strings.TrimSpace(a.Env("BURROW_SCRAPE_SNAPSHOT_DIR")); v != "" {
		return v
	}
	return filepath.Join(deps.Config.Dir, "scrape-snapshots")
}

func fetchSnapshot(ctx context.Context, httpClient *http.Client, env func(string) string, dir string, id string, url string) ([]byte, string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", "", err
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/json;q=0.9,*/*;q=0.8")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := httputil.BoundedRead(resp.Body, 4*1024)
		return nil, "", "", fmt.Errorf("fetch %s: %s (%s)", url, resp.Status, strings.TrimSpace(string(b)))
	}
	b, err := httputil.BoundedRead(resp.Body, httputil.MaxBodySize(env))
	if err != nil {
		return nil, "", "", err
	}

	sum := sha256.Sum256(b)
	sha := hex.EncodeToString(sum[:])

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, "", "", err
	}
	path := filepath.Join(dir, id+".html")
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return nil, "", "", err
	}
	return b, sha, path, nil
}

func runExternalAnalyzer(ctx context.Context, runner interface {
	Run(ctx context.Context, name string, args []string, stdin io.Reader) (stdout []byte, stderr []byte, err error)
}, exe string, url string, html []byte, existing contracts.Contract) (contracts.Contract, error) {
	in := analyzerInput{
		URL:      url,
		HTML:     string(html),
		Contract: existing,
	}
	b, err := json.Marshal(in)
	if err != nil {
		return contracts.Contract{}, err
	}

	stdout, stderr, err := runner.Run(ctx, exe, nil, bytes.NewReader(b))
	if err != nil {
		return contracts.Contract{}, fmt.Errorf("%s: %w (%s)", exe, err, strings.TrimSpace(string(stderr)))
	}
	var out contracts.Contract
	if err := json.Unmarshal(stdout, &out); err != nil {
		return contracts.Contract{}, fmt.Errorf("%s: invalid JSON output: %w", exe, err)
	}
	return out, nil
}
