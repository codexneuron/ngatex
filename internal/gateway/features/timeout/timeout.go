// Package timeout implements a per-route timeout feature node.
package timeout

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/saim-sahabir/ngatex/internal/gateway/features"
)

// Timeout implements the features.Feature interface for upstream timeouts.
type Timeout struct {
	mu        sync.RWMutex
	enabled   bool
	defaultMs int
}

// New creates a new timeout feature.
func New(defaultMs int) *Timeout {
	return &Timeout{
		enabled:   true,
		defaultMs: defaultMs,
	}
}

func (t *Timeout) Name() string { return "timeout" }

func (t *Timeout) Configure(cfg json.RawMessage) error {
	var c struct {
		Enabled   *bool `json:"enabled"`
		DefaultMs *int  `json:"default_ms"`
	}
	if err := json.Unmarshal(cfg, &c); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if c.Enabled != nil {
		t.enabled = *c.Enabled
	}
	if c.DefaultMs != nil {
		t.defaultMs = *c.DefaultMs
	}
	return nil
}

func (t *Timeout) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !t.Enabled() {
			next.ServeHTTP(w, r)
			return
		}

		t.mu.RLock()
		ms := t.defaultMs
		t.mu.RUnlock()

		ctx, cancel := context.WithTimeout(r.Context(), time.Duration(ms)*time.Millisecond)
		defer cancel()

		tw := &timeoutWriter{ResponseWriter: w}
		done := make(chan struct{})

		go func() {
			defer close(done)
			next.ServeHTTP(tw, r.WithContext(ctx))
		}()

		select {
		case <-done:
			// Completed normally.
		case <-ctx.Done():
			if tw.setTimedOut() {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.WriteHeader(http.StatusGatewayTimeout)
				_, _ = w.Write([]byte("Gateway Timeout"))
			}
		}
	})
}

func (t *Timeout) Enabled() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.enabled
}

func (t *Timeout) SetEnabled(v bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.enabled = v
}

type timeoutWriter struct {
	http.ResponseWriter
	mu          sync.Mutex
	timedOut    bool
	wroteHeader bool
}

func (tw *timeoutWriter) WriteHeader(code int) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.timedOut {
		return
	}
	tw.wroteHeader = true
	tw.ResponseWriter.WriteHeader(code)
}

func (tw *timeoutWriter) Write(b []byte) (int, error) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.timedOut {
		return len(b), nil
	}
	return tw.ResponseWriter.Write(b)
}

func (tw *timeoutWriter) setTimedOut() bool {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.wroteHeader {
		return false
	}
	tw.timedOut = true
	return true
}

var _ features.Feature = (*Timeout)(nil)
