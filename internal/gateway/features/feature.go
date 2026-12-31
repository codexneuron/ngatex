// Package features defines the Feature interface and feature node registry.
// All feature nodes (rate limiting, circuit breaker, etc.) implement this interface.
package features

import (
	"encoding/json"
	"net/http"
)

// Feature defines the interface for a gateway feature node.
// Feature nodes are chained together to form the request processing pipeline.
type Feature interface {
	// Name returns the unique name of this feature.
	Name() string

	// Configure applies the given configuration to this feature.
	Configure(cfg json.RawMessage) error

	// Handle wraps the next handler with this feature's behavior.
	Handle(next http.Handler) http.Handler

	// Enabled returns whether this feature is currently enabled.
	Enabled() bool

	// SetEnabled enables or disables this feature.
	SetEnabled(enabled bool)
}
