package scrape

import (
	"regexp"
	"strings"

	"github.com/sandwich/burrow/internal/contracts"
)

var endpointPattern = regexp.MustCompile(`(?i)\b(get|post|put|patch|delete|head|options)\b\s+(?:https?://[^\s"'<>/]+)?(/[^\s"'<>]+)`)

func ExtractEndpoints(html string, docsURL string) []contracts.Endpoint {
	matches := endpointPattern.FindAllStringSubmatch(html, -1)
	out := make([]contracts.Endpoint, 0, len(matches))
	seen := make(map[string]struct{}, len(matches))
	for _, m := range matches {
		if len(m) != 3 {
			continue
		}
		method := strings.ToUpper(m[1])
		path := strings.TrimSpace(m[2])
		path = strings.TrimRight(path, ".,);")
		if i := strings.IndexAny(path, "?#"); i >= 0 {
			path = path[:i]
		}
		if !strings.HasPrefix(path, "/") {
			continue
		}
		key := method + " " + path
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, contracts.Endpoint{
			Method:  method,
			Path:    path,
			DocsURL: docsURL,
		})
	}
	return out
}
