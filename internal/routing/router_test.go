package routing

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/saim-sahabir/ngatex/internal/config"
)

func TestUpdateAndGetRoutes(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	table := NewTable(logger)

	routes := []config.RouteConfig{
		{ID: "r1", Path: "/api/*", Methods: []string{"GET"}, Upstream: "http://localhost:3000"},
		{ID: "r2", Path: "/v2/*", Methods: []string{"POST"}, Upstream: "http://localhost:4000"},
	}

	table.UpdateRoutes(routes)
	got := table.GetRoutes()

	if len(got) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(got))
	}
	if got[0].ID != "r1" {
		t.Errorf("expected route 0 ID r1, got %s", got[0].ID)
	}
	if got[1].Upstream != "http://localhost:4000" {
		t.Errorf("expected route 1 upstream http://localhost:4000, got %s", got[1].Upstream)
	}
}

func TestBuildHandler(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	table := NewTable(logger)

	routes := []config.RouteConfig{
		{ID: "test", Path: "/hello", Methods: []string{"GET"}, Upstream: "http://localhost:9999"},
	}
	table.UpdateRoutes(routes)

	// Use a test proxy factory that returns a simple handler.
	handler := table.BuildHandler(func(route Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("proxied to " + route.Upstream))
		})
	})

	// Test the built handler.
	req := httptest.NewRequest("GET", "/hello", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if body != "proxied to http://localhost:9999" {
		t.Errorf("unexpected body: %s", body)
	}
}

func TestBuildHandlerMethodRestriction(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	table := NewTable(logger)

	routes := []config.RouteConfig{
		{ID: "get-only", Path: "/data", Methods: []string{"GET"}, Upstream: "http://localhost:5000"},
	}
	table.UpdateRoutes(routes)

	handler := table.BuildHandler(func(route Route) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	})

	// GET should succeed.
	req := httptest.NewRequest("GET", "/data", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET expected 200, got %d", rec.Code)
	}

	// POST should be rejected (405).
	req = httptest.NewRequest("POST", "/data", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST expected 405, got %d", rec.Code)
	}
}

func TestRouteTableAtomicUpdate(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	table := NewTable(logger)

	// Initial routes.
	table.UpdateRoutes([]config.RouteConfig{
		{ID: "r1", Path: "/v1/*", Upstream: "http://old:8080"},
	})

	if len(table.GetRoutes()) != 1 {
		t.Fatal("expected 1 route")
	}

	// Update with new routes (simulates hot reload).
	table.UpdateRoutes([]config.RouteConfig{
		{ID: "r1", Path: "/v1/*", Upstream: "http://new:8080"},
		{ID: "r2", Path: "/v2/*", Upstream: "http://new:9090"},
	})

	routes := table.GetRoutes()
	if len(routes) != 2 {
		t.Fatalf("expected 2 routes after update, got %d", len(routes))
	}
	if routes[0].Upstream != "http://new:8080" {
		t.Errorf("expected updated upstream, got %s", routes[0].Upstream)
	}
}
