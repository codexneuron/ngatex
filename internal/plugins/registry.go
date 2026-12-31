// Package plugins implements plugin discovery, registration, and lifecycle management.
package plugins

import (
	"context"
	"fmt"
	"net/http"
	"sync"
)

// Plugin defines the interface that NGateX plugins must implement.
type Plugin interface {
	Name() string
	Version() string
	Description() string
	Enabled() bool
	SetEnabled(enabled bool)
	Init(ctx context.Context) error
	Handle(next http.Handler) http.Handler
}

// Registry manages the lifecycle and execution of all loaded plugins.
type Registry struct {
	mu      sync.RWMutex
	plugins map[string]Plugin
}

// NewRegistry creates a new plugins registry.
func NewRegistry() *Registry {
	return &Registry{
		plugins: make(map[string]Plugin),
	}
}

// Register adds a plugin to the registry.
func (r *Registry) Register(p Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.plugins[p.Name()]; exists {
		return fmt.Errorf("plugin %q already registered", p.Name())
	}
	r.plugins[p.Name()] = p
	return nil
}

// Get retrieves a plugin by name.
func (r *Registry) Get(name string) Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.plugins[name]
}

// List returns all registered plugins.
func (r *Registry) List() []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]Plugin, 0, len(r.plugins))
	for _, p := range r.plugins {
		list = append(list, p)
	}
	return list
}

// BuildChain wraps the target handler with all enabled plugins in registration order.
func (r *Registry) BuildChain(final http.Handler) http.Handler {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handler := final
	for _, p := range r.plugins {
		if p.Enabled() {
			handler = p.Handle(handler)
		}
	}
	return handler
}
