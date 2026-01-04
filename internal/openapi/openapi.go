package openapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/sandwich/burrow/internal/contracts"
)

type spec struct {
	OpenAPI string `json:"openapi,omitempty"`
	Swagger string `json:"swagger,omitempty"`

	Servers []server `json:"servers,omitempty"`

	// Swagger 2.0 fields.
	Host     string   `json:"host,omitempty"`
	BasePath string   `json:"basePath,omitempty"`
	Schemes  []string `json:"schemes,omitempty"`

	Paths map[string]map[string]operation `json:"paths,omitempty"`
}

type server struct {
	URL string `json:"url,omitempty"`
}

type operation struct {
	OperationID string `json:"operationId,omitempty"`
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
}

func ExtractEndpoints(doc []byte, docsURL string) ([]contracts.Endpoint, error) {
	doc = bytesTrimSpace(doc)
	if len(doc) == 0 {
		return nil, errors.New("openapi document is empty")
	}

	var s spec
	if err := json.Unmarshal(doc, &s); err != nil {
		return nil, fmt.Errorf("parse openapi JSON: %w", err)
	}
	if len(s.Paths) == 0 {
		return nil, errors.New("openapi document has no paths")
	}

	baseURL := strings.TrimSpace(firstServerURL(s))

	var out []contracts.Endpoint
	for path, methods := range s.Paths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		for method, op := range methods {
			m := strings.ToUpper(strings.TrimSpace(method))
			if !isHTTPMethod(m) {
				continue
			}
			e := contracts.Endpoint{
				ID:      strings.TrimSpace(op.OperationID),
				Method:  m,
				Path:    path,
				BaseURL: baseURL,
				DocsURL: strings.TrimSpace(docsURL),
			}
			desc := strings.TrimSpace(op.Summary)
			if desc == "" {
				desc = strings.TrimSpace(op.Description)
			}
			e.Description = desc
			out = append(out, e)
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Method != out[j].Method {
			return out[i].Method < out[j].Method
		}
		return out[i].Path < out[j].Path
	})

	return out, nil
}

func firstServerURL(s spec) string {
	for _, srv := range s.Servers {
		if strings.TrimSpace(srv.URL) != "" {
			return strings.TrimSpace(srv.URL)
		}
	}
	if strings.TrimSpace(s.Swagger) == "" {
		return ""
	}

	host := strings.TrimSpace(s.Host)
	if host == "" {
		return ""
	}
	scheme := ""
	for _, sc := range s.Schemes {
		sc = strings.TrimSpace(sc)
		if sc == "" {
			continue
		}
		scheme = sc
		break
	}
	if scheme == "" {
		scheme = "https"
	}
	basePath := strings.TrimSpace(s.BasePath)
	return scheme + "://" + host + basePath
}

func bytesTrimSpace(b []byte) []byte {
	i := 0
	for i < len(b) && (b[i] == ' ' || b[i] == '\n' || b[i] == '\r' || b[i] == '\t') {
		i++
	}
	j := len(b)
	for j > i && (b[j-1] == ' ' || b[j-1] == '\n' || b[j-1] == '\r' || b[j-1] == '\t') {
		j--
	}
	return b[i:j]
}

func isHTTPMethod(m string) bool {
	switch m {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return true
	default:
		return false
	}
}
