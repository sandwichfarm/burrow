package bunny

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const AccessKeyHeader = "AccessKey"

type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client struct {
	BaseURL   *url.URL
	AccessKey string
	HTTP      Doer
	UserAgent string
}

func NewClient(baseURL string, accessKey string, httpClient Doer) (*Client, error) {
	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("base URL is empty")
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("base URL must include scheme and host: %q", baseURL)
	}
	if httpClient == nil {
		return nil, errors.New("http client is nil")
	}
	return &Client{
		BaseURL:   u,
		AccessKey: accessKey,
		HTTP:      httpClient,
		UserAgent: "burrow",
	}, nil
}

func (c *Client) NewRequest(ctx context.Context, method, pathOrURL string, body io.Reader) (*http.Request, error) {
	if c == nil || c.BaseURL == nil {
		return nil, errors.New("client is not initialized")
	}

	u, err := url.Parse(pathOrURL)
	if err != nil {
		return nil, fmt.Errorf("parse URL/path: %w", err)
	}
	if !u.IsAbs() {
		u = c.BaseURL.ResolveReference(u)
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	if strings.TrimSpace(c.AccessKey) != "" {
		req.Header.Set(AccessKeyHeader, c.AccessKey)
	}
	return req, nil
}

