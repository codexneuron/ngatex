// Package retry implements a retry policy feature node.
package retry

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/saim-sahabir/ngatex/internal/gateway/features"
)

// Retry implements the features.Feature interface for request retries.
type Retry struct {
	mu         sync.RWMutex
	enabled    bool
	maxRetries int
	backoff    string // "fixed" or "exponential"
}

// New creates a new retry feature.
func New(maxRetries int, backoff string) *Retry {
	if backoff == "" {
		backoff = "exponential"
	}
	return &Retry{
		enabled:    true,
		maxRetries: maxRetries,
		backoff:    backoff,
	}
}

func (rt *Retry) Name() string { return "retry" }

func (rt *Retry) Configure(cfg json.RawMessage) error {
	var c struct {
		Enabled    *bool   `json:"enabled"`
		MaxRetries *int    `json:"max_retries"`
		Backoff    *string `json:"backoff"`
	}
	if err := json.Unmarshal(cfg, &c); err != nil {
		return err
	}
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if c.Enabled != nil {
		rt.enabled = *c.Enabled
	}
	if c.MaxRetries != nil {
		rt.maxRetries = *c.MaxRetries
	}
	if c.Backoff != nil {
		rt.backoff = *c.Backoff
	}
	return nil
}

func (rt *Retry) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rt.Enabled() {
			next.ServeHTTP(w, r)
			return
		}

		rt.mu.RLock()
		maxRetries := rt.maxRetries
		backoff := rt.backoff
		rt.mu.RUnlock()

		// Buffer the request body so retries can re-read it.
		var bodyBytes []byte
		if r.Body != nil {
			bodyBytes, _ = io.ReadAll(r.Body)
			r.Body.Close()
		}

		for attempt := 0; attempt <= maxRetries; attempt++ {
			// Restore body for each attempt.
			if bodyBytes != nil {
				r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			}

			rec := &retryRecorder{ResponseWriter: w, statusCode: http.StatusOK, buf: &bytes.Buffer{}}
			next.ServeHTTP(rec, r)

			// If not a retryable error, flush and return.
			if rec.statusCode < 500 || attempt == maxRetries {
				// Write the recorded response to the real writer.
				if !rec.headerWritten {
					w.WriteHeader(rec.statusCode)
				}
				return
			}

			// Wait before retrying.
			wait := computeBackoff(attempt, backoff)
			time.Sleep(wait)
		}
	})
}

func (rt *Retry) Enabled() bool {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	return rt.enabled
}

func (rt *Retry) SetEnabled(v bool) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.enabled = v
}

func computeBackoff(attempt int, strategy string) time.Duration {
	switch strategy {
	case "fixed":
		return 500 * time.Millisecond
	case "exponential":
		return time.Duration(math.Pow(2, float64(attempt))) * 100 * time.Millisecond
	default:
		return 100 * time.Millisecond
	}
}

type retryRecorder struct {
	http.ResponseWriter
	statusCode   int
	buf          *bytes.Buffer
	headerWritten bool
}

func (rr *retryRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.headerWritten = true
	rr.ResponseWriter.WriteHeader(code)
}

func (rr *retryRecorder) Write(b []byte) (int, error) {
	return rr.ResponseWriter.Write(b)
}

var _ features.Feature = (*Retry)(nil)
