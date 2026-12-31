// Package auth implements authentication providers (JWT, OAuth2, API Keys, mTLS)
// and the RBAC authorization engine.
package auth

import (
	"context"
	"errors"
	"net/http"
)

// Common authentication errors.
var (
	ErrUnauthenticated = errors.New("unauthenticated")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrTokenExpired    = errors.New("token expired")
	ErrTokenInvalid    = errors.New("token invalid")
	ErrKeyRevoked      = errors.New("api key revoked")
)

// Identity represents an authenticated user or service.
type Identity struct {
	ID       string                 `json:"id"`
	Username string                 `json:"username"`
	Role     string                 `json:"role"`
	Claims   map[string]interface{} `json:"claims,omitempty"`
	// AuthMethod records how the identity was authenticated (jwt, oauth2, apikey, mtls).
	AuthMethod string `json:"auth_method"`
}

// Authenticator defines the interface for authentication providers.
type Authenticator interface {
	// Name returns the authenticator name (e.g. "jwt", "apikey").
	Name() string

	// Authenticate extracts and validates credentials from the request.
	// Returns ErrUnauthenticated if no credentials are found.
	Authenticate(ctx context.Context, r *http.Request) (*Identity, error)
}

// Chain tries multiple authenticators in order. The first one to succeed wins.
// If none succeed, returns ErrUnauthenticated.
type Chain struct {
	authenticators []Authenticator
}

// NewChain creates an authenticator chain.
func NewChain(authenticators ...Authenticator) *Chain {
	return &Chain{authenticators: authenticators}
}

// Authenticate tries each authenticator in order.
func (c *Chain) Authenticate(ctx context.Context, r *http.Request) (*Identity, error) {
	for _, auth := range c.authenticators {
		identity, err := auth.Authenticate(ctx, r)
		if err == nil && identity != nil {
			return identity, nil
		}
		// If it's a hard error (invalid token, revoked key), fail immediately.
		if err != nil && !errors.Is(err, ErrUnauthenticated) {
			return nil, err
		}
	}
	return nil, ErrUnauthenticated
}

// contextKey is used for storing Identity in context.
type contextKey struct{}

// WithIdentity stores the Identity in the context.
func WithIdentity(ctx context.Context, id *Identity) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

// IdentityFromContext retrieves the Identity from the context.
func IdentityFromContext(ctx context.Context) *Identity {
	id, _ := ctx.Value(contextKey{}).(*Identity)
	return id
}

// Middleware returns an HTTP middleware that authenticates requests.
// If requireAuth is true, unauthenticated requests return 401.
// On success, the Identity is stored in the request context.
func Middleware(chain *Chain, requireAuth bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identity, err := chain.Authenticate(r.Context(), r)
			if err != nil {
				if requireAuth {
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
				// Not required — continue without identity.
				next.ServeHTTP(w, r)
				return
			}
			ctx := WithIdentity(r.Context(), identity)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
