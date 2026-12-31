package mcp_server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/saim-sahabir/ngatex/pkg/client"
)

func setupMockGateway(t *testing.T) (*httptest.Server, *client.Client) {
	t.Helper()

	mux := http.NewServeMux()

	// 1. Auth login mock
	mux.HandleFunc("/api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var req client.LoginRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Username == "admin" && req.Password == "admin12345" {
			_ = json.NewEncoder(w).Encode(client.LoginResponse{
				Status:   "success",
				Token:    "mock-jwt-token-xyz-123",
				Username: "admin",
				Role:     "SuperAdmin",
				User: map[string]interface{}{
					"id":       "user-root-1",
					"username": "admin",
					"role":     "SuperAdmin",
				},
			})
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Invalid username or password"})
	})

	// 2. Setup initial admin mock
	mux.HandleFunc("/api/v1/setup", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "success",
			"message": "First-time setup completed successfully",
			"token":   "mock-jwt-token-setup-admin",
			"user": map[string]interface{}{
				"id":       "user-root-1",
				"username": "superadmin",
				"role":     "SuperAdmin",
			},
		})
	})

	// 3. Status endpoint (requires auth)
	mux.HandleFunc("/api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		authHdr := r.Header.Get("Authorization")
		if authHdr == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
			return
		}
		_ = json.NewEncoder(w).Encode(client.SystemStatus{
			Status:    "running",
			Version:   "0.1.0-dev",
			Routes:    5,
			Database:  "sqlite",
			Cache:     "memory",
			PublicURL: "http://127.0.0.1:8080",
		})
	})

	// 4. Routes endpoint (requires auth)
	mux.HandleFunc("/api/v1/routes", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		authHdr := r.Header.Get("Authorization")
		if authHdr == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
			return
		}
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode([]client.Route{
				{
					ID:       "route-test",
					Path:     "/api/test/*",
					Upstream: "http://127.0.0.1:8000",
				},
			})
			return
		}
		if r.Method == http.MethodPost {
			var rt client.Route
			_ = json.NewDecoder(r.Body).Decode(&rt)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(rt)
			return
		}
	})

	ts := httptest.NewServer(mux)
	c := client.New(ts.URL)
	return ts, c
}

func TestMCPServer_AuthenticationEnforcement(t *testing.T) {
	ts, c := setupMockGateway(t)
	defer ts.Close()

	srv := NewServer(ServerConfig{
		Client: c,
	})
	ctx := context.Background()

	// 1. Initialize
	initReq := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","clientInfo":{"name":"test-client","version":"1.0"}}}`
	resp, err := srv.HandleJSONRPC(ctx, []byte(initReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("Initialize failed: %v, respErr: %v", err, resp.Error)
	}

	// 2. Tools list should include login, logout, auth_status, setup and management tools
	toolsReq := `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(toolsReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("tools/list failed: %v", err)
	}
	toolsMap := resp.Result.(map[string]interface{})
	toolsList := toolsMap["tools"].([]Tool)
	if len(toolsList) < 30 {
		t.Errorf("expected at least 30 tools, got %d", len(toolsList))
	}

	// 3. Unauthenticated tool call: ngatex_get_status MUST BE BLOCKED
	callStatusReq := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ngatex_get_status","arguments":{}}}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(callStatusReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("unexpected jsonrpc error: %v", err)
	}
	callRes := resp.Result.(CallToolResult)
	if !callRes.IsError {
		t.Fatalf("expected IsError: true for unauthenticated call to ngatex_get_status")
	}
	if !strings.Contains(callRes.Content[0].Text, "Authentication Required") {
		t.Errorf("expected Authentication Required message, got: %s", callRes.Content[0].Text)
	}

	// 4. Check auth status before login -> unauthenticated
	statusReq := `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"ngatex_auth_status","arguments":{}}}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(statusReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("ngatex_auth_status failed: %v", err)
	}
	statusRes := resp.Result.(CallToolResult)
	if strings.Contains(statusRes.Content[0].Text, `"authenticated": true`) {
		t.Errorf("expected authenticated: false before login, got: %s", statusRes.Content[0].Text)
	}

	// 5. Attempt login with wrong password -> should fail
	badLoginReq := `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"ngatex_login","arguments":{"username":"admin","password":"wrongpassword"}}}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(badLoginReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("unexpected jsonrpc error on bad login: %v", err)
	}
	badLoginRes := resp.Result.(CallToolResult)
	if !badLoginRes.IsError {
		t.Errorf("expected IsError: true on invalid credentials")
	}

	// 6. Login with valid credentials -> SUCCESS
	goodLoginReq := `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"ngatex_login","arguments":{"username":"admin","password":"admin12345"}}}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(goodLoginReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("good login failed: %v", err)
	}
	goodLoginRes := resp.Result.(CallToolResult)
	if goodLoginRes.IsError {
		t.Fatalf("login should succeed, got error: %s", goodLoginRes.Content[0].Text)
	}
	if !strings.Contains(goodLoginRes.Content[0].Text, "SuperAdmin") {
		t.Errorf("expected SuperAdmin role in login output, got: %s", goodLoginRes.Content[0].Text)
	}

	// 7. Verify auth status after login -> authenticated: true
	resp, err = srv.HandleJSONRPC(ctx, []byte(statusReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("ngatex_auth_status after login failed: %v", err)
	}
	statusRes = resp.Result.(CallToolResult)
	if !strings.Contains(statusRes.Content[0].Text, `"authenticated": true`) {
		t.Errorf("expected authenticated: true after login, got: %s", statusRes.Content[0].Text)
	}

	// 8. Protected tool call: ngatex_get_status MUST NOW SUCCEED
	resp, err = srv.HandleJSONRPC(ctx, []byte(callStatusReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("authenticated ngatex_get_status failed: %v", err)
	}
	callRes = resp.Result.(CallToolResult)
	if callRes.IsError {
		t.Fatalf("expected successful status response, got error: %s", callRes.Content[0].Text)
	}
	if !strings.Contains(callRes.Content[0].Text, "0.1.0-dev") {
		t.Errorf("expected 0.1.0-dev in status output, got: %s", callRes.Content[0].Text)
	}

	// 9. Protected tool call: ngatex_list_routes MUST NOW SUCCEED
	callRoutesReq := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"ngatex_list_routes","arguments":{}}}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(callRoutesReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("authenticated ngatex_list_routes failed: %v", err)
	}
	routesRes := resp.Result.(CallToolResult)
	if routesRes.IsError || !strings.Contains(routesRes.Content[0].Text, "route-test") {
		t.Errorf("expected route-test in routes output, got: %s", routesRes.Content[0].Text)
	}

	// 10. Read protected resource
	resReadReq := `{"jsonrpc":"2.0","id":8,"method":"resources/read","params":{"uri":"ngatex://system/status"}}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(resReadReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("resources/read failed: %v", err)
	}
	readRes := resp.Result.(ReadResourceResult)
	if len(readRes.Contents) == 0 || !strings.Contains(readRes.Contents[0].Text, "0.1.0-dev") {
		t.Errorf("expected status contents in read resource, got: %+v", readRes)
	}

	// 11. Logout
	logoutReq := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"ngatex_logout","arguments":{}}}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(logoutReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("ngatex_logout failed: %v", err)
	}

	// 12. Subsequent tool call MUST BE BLOCKED AGAIN
	resp, err = srv.HandleJSONRPC(ctx, []byte(callStatusReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("unexpected jsonrpc error: %v", err)
	}
	callRes = resp.Result.(CallToolResult)
	if !callRes.IsError || !strings.Contains(callRes.Content[0].Text, "Authentication Required") {
		t.Errorf("expected Authentication Required error after logout, got: %+v", callRes)
	}
}

func TestMCPServer_SetupFlow(t *testing.T) {
	ts, c := setupMockGateway(t)
	defer ts.Close()

	srv := NewServer(ServerConfig{Client: c})
	ctx := context.Background()

	setupReq := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"ngatex_setup","arguments":{"username":"superadmin","password":"password12345"}}}`
	resp, err := srv.HandleJSONRPC(ctx, []byte(setupReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("ngatex_setup failed: %v", err)
	}
	setupRes := resp.Result.(CallToolResult)
	if setupRes.IsError {
		t.Fatalf("setup should succeed, got error: %s", setupRes.Content[0].Text)
	}
	if !strings.Contains(setupRes.Content[0].Text, "SuperAdmin") {
		t.Errorf("expected SuperAdmin in setup result: %s", setupRes.Content[0].Text)
	}

	// Verify session is now authenticated
	statusReq := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"ngatex_auth_status","arguments":{}}}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(statusReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("auth status failed: %v", err)
	}
	statusRes := resp.Result.(CallToolResult)
	if !strings.Contains(statusRes.Content[0].Text, `"authenticated": true`) {
		t.Errorf("expected authenticated session after setup, got: %s", statusRes.Content[0].Text)
	}
}

func TestMCPServer_PreAuthenticatedOption(t *testing.T) {
	ts, c := setupMockGateway(t)
	defer ts.Close()

	// Preconfigure client with token
	c.SetToken("preconfigured-token")

	srv := NewServer(ServerConfig{Client: c})
	ctx := context.Background()

	callStatusReq := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"ngatex_get_status","arguments":{}}}`
	resp, err := srv.HandleJSONRPC(ctx, []byte(callStatusReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("pre-authenticated call failed: %v", err)
	}
	callRes := resp.Result.(CallToolResult)
	if callRes.IsError {
		t.Fatalf("expected success with pre-authenticated client, got error: %s", callRes.Content[0].Text)
	}
}

func TestMCPServer_Prompts(t *testing.T) {
	ts, c := setupMockGateway(t)
	defer ts.Close()

	srv := NewServer(ServerConfig{Client: c})
	ctx := context.Background()

	// 1. Prompts list
	promptsListReq := `{"jsonrpc":"2.0","id":1,"method":"prompts/list"}`
	resp, err := srv.HandleJSONRPC(ctx, []byte(promptsListReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("prompts/list failed: %v", err)
	}

	// 2. Prompts get: authenticate_and_manage
	promptGetReq := `{"jsonrpc":"2.0","id":2,"method":"prompts/get","params":{"name":"authenticate_and_manage","arguments":{"username":"alice"}}}`
	resp, err = srv.HandleJSONRPC(ctx, []byte(promptGetReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("prompts/get failed: %v", err)
	}
	pRes := resp.Result.(*GetPromptResult)
	if len(pRes.Messages) == 0 || !strings.Contains(pRes.Messages[0].Content.Text, "alice") {
		t.Errorf("expected prompt message to contain alice, got: %+v", pRes)
	}
}

func TestMCPServer_ServeStdio(t *testing.T) {
	ts, c := setupMockGateway(t)
	defer ts.Close()

	srv := NewServer(ServerConfig{Client: c})

	input := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}` + "\n" +
		`{"jsonrpc":"2.0","id":2,"method":"ping"}` + "\n" +
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ngatex_login","arguments":{"username":"admin","password":"admin12345"}}}` + "\n" +
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"ngatex_get_status","arguments":{}}}` + "\n"

	inBuf := bytes.NewBufferString(input)
	outBuf := &bytes.Buffer{}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := srv.ServeStdio(ctx, inBuf, outBuf)
	if err != nil {
		t.Fatalf("ServeStdio error: %v", err)
	}

	outStr := outBuf.String()
	if !strings.Contains(outStr, `"id":1`) || !strings.Contains(outStr, `"id":2`) || !strings.Contains(outStr, `"id":3`) || !strings.Contains(outStr, `"id":4`) {
		t.Errorf("expected responses in stdout buffer, got: %s", outStr)
	}
	if !strings.Contains(outStr, "0.1.0-dev") {
		t.Errorf("expected status output in response 4, got: %s", outStr)
	}
}

func TestMCPServer_WebHandlerAndSSE(t *testing.T) {
	ts, c := setupMockGateway(t)
	defer ts.Close()

	srv := NewServer(ServerConfig{Client: c})

	// 1. Test WebHandler direct
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	WebHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from WebHandler, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "NGateX — MCP Developer Studio") {
		t.Errorf("expected title in WebHandler HTML, got: %s", rec.Body.String()[:200])
	}

	// 2. Test HTTP message endpoint via Server HandleJSONRPC
	postReq := `{"jsonrpc":"2.0","id":100,"method":"tools/list"}`
	resp, err := srv.HandleJSONRPC(context.Background(), []byte(postReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("tools/list over jsonrpc failed: %v", err)
	}
}

func TestMCPServer_Apps(t *testing.T) {
	ts, c := setupMockGateway(t)
	defer ts.Close()

	srv := NewServer(ServerConfig{Client: c})
	ctx := context.Background()

	// Login first
	loginReq := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"ngatex_login","arguments":{"username":"admin","password":"admin12345"}}}`
	resp, err := srv.HandleJSONRPC(ctx, []byte(loginReq))
	if err != nil || resp.Error != nil {
		t.Fatalf("login failed: %v", err)
	}

	appTools := []string{
		"ngatex_app_traffic_dashboard",
		"ngatex_app_route_visualizer",
		"ngatex_app_security_auditor",
	}

	for i, toolName := range appTools {
		callReq := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":"%s","arguments":{}}}`, i+10, toolName)
		resp, err := srv.HandleJSONRPC(ctx, []byte(callReq))
		if err != nil || resp.Error != nil {
			t.Fatalf("call to app tool %s failed: %v", toolName, err)
		}
		res := resp.Result.(CallToolResult)
		if res.IsError {
			t.Fatalf("tool %s returned error: %s", toolName, res.Content[0].Text)
		}
		if len(res.Content) == 0 || !strings.Contains(res.Content[0].Text, "<!DOCTYPE html>") {
			t.Errorf("expected HTML payload from app tool %s, got: %+v", toolName, res.Content)
		}
	}
}

