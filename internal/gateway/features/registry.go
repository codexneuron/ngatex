package features

import (
	"fmt"
	"net/http"
	"sync"

	"go.opentelemetry.io/otel"
)

// Registry holds all registered feature nodes and builds the middleware chain.
type Registry struct {
	mu       sync.RWMutex
	features []Feature
}

// NewRegistry creates a new empty feature registry.
func NewRegistry() *Registry {
	return &Registry{}
}

// Register adds a feature to the registry.
func (r *Registry) Register(f Feature) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.features = append(r.features, f)
}

// Get returns a feature by name, or nil if not found.
func (r *Registry) Get(name string) Feature {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, f := range r.features {
		if f.Name() == name {
			return f
		}
	}
	return nil
}

// List returns all registered features.
func (r *Registry) List() []Feature {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Feature, len(r.features))
	copy(out, r.features)
	return out
}

// Enable enables a feature by name. Returns an error if not found.
func (r *Registry) Enable(name string) error {
	f := r.Get(name)
	if f == nil {
		return fmt.Errorf("feature %q not found", name)
	}
	f.SetEnabled(true)
	return nil
}

// Disable disables a feature by name. Returns an error if not found.
func (r *Registry) Disable(name string) error {
	f := r.Get(name)
	if f == nil {
		return fmt.Errorf("feature %q not found", name)
	}
	f.SetEnabled(false)
	return nil
}

// BuildChain constructs the middleware chain by wrapping the final handler
// with each enabled feature in registration order.
func (r *Registry) BuildChain(final http.Handler) http.Handler {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handler := final
	// Apply features in reverse order so the first registered wraps outermost.
	for i := len(r.features) - 1; i >= 0; i-- {
		f := r.features[i]
		if f.Enabled() {
			featureHandler := f.Handle(handler)
			featureName := f.Name()
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				tr := otel.GetTracerProvider().Tracer("ngatex-gateway")
				ctx, span := tr.Start(req.Context(), "feature:"+featureName)
				defer span.End()
				featureHandler.ServeHTTP(w, req.WithContext(ctx))
			})
		}
	}
	return handler
}
