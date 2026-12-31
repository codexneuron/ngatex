package auth

import (
	"context"
	"net/http"
)

// APIKeyAuthenticator validates API keys against the storage provider.
type APIKeyAuthenticator struct {
	headerName string
	// lookupFn resolves a key string to an Identity, or returns nil if not found/revoked.
	lookupFn func(ctx context.Context, key string) (*Identity, error)
}

// APIKeyConfig configures the API key authenticator.
type APIKeyConfig struct {
	HeaderName string
	// LookupFn resolves a key to an Identity. Injected to avoid importing storage.
	LookupFn func(ctx context.Context, key string) (*Identity, error)
}

// NewAPIKeyAuthenticator creates a new API key authenticator.
func NewAPIKeyAuthenticator(cfg APIKeyConfig) *APIKeyAuthenticator {
	header := cfg.HeaderName
	if header == "" {
		header = "X-API-Key"
	}
	return &APIKeyAuthenticator{
		headerName: header,
		lookupFn:   cfg.LookupFn,
	}
}

// Name returns "apikey".
func (a *APIKeyAuthenticator) Name() string { return "apikey" }

// Authenticate reads the API key from the configured header and validates it.
func (a *APIKeyAuthenticator) Authenticate(ctx context.Context, r *http.Request) (*Identity, error) {
	key := r.Header.Get(a.headerName)
	if key == "" {
		return nil, ErrUnauthenticated
	}

	if a.lookupFn == nil {
		return nil, ErrUnauthenticated
	}

	identity, err := a.lookupFn(ctx, key)
	if err != nil {
		return nil, err
	}
	if identity == nil {
		return nil, ErrKeyRevoked
	}

	identity.AuthMethod = "apikey"
	return identity, nil
}

// Compile-time interface check.
var _ Authenticator = (*APIKeyAuthenticator)(nil)
