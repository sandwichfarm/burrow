package httputil

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

// DefaultMaxBodySize is the default cap for BoundedRead — generous for
// OpenAPI specs (typically 10–30 MB) but bounded against memory exhaustion.
const DefaultMaxBodySize int64 = 100 * 1024 * 1024 // 100 MB

// EnvMaxBodySize is the env var that overrides DefaultMaxBodySize at runtime.
const EnvMaxBodySize = "BURROW_MAX_RESPONSE_SIZE"

// ErrTruncated is returned by BoundedRead when the source has more bytes
// than the configured cap. The returned slice contains exactly cap bytes.
var ErrTruncated = errors.New("response body exceeded size limit")

// MaxBodySize returns the configured cap, honoring the BURROW_MAX_RESPONSE_SIZE
// env var (positive int64). Falls back to DefaultMaxBodySize on unset/invalid.
func MaxBodySize(env func(string) string) int64 {
	if env == nil {
		env = os.Getenv
	}
	if v := env(EnvMaxBodySize); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			return n
		}
	}
	return DefaultMaxBodySize
}

// BoundedRead reads up to cap bytes from r. If the source exceeds cap,
// returns the truncated slice (exactly cap bytes) and an error wrapping
// ErrTruncated. If cap <= 0, uses DefaultMaxBodySize.
//
// Context cancellation and other reader errors propagate as-is so callers
// can use errors.Is(err, context.Canceled) etc.
func BoundedRead(r io.Reader, cap int64) ([]byte, error) {
	if cap <= 0 {
		cap = DefaultMaxBodySize
	}
	// Read cap+1 to detect overflow: io.LimitReader is silent at the limit
	// (returns EOF indistinguishable from the source ending exactly at cap).
	b, err := io.ReadAll(io.LimitReader(r, cap+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > cap {
		return b[:cap], fmt.Errorf("%w: read at least %d bytes (cap %d)", ErrTruncated, len(b), cap)
	}
	return b, nil
}
