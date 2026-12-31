package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_RoutesAndStatus(t *testing.T) {
	// Setup test mock server
	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"time":   "2026-09-10T00:00:00Z",
		})
	})

	mux.HandleFunc("/api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(SystemStatus{
			Status:  "running",
			Version: "0.1.0-dev",
			Routes:  3,
		})
	})

	mux.HandleFunc("/api/v1/routes", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode([]Route{
				{
					ID:       "route-1",
					Path:     "/api/v1/*",
					Upstream: "http://127.0.0.1:9000",
				},
			})
			return
		}
		if r.Method == http.MethodPost {
			var rt Route
			_ = json.NewDecoder(r.Body).Decode(&rt)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(rt)
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	c := New(ts.URL)

	ctx := context.Background()

	// Test Health
	health, err := c.GetHealth(ctx)
	if err != nil {
		t.Fatalf("GetHealth failed: %v", err)
	}
	if health.Status != "healthy" {
		t.Errorf("expected status healthy, got %s", health.Status)
	}

	// Test Status
	status, err := c.GetStatus(ctx)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}
	if status.Version != "0.1.0-dev" || status.Routes != 3 {
		t.Errorf("unexpected status: %+v", status)
	}

	// Test ListRoutes
	routes, err := c.ListRoutes(ctx, "")
	if err != nil {
		t.Fatalf("ListRoutes failed: %v", err)
	}
	if len(routes) != 1 || routes[0].ID != "route-1" {
		t.Errorf("unexpected routes: %+v", routes)
	}

	// Test CreateRoute
	newRoute := &Route{
		ID:       "route-2",
		Path:     "/test/*",
		Upstream: "http://127.0.0.1:9001",
	}
	created, err := c.CreateRoute(ctx, newRoute)
	if err != nil {
		t.Fatalf("CreateRoute failed: %v", err)
	}
	if created.ID != "route-2" {
		t.Errorf("expected route-2, got %s", created.ID)
	}
}
