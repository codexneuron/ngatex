// Package circuitbreaker implements a circuit breaker feature node.
package circuitbreaker

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/saim-sahabir/ngatex/internal/gateway/features"
)

// State represents the circuit breaker state.
type State int

const (
	StateClosed   State = iota // Normal operation — requests pass through.
	StateOpen                  // Failures exceeded threshold — requests blocked.
	StateHalfOpen              // Testing — allow one request to probe.
)

// CircuitBreaker implements the features.Feature interface.
type CircuitBreaker struct {
	mu           sync.RWMutex
	enabled      bool
	state        State
	failures     int
	threshold    int           // Failures before opening.
	timeout      time.Duration // Duration before half-open.
	lastFailTime time.Time
}

// New creates a new circuit breaker.
func New(threshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		enabled:   true,
		state:     StateClosed,
		threshold: threshold,
		timeout:   timeout,
	}
}

// Name returns "circuit_breaker".
func (cb *CircuitBreaker) Name() string { return "circuit_breaker" }

// Configure applies JSON configuration.
func (cb *CircuitBreaker) Configure(cfg json.RawMessage) error {
	var c struct {
		Enabled   *bool   `json:"enabled"`
		Threshold *int    `json:"threshold"`
		Timeout   *string `json:"timeout"`
	}
	if err := json.Unmarshal(cfg, &c); err != nil {
		return err
	}
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if c.Enabled != nil {
		cb.enabled = *c.Enabled
	}
	if c.Threshold != nil {
		cb.threshold = *c.Threshold
	}
	if c.Timeout != nil {
		if d, err := time.ParseDuration(*c.Timeout); err == nil {
			cb.timeout = d
		}
	}
	return nil
}

// Handle wraps the next handler with circuit breaker logic.
func (cb *CircuitBreaker) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !cb.Enabled() {
			next.ServeHTTP(w, r)
			return
		}

		if !cb.allowRequest() {
			http.Error(w, "Service Unavailable (circuit open)", http.StatusServiceUnavailable)
			return
		}

		// Use a response recorder to detect upstream failures.
		rec := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rec, r)

		if rec.statusCode >= 500 {
			cb.recordFailure()
		} else {
			cb.recordSuccess()
		}
	})
}

// Enabled returns whether the circuit breaker is active.
func (cb *CircuitBreaker) Enabled() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.enabled
}

// SetEnabled enables or disables the circuit breaker.
func (cb *CircuitBreaker) SetEnabled(v bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.enabled = v
}

// State returns the current circuit breaker state.
func (cb *CircuitBreaker) State() State {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

func (cb *CircuitBreaker) allowRequest() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateClosed:
		return true
	case StateOpen:
		// Check if timeout has elapsed → transition to half-open.
		if time.Since(cb.lastFailTime) > cb.timeout {
			cb.state = StateHalfOpen
			return true
		}
		return false
	case StateHalfOpen:
		// Allow one probe request.
		return true
	}
	return false
}

func (cb *CircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	cb.lastFailTime = time.Now()

	if cb.failures >= cb.threshold {
		cb.state = StateOpen
	}
}

func (cb *CircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == StateHalfOpen {
		// Probe succeeded → close circuit.
		cb.state = StateClosed
		cb.failures = 0
	}
}

// statusRecorder captures the response status code.
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.statusCode = code
	sr.ResponseWriter.WriteHeader(code)
}

var _ features.Feature = (*CircuitBreaker)(nil)
