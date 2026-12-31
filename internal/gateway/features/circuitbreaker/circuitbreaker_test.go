package circuitbreaker

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCircuitBreakerClosed(t *testing.T) {
	cb := New(3, 5*time.Second)

	handler := cb.Handle(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if cb.State() != StateClosed {
		t.Errorf("expected StateClosed, got %d", cb.State())
	}
}

func TestCircuitBreakerOpensOnFailures(t *testing.T) {
	cb := New(3, 100*time.Millisecond)

	// Upstream returns 500 errors.
	failHandler := cb.Handle(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	// Trigger 3 failures to open the circuit.
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		rec := httptest.NewRecorder()
		failHandler.ServeHTTP(rec, req)
	}

	if cb.State() != StateOpen {
		t.Errorf("expected StateOpen after 3 failures, got %d", cb.State())
	}

	// Next request should be rejected with 503.
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	failHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503 when circuit open, got %d", rec.Code)
	}
}

func TestCircuitBreakerHalfOpenRecovery(t *testing.T) {
	cb := New(2, 50*time.Millisecond)

	// Open the circuit.
	failHandler := cb.Handle(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		rec := httptest.NewRecorder()
		failHandler.ServeHTTP(rec, req)
	}

	// Wait for timeout to transition to half-open.
	time.Sleep(100 * time.Millisecond)

	// Now upstream is healthy.
	successHandler := cb.Handle(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	successHandler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 in half-open, got %d", rec.Code)
	}
	if cb.State() != StateClosed {
		t.Errorf("expected StateClosed after successful probe, got %d", cb.State())
	}
}

func TestCircuitBreakerDisabled(t *testing.T) {
	cb := New(1, time.Second)
	cb.SetEnabled(false)

	handler := cb.Handle(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	// Should pass through even though upstream fails.
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("expected 500 pass-through when disabled, got %d", rec.Code)
		}
	}
}
