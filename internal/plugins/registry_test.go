package plugins

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockPlugin struct {
	name    string
	enabled bool
	called  bool
}

func (m *mockPlugin) Name() string        { return m.name }
func (m *mockPlugin) Version() string     { return "1.0.0" }
func (m *mockPlugin) Description() string { return "Mock plugin" }
func (m *mockPlugin) Enabled() bool       { return m.enabled }
func (m *mockPlugin) SetEnabled(e bool)   { m.enabled = e }
func (m *mockPlugin) Init(ctx context.Context) error {
	return nil
}
func (m *mockPlugin) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.called = true
		next.ServeHTTP(w, r)
	})
}

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	p := &mockPlugin{name: "test-plugin", enabled: true}

	if err := r.Register(p); err != nil {
		t.Fatalf("unexpected error registering: %v", err)
	}

	if err := r.Register(p); err == nil {
		t.Error("expected error registering duplicate plugin")
	}

	retrieved := r.Get("test-plugin")
	if retrieved != p {
		t.Error("failed to retrieve registered plugin")
	}

	list := r.List()
	if len(list) != 1 || list[0].Name() != "test-plugin" {
		t.Errorf("list returned invalid plugins: %v", list)
	}

	handler := r.BuildChain(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	handler.ServeHTTP(rec, req)

	if !p.called {
		t.Error("expected plugin middleware to be called")
	}
}
