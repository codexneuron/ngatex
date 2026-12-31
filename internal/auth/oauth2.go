package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OAuth2Authenticator validates OAuth2 bearer tokens via token introspection.
type OAuth2Authenticator struct {
	introspectionURL string
	clientID         string
	clientSecret     string
}

// OAuth2Config configures the OAuth2 authenticator.
type OAuth2Config struct {
	IntrospectionURL string
	ClientID         string
	ClientSecret     string
}

// NewOAuth2Authenticator creates a new OAuth2 authenticator.
func NewOAuth2Authenticator(cfg OAuth2Config) *OAuth2Authenticator {
	return &OAuth2Authenticator{
		introspectionURL: cfg.IntrospectionURL,
		clientID:         cfg.ClientID,
		clientSecret:     cfg.ClientSecret,
	}
}

// Name returns "oauth2".
func (o *OAuth2Authenticator) Name() string { return "oauth2" }

// Authenticate validates an OAuth2 bearer token.
func (o *OAuth2Authenticator) Authenticate(ctx context.Context, r *http.Request) (*Identity, error) {
	if o.introspectionURL == "" {
		return nil, fmt.Errorf("oauth2: introspection URL is not configured")
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, ErrUnauthenticated
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return nil, ErrUnauthenticated
	}
	token := parts[1]

	// Query OAuth2/OIDC provider introspection endpoint.
	form := url.Values{}
	form.Set("token", token)

	req, err := http.NewRequestWithContext(ctx, "POST", o.introspectionURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("oauth2: create introspection request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if o.clientID != "" {
		req.SetBasicAuth(o.clientID, o.clientSecret)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oauth2: introspection HTTP call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oauth2: introspection endpoint returned status %d", resp.StatusCode)
	}

	var introResponse struct {
		Active   bool                   `json:"active"`
		Scope    string                 `json:"scope"`
		ClientID string                 `json:"client_id"`
		Sub      string                 `json:"sub"`
		Username string                 `json:"username"`
		Exp      int64                  `json:"exp"`
		Role     string                 `json:"role"`
		Claims   map[string]interface{} `json:"claims"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&introResponse); err != nil {
		return nil, fmt.Errorf("oauth2: failed to decode introspection JSON: %w", err)
	}

	if !introResponse.Active {
		return nil, ErrTokenInvalid
	}

	id := &Identity{
		ID:         introResponse.Sub,
		Username:   introResponse.Username,
		Role:       introResponse.Role,
		AuthMethod: "oauth2",
		Claims:     make(map[string]interface{}),
	}

	if id.ID == "" {
		id.ID = introResponse.ClientID
	}
	if id.Username == "" {
		id.Username = id.ID
	}
	if id.Role == "" {
		id.Role = "Viewer" // default role if not provided
	}

	// Copy additional claims
	for k, v := range introResponse.Claims {
		id.Claims[k] = v
	}
	if introResponse.Scope != "" {
		id.Claims["scope"] = introResponse.Scope
	}

	return id, nil
}

var _ Authenticator = (*OAuth2Authenticator)(nil)
