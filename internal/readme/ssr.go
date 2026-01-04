package readme

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"strings"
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

func extractDataInitialProps(htmlDoc []byte) ([]byte, error) {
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
	decoded := html.UnescapeString(encoded)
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
