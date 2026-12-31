// Package cors implements a CORS feature node.
package cors

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/saim-sahabir/ngatex/internal/gateway/features"
)

// CORS implements the features.Feature interface for Cross-Origin Resource Sharing.
type CORS struct {
	mu             sync.RWMutex
	enabled        bool
	allowedOrigins []string
	allowedMethods []string
	allowedHeaders []string
	maxAge         int
}

// New creates a new CORS feature.
func New(origins, methods, headers []string, maxAge int) *CORS {
	return &CORS{
		enabled:        true,
		allowedOrigins: origins,
		allowedMethods: methods,
		allowedHeaders: headers,
		maxAge:         maxAge,
	}
}

func (c *CORS) Name() string { return "cors" }

func (c *CORS) Configure(cfg json.RawMessage) error {
	var conf struct {
		Enabled        *bool    `json:"enabled"`
		AllowedOrigins []string `json:"allowed_origins"`
		AllowedMethods []string `json:"allowed_methods"`
		AllowedHeaders []string `json:"allowed_headers"`
		MaxAge         *int     `json:"max_age"`
	}
	if err := json.Unmarshal(cfg, &conf); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if conf.Enabled != nil {
		c.enabled = *conf.Enabled
	}
	if len(conf.AllowedOrigins) > 0 {
		c.allowedOrigins = conf.AllowedOrigins
	}
	if len(conf.AllowedMethods) > 0 {
		c.allowedMethods = conf.AllowedMethods
	}
	if len(conf.AllowedHeaders) > 0 {
		c.allowedHeaders = conf.AllowedHeaders
	}
	if conf.MaxAge != nil {
		c.maxAge = *conf.MaxAge
	}
	return nil
}

func (c *CORS) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !c.Enabled() {
			next.ServeHTTP(w, r)
			return
		}

		c.mu.RLock()
		origins := c.allowedOrigins
		methods := c.allowedMethods
		headers := c.allowedHeaders
		maxAge := c.maxAge
		c.mu.RUnlock()

		origin := r.Header.Get("Origin")
		if origin != "" && c.isOriginAllowed(origin, origins) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", strings.Join(methods, ", "))
			w.Header().Set("Access-Control-Allow-Headers", strings.Join(headers, ", "))
			w.Header().Set("Access-Control-Max-Age", fmt.Sprintf("%d", maxAge))
			w.Header().Set("Vary", "Origin")
		}

		// Handle preflight.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (c *CORS) isOriginAllowed(origin string, allowed []string) bool {
	for _, o := range allowed {
		if o == "*" || strings.EqualFold(o, origin) {
			return true
		}
	}
	return false
}

func (c *CORS) Enabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled
}

func (c *CORS) SetEnabled(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = v
}

var _ features.Feature = (*CORS)(nil)
