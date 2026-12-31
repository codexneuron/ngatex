package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestJWTAuthenticatorValid(t *testing.T) {
	jwtAuth := NewJWTAuthenticator(JWTConfig{
		Secret: "test-secret-key",
		Issuer: "ngatex",
	})

	// Create a valid token.
	claims := map[string]interface{}{
		"sub":  "user-123",
		"name": "admin",
		"role": "SuperAdmin",
		"iss":  "ngatex",
		"exp":  float64(time.Now().Add(1 * time.Hour).Unix()),
	}
	token, err := jwtAuth.CreateToken(claims)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	identity, err := jwtAuth.Authenticate(context.Background(), req)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if identity.ID != "user-123" {
		t.Errorf("expected ID user-123, got %s", identity.ID)
	}
	if identity.Username != "admin" {
		t.Errorf("expected username admin, got %s", identity.Username)
	}
	if identity.Role != "SuperAdmin" {
		t.Errorf("expected role SuperAdmin, got %s", identity.Role)
	}
	if identity.AuthMethod != "jwt" {
		t.Errorf("expected auth method jwt, got %s", identity.AuthMethod)
	}
}

func TestJWTAuthenticatorExpired(t *testing.T) {
	jwtAuth := NewJWTAuthenticator(JWTConfig{Secret: "secret"})

	claims := map[string]interface{}{
		"sub": "user-1",
		"exp": float64(time.Now().Add(-1 * time.Hour).Unix()), // Expired.
	}
	token, _ := jwtAuth.CreateToken(claims)

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	_, err := jwtAuth.Authenticate(context.Background(), req)
	if err != ErrTokenExpired {
		t.Errorf("expected ErrTokenExpired, got %v", err)
	}
}

func TestJWTAuthenticatorNoHeader(t *testing.T) {
	jwtAuth := NewJWTAuthenticator(JWTConfig{Secret: "secret"})

	req := httptest.NewRequest("GET", "/", nil)
	_, err := jwtAuth.Authenticate(context.Background(), req)
	if err != ErrUnauthenticated {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestJWTAuthenticatorInvalidSignature(t *testing.T) {
	jwtAuth := NewJWTAuthenticator(JWTConfig{Secret: "correct-secret"})

	// Token signed with wrong secret.
	wrongAuth := NewJWTAuthenticator(JWTConfig{Secret: "wrong-secret"})
	claims := map[string]interface{}{"sub": "hacker", "exp": float64(time.Now().Add(1 * time.Hour).Unix())}
	token, _ := wrongAuth.CreateToken(claims)

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	_, err := jwtAuth.Authenticate(context.Background(), req)
	if err != ErrTokenInvalid {
		t.Errorf("expected ErrTokenInvalid, got %v", err)
	}
}

func TestAPIKeyAuthenticator(t *testing.T) {
	lookupFn := func(_ context.Context, key string) (*Identity, error) {
		if key == "valid-key" {
			return &Identity{ID: "user-1", Username: "api-user", Role: "Admin"}, nil
		}
		return nil, nil
	}

	apiKeyAuth := NewAPIKeyAuthenticator(APIKeyConfig{
		HeaderName: "X-API-Key",
		LookupFn:   lookupFn,
	})

	// Valid key.
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-API-Key", "valid-key")
	identity, err := apiKeyAuth.Authenticate(context.Background(), req)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if identity.Username != "api-user" {
		t.Errorf("expected api-user, got %s", identity.Username)
	}

	// Invalid key.
	req2 := httptest.NewRequest("GET", "/", nil)
	req2.Header.Set("X-API-Key", "invalid-key")
	_, err = apiKeyAuth.Authenticate(context.Background(), req2)
	if err != ErrKeyRevoked {
		t.Errorf("expected ErrKeyRevoked, got %v", err)
	}

	// No key.
	req3 := httptest.NewRequest("GET", "/", nil)
	_, err = apiKeyAuth.Authenticate(context.Background(), req3)
	if err != ErrUnauthenticated {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestChainAuthenticator(t *testing.T) {
	jwtAuth := NewJWTAuthenticator(JWTConfig{Secret: "secret"})
	apiKeyAuth := NewAPIKeyAuthenticator(APIKeyConfig{
		LookupFn: func(_ context.Context, key string) (*Identity, error) {
			if key == "my-key" {
				return &Identity{ID: "u1", Role: "Viewer"}, nil
			}
			return nil, nil
		},
	})

	chain := NewChain(jwtAuth, apiKeyAuth)

	// API key succeeds (JWT fails, falls through).
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-API-Key", "my-key")
	identity, err := chain.Authenticate(context.Background(), req)
	if err != nil {
		t.Fatalf("chain auth: %v", err)
	}
	if identity.ID != "u1" {
		t.Errorf("expected u1, got %s", identity.ID)
	}

	// Neither succeeds.
	req2 := httptest.NewRequest("GET", "/", nil)
	_, err = chain.Authenticate(context.Background(), req2)
	if err != ErrUnauthenticated {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestAuthMiddlewareRequired(t *testing.T) {
	jwtAuth := NewJWTAuthenticator(JWTConfig{Secret: "secret"})
	chain := NewChain(jwtAuth)
	mw := Middleware(chain, true)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// No auth → 401.
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestAuthMiddlewareOptional(t *testing.T) {
	jwtAuth := NewJWTAuthenticator(JWTConfig{Secret: "secret"})
	chain := NewChain(jwtAuth)
	mw := Middleware(chain, false)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// No auth → still passes (auth optional).
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 for optional auth, got %d", rec.Code)
	}
}

func TestIdentityContext(t *testing.T) {
	id := &Identity{ID: "u1", Username: "test", Role: "Admin"}
	ctx := WithIdentity(context.Background(), id)

	got := IdentityFromContext(ctx)
	if got == nil {
		t.Fatal("expected identity from context")
	}
	if got.ID != "u1" {
		t.Errorf("expected u1, got %s", got.ID)
	}

	// Empty context.
	got2 := IdentityFromContext(context.Background())
	if got2 != nil {
		t.Error("expected nil from empty context")
	}
}
