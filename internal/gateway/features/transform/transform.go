// Package transform implements request/response header transforms.
package transform

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/saim-sahabir/ngatex/internal/gateway/features"
)

// Transform implements the features.Feature interface for request/response transforms.
type Transform struct {
	mu             sync.RWMutex
	enabled        bool
	requestHeaders map[string]string // Headers to add/set on requests.
	removeHeaders  []string          // Headers to remove from requests.
}

// New creates a new transform feature.
func New() *Transform {
	return &Transform{
		enabled:        true,
		requestHeaders: make(map[string]string),
	}
}

func (t *Transform) Name() string { return "transform" }

func (t *Transform) Configure(cfg json.RawMessage) error {
	var conf struct {
		Enabled        *bool             `json:"enabled"`
		RequestHeaders map[string]string `json:"request_headers"`
		RemoveHeaders  []string          `json:"remove_headers"`
	}
	if err := json.Unmarshal(cfg, &conf); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if conf.Enabled != nil {
		t.enabled = *conf.Enabled
	}
	if conf.RequestHeaders != nil {
		t.requestHeaders = conf.RequestHeaders
	}
	if conf.RemoveHeaders != nil {
		t.removeHeaders = conf.RemoveHeaders
	}
	return nil
}

func (t *Transform) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !t.Enabled() {
			next.ServeHTTP(w, r)
			return
		}

		t.mu.RLock()
		addHeaders := t.requestHeaders
		removeHeaders := t.removeHeaders
		t.mu.RUnlock()

		// Add/set headers.
		for k, v := range addHeaders {
			r.Header.Set(k, v)
		}

		// Remove headers.
		for _, k := range removeHeaders {
			r.Header.Del(k)
		}

		next.ServeHTTP(w, r)
	})
}

func (t *Transform) Enabled() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.enabled
}

func (t *Transform) SetEnabled(v bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.enabled = v
}

var _ features.Feature = (*Transform)(nil)
