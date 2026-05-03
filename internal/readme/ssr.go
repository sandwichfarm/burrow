package readme

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	stdhtml "html"
	"io"
	"strings"

	"golang.org/x/net/html"
)

type HubProps struct {
	APIDefinitions []APIDefinition  `json:"apiDefinitions,omitempty"`
	Sidebar        []SidebarSection `json:"sidebar,omitempty"`
	Document       HubDocument      `json:"document,omitempty"`
	OASPublicURL   string           `json:"oasPublicUrl,omitempty"`
	ReqURL         string           `json:"reqUrl,omitempty"`
}

type APIDefinition struct {
	Filename string              `json:"filename,omitempty"`
	Type     string              `json:"type,omitempty"`
	URI      string              `json:"uri,omitempty"`
	Source   APIDefinitionSource `json:"source,omitempty"`
}

type APIDefinitionSource struct {
	SyncURL string `json:"sync_url,omitempty"`
}

type SidebarSection struct {
	Title string        `json:"title,omitempty"`
	URI   string        `json:"uri,omitempty"`
	Pages []SidebarPage `json:"pages,omitempty"`
}

type SidebarPage struct {
	Type  string        `json:"type,omitempty"`
	Title string        `json:"title,omitempty"`
	Slug  string        `json:"slug,omitempty"`
	URI   string        `json:"uri,omitempty"`
	Pages []SidebarPage `json:"pages,omitempty"`
}

type HubDocument struct {
	Type string `json:"type,omitempty"`
	Slug string `json:"slug,omitempty"`
	URI  string `json:"uri,omitempty"`

	API HubAPI `json:"api,omitempty"`
}

type HubAPI struct {
	Method string          `json:"method,omitempty"`
	Path   string          `json:"path,omitempty"`
	Schema json.RawMessage `json:"schema,omitempty"`
	Source string          `json:"source,omitempty"`
	URI    string          `json:"uri,omitempty"`
}

func ParseInitialProps(htmlDoc []byte) (HubProps, error) {
	raw, err := extractDataInitialProps(htmlDoc)
	if err != nil {
		return HubProps{}, err
	}

	var props HubProps
	if err := json.Unmarshal(raw, &props); err != nil {
		return HubProps{}, fmt.Errorf("parse ssr-props JSON: %w", err)
	}
	return props, nil
}

// ExtractRawProps returns the raw JSON bytes from the SSR script tag,
// exposed so callers can run shape checks (CheckShape) without re-marshalling
// the parsed HubProps. 01-06 contracts_cmd.go wireup consumes this to call
// CheckShape after ParseInitialProps.
func ExtractRawProps(htmlDoc []byte) ([]byte, error) {
	return extractDataInitialProps(htmlDoc)
}

// extractDataInitialProps dispatches to the x/net/html tokenizer-based walker
// first, falling back to the legacy string-search extractor on walker failure.
// On total failure the walker error is returned for the clearer diagnostic.
func extractDataInitialProps(htmlDoc []byte) ([]byte, error) {
	b, err := extractDataInitialPropsHTML(htmlDoc)
	if err == nil {
		return b, nil
	}
	if b2, err2 := extractDataInitialPropsRegex(htmlDoc); err2 == nil {
		return b2, nil
	}
	return nil, err
}

// extractDataInitialPropsHTML walks htmlDoc with golang.org/x/net/html's
// streaming tokenizer, looking for `<script id="ssr-props" data-initial-props="...">`
// and returning the decoded JSON contents of the data-initial-props attribute.
//
// Tokenizer attribute byte slices are reused across iterations (per the x/net
// godoc and 01-RESEARCH Pitfall §2) so we copy via `string(v)` before retaining.
// HTML entities are decoded defensively via stdlib `html.UnescapeString` —
// idempotent on already-decoded text per 01-RESEARCH Pitfall §6.
func extractDataInitialPropsHTML(htmlDoc []byte) ([]byte, error) {
	if len(htmlDoc) == 0 {
		return nil, errors.New("HTML is empty")
	}
	z := html.NewTokenizer(bytes.NewReader(htmlDoc))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			if errors.Is(z.Err(), io.EOF) {
				return nil, errors.New(`ssr-props script tag not found (id="ssr-props")`)
			}
			return nil, z.Err()
		}
		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			continue
		}
		name, hasAttr := z.TagName()
		if string(name) != "script" || !hasAttr {
			continue
		}
		var initial string
		var isSSR bool
		for {
			k, v, more := z.TagAttr()
			switch string(k) {
			case "id":
				if string(v) == "ssr-props" {
					isSSR = true
				}
			case "data-initial-props":
				initial = string(v) // string(...) copies; safe across iterations.
			}
			if !more {
				break
			}
		}
		if isSSR && initial != "" {
			decoded := stdhtml.UnescapeString(initial)
			decoded = strings.TrimSpace(decoded)
			if decoded == "" {
				return nil, errors.New("ssr-props data attribute is empty")
			}
			return []byte(decoded), nil
		}
	}
}

// extractDataInitialPropsRegex is the legacy string-search SSR extractor,
// preserved as a fallback when the x/net/html walker rejects the document
// (e.g. unterminated tags that the tokenizer treats as ErrorToken before
// reaching the script tag). Logic unchanged from the pre-01-05 implementation.
func extractDataInitialPropsRegex(htmlDoc []byte) ([]byte, error) {
	if len(htmlDoc) == 0 {
		return nil, errors.New("HTML is empty")
	}

	s := string(htmlDoc)

	tagIdx := strings.Index(s, `id="ssr-props"`)
	if tagIdx < 0 {
		tagIdx = strings.Index(s, `id='ssr-props'`)
	}
	if tagIdx < 0 {
		return nil, errors.New(`ssr-props script tag not found (id="ssr-props")`)
	}

	attr := "data-initial-props="
	attrIdx := strings.Index(s[tagIdx:], attr)
	if attrIdx < 0 {
		return nil, errors.New(`ssr-props data attribute not found (data-initial-props="...")`)
	}
	attrIdx += tagIdx + len(attr)
	if attrIdx >= len(s) {
		return nil, errors.New("ssr-props data attribute is truncated")
	}

	quote := s[attrIdx]
	if quote != '"' && quote != '\'' {
		return nil, fmt.Errorf("unexpected ssr-props data attribute quote %q", quote)
	}
	attrIdx++

	end := strings.IndexByte(s[attrIdx:], quote)
	if end < 0 {
		return nil, errors.New("unterminated ssr-props data attribute")
	}

	encoded := s[attrIdx : attrIdx+end]
	decoded := stdhtml.UnescapeString(encoded)
	decoded = strings.TrimSpace(decoded)
	if decoded == "" {
		return nil, errors.New("ssr-props data attribute is empty")
	}
	return []byte(decoded), nil
}

func FindFirstEndpointSlug(pages []SidebarPage) string {
	var walk func([]SidebarPage) string
	walk = func(in []SidebarPage) string {
		for _, p := range in {
			if strings.EqualFold(p.Type, "endpoint") && strings.TrimSpace(p.Slug) != "" {
				return p.Slug
			}
			if slug := walk(p.Pages); slug != "" {
				return slug
			}
		}
		return ""
	}
	return walk(pages)
}
