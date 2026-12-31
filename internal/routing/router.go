// Package routing implements the route table, path/host matching,
// and API versioning for the gateway.
package routing

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/saim-sahabir/ngatex/internal/config"
	"github.com/saim-sahabir/ngatex/internal/monitoring"
)

// Route defines a gateway route mapping a pattern to an upstream service.
type Route struct {
	ID              string
	Path            string
	Methods         []string
	Upstream        string
	StripPrefix     bool
	Version         string
	TimeoutMs       int
	ManageRedirects bool
	RateLimitRPS    int
	RateLimitBurst  int
}

// Table holds the active route table and can be atomically swapped on config reload.
type Table struct {
	mu     sync.RWMutex
	routes []Route
	logger *slog.Logger
}

// NewTable creates a new route table.
func NewTable(logger *slog.Logger) *Table {
	return &Table{
		logger: logger,
	}
}

// UpdateRoutes replaces the route table from the provided config routes.
func (t *Table) UpdateRoutes(routes []config.RouteConfig) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.routes = make([]Route, 0, len(routes))
	for _, rc := range routes {
		t.routes = append(t.routes, Route{
			ID:              rc.ID,
			Path:            rc.Path,
			Methods:         rc.Methods,
			Upstream:        rc.Upstream,
			StripPrefix:     rc.StripPrefix,
			Version:         rc.Version,
			TimeoutMs:       rc.TimeoutMs,
			ManageRedirects: rc.ManageRedirects,
			RateLimitRPS:    rc.RateLimitRPS,
			RateLimitBurst:  rc.RateLimitBurst,
		})
	}
	t.logger.Info("route table updated", "count", len(t.routes))
}

// GetRoutes returns a copy of the current route list.
func (t *Table) GetRoutes() []Route {
	t.mu.RLock()
	defer t.mu.RUnlock()

	out := make([]Route, len(t.routes))
	copy(out, t.routes)
	return out
}

// BuildHandler constructs a chi router from the route table.
// The proxyFactory is called for each route to create the handler
// that proxies requests to the upstream.
func (t *Table) BuildHandler(proxyFactory func(route Route) http.Handler) http.Handler {
	t.mu.RLock()
	routes := make([]Route, len(t.routes))
	copy(routes, t.routes)
	t.mu.RUnlock()

	r := chi.NewRouter()

	// Built-in middleware.
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(monitoring.Middleware)

	for _, route := range routes {
		pattern := strings.TrimSpace(route.Path)
		if pattern == "" {
			t.logger.Warn("skipping route with empty path", "id", route.ID)
			continue
		}
		if !strings.HasPrefix(pattern, "/") {
			pattern = "/" + pattern
		}

		handler := proxyFactory(route)

		// Inject route ID into context for metrics and tracing
		originalHandler := handler
		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(context.WithValue(r.Context(), "ngatex.route_id", route.ID))
			originalHandler.ServeHTTP(w, r)
		})

		if route.StripPrefix {
			// Strip the prefix before forwarding to the proxy handler.
			prefix := strings.TrimSuffix(pattern, "/*")
			prefix = strings.TrimSuffix(prefix, "*")
			if prefix != "" && prefix != "/" {
				originalHandler := handler
				handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					r.Header.Set("X-Forwarded-Prefix", prefix)
					http.StripPrefix(prefix, originalHandler).ServeHTTP(w, r)
				})
			}
		}

		if len(route.Methods) == 0 {
			// No method restriction — match all methods.
			r.Handle(pattern, handler)
		} else {
			for _, method := range route.Methods {
				m := strings.TrimSpace(strings.ToUpper(method))
				if m != "" {
					r.Method(m, pattern, handler)
				}
			}
		}

		t.logger.Debug("route registered",
			"id", route.ID,
			"path", pattern,
			"methods", route.Methods,
			"upstream", route.Upstream,
		)
	}

	return r
}
