package mcp_server

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/saim-sahabir/ngatex/pkg/client"
)

// AuthStatus describes the current authentication state of the MCP session.
type AuthStatus struct {
	Authenticated bool       `json:"authenticated"`
	Username      string     `json:"username,omitempty"`
	Role          string     `json:"role,omitempty"`
	UserID        string     `json:"user_id,omitempty"`
	LoggedInAt    *time.Time `json:"logged_in_at,omitempty"`
	ServerURL     string     `json:"server_url"`
	Message       string     `json:"message"`
}

// SessionManager manages the user authentication state for the MCP server.
type SessionManager struct {
	mu            sync.RWMutex
	client        *client.Client
	authenticated bool
	userID        string
	username      string
	role          string
	token         string
	loggedInAt    time.Time
	requiresAuth  bool
}

// NewSessionManager creates a new session manager for the MCP server.
func NewSessionManager(c *client.Client, requiresAuth bool) *SessionManager {
	sm := &SessionManager{
		client:       c,
		requiresAuth: requiresAuth,
	}

	// If client is already pre-configured with a token or API key, mark as authenticated
	if c != nil && c.IsAuthenticated() {
		sm.authenticated = true
		sm.token = c.GetToken()
		sm.role = "Configured"
		sm.username = "pre-authenticated"
		sm.loggedInAt = time.Now()
	}

	return sm
}

// SetClient updates the active client reference.
func (s *SessionManager) SetClient(c *client.Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.client = c
	if c != nil && c.IsAuthenticated() {
		s.authenticated = true
		s.token = c.GetToken()
	}
}

// GetClient returns the current API client.
func (s *SessionManager) GetClient() *client.Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.client
}

// SetRequiresAuth sets whether authentication is strictly enforced.
func (s *SessionManager) SetRequiresAuth(req bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requiresAuth = req
}

// IsAuthenticated returns whether the session is authenticated.
func (s *SessionManager) IsAuthenticated() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.requiresAuth {
		return true
	}
	if s.authenticated && s.token != "" {
		return true
	}
	if s.client != nil && s.client.IsAuthenticated() {
		return true
	}
	return false
}

// Login authenticates with username and password against NGateX Admin API.
func (s *SessionManager) Login(ctx context.Context, username, password string) (*AuthStatus, error) {
	if username == "" || password == "" {
		return nil, fmt.Errorf("username and password are required for login")
	}

	s.mu.RLock()
	c := s.client
	s.mu.RUnlock()

	if c == nil {
		c = client.New("http://127.0.0.1:8081")
		s.SetClient(c)
	}

	resp, err := c.Login(ctx, username, password)
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.authenticated = true
	s.token = resp.Token
	s.username = username
	if resp.Username != "" {
		s.username = resp.Username
	}
	s.role = resp.Role
	if userMap, ok := resp.User["id"].(string); ok {
		s.userID = userMap
	}
	if userRole, ok := resp.User["role"].(string); ok && s.role == "" {
		s.role = userRole
	}
	if s.role == "" {
		s.role = "User"
	}
	s.loggedInAt = time.Now()

	baseURL := c.BaseURL()
	return &AuthStatus{
		Authenticated: true,
		Username:      s.username,
		Role:          s.role,
		UserID:        s.userID,
		LoggedInAt:    &s.loggedInAt,
		ServerURL:     baseURL,
		Message:       fmt.Sprintf("Successfully authenticated as '%s' (Role: %s).", s.username, s.role),
	}, nil
}

// Setup initializes the root administrator and establishes the session.
func (s *SessionManager) Setup(ctx context.Context, username, password string) (*AuthStatus, error) {
	if username == "" || password == "" {
		return nil, fmt.Errorf("username and password are required for initial setup")
	}

	s.mu.RLock()
	c := s.client
	s.mu.RUnlock()

	if c == nil {
		c = client.New("http://127.0.0.1:8081")
		s.SetClient(c)
	}

	resp, err := c.SetupInitialAdmin(ctx, username, password)
	if err != nil {
		return nil, fmt.Errorf("initial setup failed: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.authenticated = true
	if tok, ok := resp["token"].(string); ok {
		s.token = tok
	}
	s.username = username
	s.role = "SuperAdmin"
	s.loggedInAt = time.Now()

	baseURL := c.BaseURL()
	return &AuthStatus{
		Authenticated: true,
		Username:      s.username,
		Role:          s.role,
		LoggedInAt:    &s.loggedInAt,
		ServerURL:     baseURL,
		Message:       fmt.Sprintf("Initial admin '%s' created and session authenticated successfully.", s.username),
	}, nil
}

// Logout terminates the authenticated session.
func (s *SessionManager) Logout() *AuthStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.authenticated = false
	s.username = ""
	s.userID = ""
	s.role = ""
	s.token = ""
	s.loggedInAt = time.Time{}

	baseURL := ""
	if s.client != nil {
		s.client.ClearAuth()
		baseURL = s.client.BaseURL()
	}

	return &AuthStatus{
		Authenticated: false,
		ServerURL:     baseURL,
		Message:       "Session logged out successfully. You must log in with ngatex_login to perform actions.",
	}
}

// GetStatus returns the current authentication status.
func (s *SessionManager) GetStatus() *AuthStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	baseURL := ""
	if s.client != nil {
		baseURL = s.client.BaseURL()
	}

	if !s.authenticated && s.token == "" {
		return &AuthStatus{
			Authenticated: false,
			ServerURL:     baseURL,
			Message:       "Not authenticated. Use 'ngatex_login' with username and password to log in.",
		}
	}

	return &AuthStatus{
		Authenticated: true,
		Username:      s.username,
		Role:          s.role,
		UserID:        s.userID,
		LoggedInAt:    &s.loggedInAt,
		ServerURL:     baseURL,
		Message:       fmt.Sprintf("Authenticated as '%s' (Role: %s).", s.username, s.role),
	}
}
