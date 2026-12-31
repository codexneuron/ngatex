package features

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// mockFeature implements Feature for testing the registry.
type mockFeature struct {
	name    string
	enabled bool
}

func (m *mockFeature) Name() string                            { return m.name }
func (m *mockFeature) Configure(cfg json.RawMessage) error     { return nil }
func (m *mockFeature) Enabled() bool                           { return m.enabled }
func (m *mockFeature) SetEnabled(v bool)                       { m.enabled = v }
func (m *mockFeature) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Feature-"+m.name, "applied")
		next.ServeHTTP(w, r)
	})
}

func TestRegistryRegisterAndGet(t *testing.T) {
	reg := NewRegistry()
	f1 := &mockFeature{name: "rate_limit", enabled: true}
	f2 := &mockFeature{name: "cors", enabled: true}

	reg.Register(f1)
	reg.Register(f2)

	got := reg.Get("cors")
	if got == nil || got.Name() != "cors" {
		t.Error("expected to find cors feature")
	}

	none := reg.Get("nonexistent")
	if none != nil {
		t.Error("expected nil for nonexistent feature")
	}

	all := reg.List()
	if len(all) != 2 {
		t.Errorf("expected 2 features, got %d", len(all))
	}
}

func TestRegistryEnableDisable(t *testing.T) {
	reg := NewRegistry()
	f := &mockFeature{name: "test", enabled: true}
	reg.Register(f)

	if err := reg.Disable("test"); err != nil {
		t.Fatal(err)
	}
	if f.Enabled() {
		t.Error("expected disabled")
	}

	if err := reg.Enable("test"); err != nil {
		t.Fatal(err)
	}
	if !f.Enabled() {
		t.Error("expected enabled")
	}

	if err := reg.Enable("missing"); err == nil {
		t.Error("expected error for missing feature")
	}
}

func TestRegistryBuildChain(t *testing.T) {
	reg := NewRegistry()
	reg.Register(&mockFeature{name: "first", enabled: true})
	reg.Register(&mockFeature{name: "second", enabled: true})
	reg.Register(&mockFeature{name: "disabled", enabled: false})

	final := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := reg.BuildChain(final)

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Header().Get("X-Feature-first") != "applied" {
		t.Error("expected first feature to be applied")
	}
	if rec.Header().Get("X-Feature-second") != "applied" {
		t.Error("expected second feature to be applied")
	}
	if rec.Header().Get("X-Feature-disabled") != "" {
		t.Error("disabled feature should not be applied")
	}
}
