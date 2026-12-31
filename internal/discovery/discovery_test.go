package discovery

import (
	"context"
	"testing"
)

func TestStaticProviderRegisterAndDiscover(t *testing.T) {
	p := NewStaticProvider()

	svc := &Service{
		ID:   "svc1",
		Name: "backend-api",
		Endpoints: []Endpoint{
			{Address: "10.0.0.1", Port: 8080, Healthy: true},
			{Address: "10.0.0.2", Port: 8080, Healthy: true},
		},
		LoadBalancer: "round_robin",
	}
	p.Register(svc)

	discovered, err := p.Discover(context.Background(), "backend-api")
	if err != nil {
		t.Fatal(err)
	}
	if discovered == nil {
		t.Fatal("expected non-nil service")
	}
	if len(discovered.Endpoints) != 2 {
		t.Errorf("expected 2 endpoints, got %d", len(discovered.Endpoints))
	}
}

func TestStaticProviderNotFound(t *testing.T) {
	p := NewStaticProvider()

	svc, err := p.Discover(context.Background(), "nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	if svc != nil {
		t.Error("expected nil for nonexistent service")
	}
}

func TestLoadBalancerRoundRobin(t *testing.T) {
	lb := NewLoadBalancer()
	svc := &Service{
		Name: "test",
		Endpoints: []Endpoint{
			{Address: "a", Port: 8080, Healthy: true},
			{Address: "b", Port: 8080, Healthy: true},
			{Address: "c", Port: 8080, Healthy: true},
		},
		LoadBalancer: "round_robin",
	}

	// Should cycle through a, b, c.
	got := make([]string, 6)
	for i := 0; i < 6; i++ {
		ep := lb.Select(svc)
		got[i] = ep.Address
	}

	expected := []string{"a", "b", "c", "a", "b", "c"}
	for i, addr := range got {
		if addr != expected[i] {
			t.Errorf("round robin[%d]: expected %s, got %s", i, expected[i], addr)
		}
	}
}

func TestLoadBalancerSkipsUnhealthy(t *testing.T) {
	lb := NewLoadBalancer()
	svc := &Service{
		Name: "test",
		Endpoints: []Endpoint{
			{Address: "healthy-1", Port: 8080, Healthy: true},
			{Address: "unhealthy", Port: 8080, Healthy: false},
			{Address: "healthy-2", Port: 8080, Healthy: true},
		},
		LoadBalancer: "round_robin",
	}

	// Should only return healthy endpoints.
	seen := make(map[string]bool)
	for i := 0; i < 10; i++ {
		ep := lb.Select(svc)
		seen[ep.Address] = true
	}

	if seen["unhealthy"] {
		t.Error("unhealthy endpoint should not be selected")
	}
	if !seen["healthy-1"] || !seen["healthy-2"] {
		t.Error("both healthy endpoints should be selected")
	}
}

func TestLoadBalancerRandom(t *testing.T) {
	lb := NewLoadBalancer()
	svc := &Service{
		Name: "test",
		Endpoints: []Endpoint{
			{Address: "a", Port: 8080, Healthy: true},
			{Address: "b", Port: 8080, Healthy: true},
		},
		LoadBalancer: "random",
	}

	// Just verify we can select endpoints without errors.
	seen := make(map[string]bool)
	for i := 0; i < 50; i++ {
		ep := lb.Select(svc)
		if ep == nil {
			t.Fatal("expected non-nil endpoint")
		}
		seen[ep.Address] = true
	}
	// With 50 iterations, we highly expect to see both 'a' and 'b'.
	if !seen["a"] || !seen["b"] {
		t.Errorf("expected to see both a and b with random distribution, seen: %v", seen)
	}
}

func TestLoadBalancerWeighted(t *testing.T) {
	lb := NewLoadBalancer()
	svc := &Service{
		Name: "test",
		Endpoints: []Endpoint{
			{Address: "high", Port: 8080, Healthy: true, Weight: 1000},
			{Address: "low", Port: 8080, Healthy: true, Weight: 1},
		},
		LoadBalancer: "weighted",
	}

	counts := make(map[string]int)
	for i := 0; i < 100; i++ {
		ep := lb.Select(svc)
		counts[ep.Address]++
	}

	// 'high' has 1000x the weight of 'low', so 'high' should almost always be selected
	if counts["high"] < 90 {
		t.Errorf("expected high weight endpoint to get almost all requests, got: %v", counts)
	}
}

func TestLoadBalancerLeastConnections(t *testing.T) {
	lb := NewLoadBalancer()
	svc := &Service{
		Name: "test",
		Endpoints: []Endpoint{
			{Address: "a", Port: 8080, Healthy: true},
			{Address: "b", Port: 8080, Healthy: true},
		},
		LoadBalancer: "least_connections",
	}

	// Mock active connections
	lb.IncConn("a:8080")
	lb.IncConn("a:8080")
	lb.IncConn("b:8080")

	// Endpoint 'b' has 1 connection, 'a' has 2.
	// Least connections should select 'b'.
	ep := lb.Select(svc)
	if ep == nil || ep.Address != "b" {
		t.Errorf("expected endpoint b, got %v", ep)
	}

	// Decrement 'a' so both have 1 connection.
	lb.DecConn("a:8080")
	lb.DecConn("a:8080")
	// Now 'a' has 0 connections, 'b' has 1 connection.
	// Least connections should select 'a'.
	ep = lb.Select(svc)
	if ep == nil || ep.Address != "a" {
		t.Errorf("expected endpoint a, got %v", ep)
	}
}
