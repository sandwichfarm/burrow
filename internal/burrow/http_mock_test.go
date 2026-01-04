package burrow

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func newResponse(req *http.Request, statusCode int, contentType string, body string) *http.Response {
	statusText := http.StatusText(statusCode)
	status := fmt.Sprintf("%d %s", statusCode, statusText)
	if statusText == "" {
		status = fmt.Sprintf("%d", statusCode)
	}

	h := make(http.Header)
	if contentType != "" {
		h.Set("Content-Type", contentType)
	}

	return &http.Response{
		StatusCode: statusCode,
		Status:     status,
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}

