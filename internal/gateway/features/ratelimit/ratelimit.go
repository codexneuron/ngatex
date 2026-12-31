// Package ratelimit implements a token bucket rate limiter feature node.
package ratelimit

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/saim-sahabir/ngatex/internal/gateway/features"
)

// RateLimiter implements the features.Feature interface for rate limiting.
// Uses a per-client-IP token bucket algorithm.
type RateLimiter struct {
	mu         sync.RWMutex
	enabled    bool
	rps        int           // Requests per second.
	burst      int           // Maximum burst size.
	clients    map[string]*bucket
	trustProxy bool
}

type bucket struct {
	tokens    float64
	lastCheck time.Time
}

// New creates a new rate limiter with the given defaults.
func New(rps, burst int) *RateLimiter {
	return &RateLimiter{
		enabled: true,
		rps:     rps,
		burst:   burst,
		clients: make(map[string]*bucket),
	}
}

// Name returns "rate_limit".
func (rl *RateLimiter) Name() string { return "rate_limit" }

// Configure applies JSON configuration.
func (rl *RateLimiter) Configure(cfg json.RawMessage) error {
	var c struct {
		Enabled           *bool `json:"enabled"`
		RequestsPerSecond *int  `json:"requests_per_second"`
		Burst             *int  `json:"burst"`
		TrustProxy        *bool `json:"trust_proxy"`
	}
	if err := json.Unmarshal(cfg, &c); err != nil {
		return err
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if c.Enabled != nil {
		rl.enabled = *c.Enabled
	}
	if c.RequestsPerSecond != nil {
		rl.rps = *c.RequestsPerSecond
	}
	if c.Burst != nil {
		rl.burst = *c.Burst
	}
	if c.TrustProxy != nil {
		rl.trustProxy = *c.TrustProxy
	}
	return nil
}

// SetTrustProxy sets whether to trust proxy headers (X-Forwarded-For, X-Real-IP).
func (rl *RateLimiter) SetTrustProxy(v bool) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.trustProxy = v
}

// Handle wraps the next handler with rate limiting logic.
func (rl *RateLimiter) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rl.Enabled() {
			next.ServeHTTP(w, r)
			return
		}

		clientIP := rl.extractIP(r)
		if !rl.allow(clientIP) {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Enabled returns whether the rate limiter is active.
func (rl *RateLimiter) Enabled() bool {
	rl.mu.RLock()
	defer rl.mu.RUnlock()
	return rl.enabled
}

// SetEnabled enables or disables the rate limiter.
func (rl *RateLimiter) SetEnabled(v bool) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.enabled = v
}

// allow checks if the client has tokens available.
func (rl *RateLimiter) allow(clientIP string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, ok := rl.clients[clientIP]
	if !ok {
		b = &bucket{
			tokens:    float64(rl.burst),
			lastCheck: now,
		}
		rl.clients[clientIP] = b
	}

	// Refill tokens based on elapsed time.
	elapsed := now.Sub(b.lastCheck).Seconds()
	b.tokens += elapsed * float64(rl.rps)
	if b.tokens > float64(rl.burst) {
		b.tokens = float64(rl.burst)
	}
	b.lastCheck = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// extractIP gets the client IP from the request.
func (rl *RateLimiter) extractIP(r *http.Request) string {
	rl.mu.RLock()
	trust := rl.trustProxy
	rl.mu.RUnlock()

	if trust {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[0])
		}
		if xrip := r.Header.Get("X-Real-IP"); xrip != "" {
			return xrip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Compile-time interface check.
var _ features.Feature = (*RateLimiter)(nil)
