package mcp_server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/saim-sahabir/ngatex/pkg/client"
)

// ServerConfig configures the NGateX MCP Server.
type ServerConfig struct {
	Client       *client.Client
	ServerName   string
	Version      string
	Logger       *slog.Logger
	RequiresAuth *bool // If true, requires explicit login unless pre-authenticated
}

// Server is the NGateX Model Context Protocol server.
type Server struct {
	session   *SessionManager
	tools     map[string]RegisteredTool
	resources map[string]RegisteredResource
	prompts   map[string]Prompt
	info      ServerInfo
	logger    *slog.Logger
	mu        sync.RWMutex
}

// NewServer creates a new MCP Server instance with session management.
func NewServer(cfg ServerConfig) *Server {
	name := cfg.ServerName
	if name == "" {
		name = "ngatex-mcp"
	}
	version := cfg.Version
	if version == "" {
		version = "0.1.0"
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	}

	reqAuth := true
	if cfg.RequiresAuth != nil {
		reqAuth = *cfg.RequiresAuth
	}

	session := NewSessionManager(cfg.Client, reqAuth)

	return &Server{
		session:   session,
		tools:     GetToolRegistry(),
		resources: GetResourceRegistry(),
		prompts:   GetPromptRegistry(),
		info: ServerInfo{
			Name:    name,
			Version: version,
		},
		logger: logger,
	}
}

// SetClient updates the active NGateX API client.
func (s *Server) SetClient(c *client.Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.session.SetClient(c)
}

// GetClient returns the current client from the session manager.
func (s *Server) GetClient() *client.Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.session.GetClient()
}

// GetSession returns the active session manager.
func (s *Server) GetSession() *SessionManager {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.session
}

// HandleJSONRPC processes a single JSON-RPC 2.0 message and returns a response.
func (s *Server) HandleJSONRPC(ctx context.Context, reqBytes []byte) (*JSONRPCResponse, error) {
	var req JSONRPCRequest
	if err := json.Unmarshal(reqBytes, &req); err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      nil,
			Error: &JSONRPCError{
				Code:    CodeParseError,
				Message: fmt.Sprintf("Failed to parse JSON-RPC request: %v", err),
			},
		}, nil
	}

	if req.JSONRPC != "2.0" {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeInvalidRequest,
				Message: "Invalid JSON-RPC protocol version (expected '2.0')",
			},
		}, nil
	}

	s.logger.Debug("MCP JSON-RPC request received", "method", req.Method, "id", req.ID)

	// In JSON-RPC 2.0, notifications (messages without an ID) MUST NOT receive any response.
	if req.ID == nil || strings.HasPrefix(req.Method, "notifications/") {
		s.logger.Debug("MCP notification received", "method", req.Method)
		return nil, nil
	}

	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)

	case "ping":
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]interface{}{},
		}, nil

	case "tools/list":
		return s.handleToolsList(req)

	case "tools/call":
		return s.handleToolsCall(ctx, req)

	case "resources/list":
		return s.handleResourcesList(req)

	case "resources/read":
		return s.handleResourcesRead(ctx, req)

	case "resources/templates/list":
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"resourceTemplates": []interface{}{},
			},
		}, nil

	case "resources/subscribe", "resources/unsubscribe":
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]interface{}{},
		}, nil

	case "prompts/list":
		return s.handlePromptsList(req)

	case "prompts/get":
		return s.handlePromptsGet(req)

	case "logging/setLevel":
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]interface{}{},
		}, nil

	case "completion/complete":
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"completion": map[string]interface{}{
					"values": []string{},
				},
			},
		}, nil

	case "roots/list":
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"roots": []interface{}{},
			},
		}, nil

	default:
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeMethodNotFound,
				Message: fmt.Sprintf("Method %q not supported", req.Method),
			},
		}, nil
	}
}

func (s *Server) handleInitialize(req JSONRPCRequest) (*JSONRPCResponse, error) {
	var params InitializeParams
	if len(req.Params) > 0 {
		_ = json.Unmarshal(req.Params, &params)
	}

	protoVer := "2024-11-05"
	if params.ProtocolVersion != "" {
		protoVer = params.ProtocolVersion
	}

	result := InitializeResult{
		ProtocolVersion: protoVer,
		Capabilities: ServerCapabilities{
			Tools:     &ToolsCapability{ListChanged: true},
			Resources: &ResourcesCapability{ListChanged: true},
			Prompts:   &PromptsCapability{ListChanged: true},
		},
		ServerInfo: s.info,
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}, nil
}

func (s *Server) handleToolsList(req JSONRPCRequest) (*JSONRPCResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	toolsList := make([]Tool, 0, len(s.tools))
	for _, rt := range s.tools {
		toolsList = append(toolsList, rt.Tool)
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"tools": toolsList,
		},
	}, nil
}

func (s *Server) handleToolsCall(ctx context.Context, req JSONRPCRequest) (*JSONRPCResponse, error) {
	var params CallToolParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeInvalidParams,
				Message: fmt.Sprintf("Invalid parameters for tools/call: %v", err),
			},
		}, nil
	}

	s.mu.RLock()
	tool, exists := s.tools[params.Name]
	session := s.session
	s.mu.RUnlock()

	if !exists {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeMethodNotFound,
				Message: fmt.Sprintf("Tool %q not found", params.Name),
			},
		}, nil
	}

	// AUTHENTICATION GATEKEEPER:
	// If the tool requires authentication and the user is not logged in, reject execution.
	if tool.RequireAuth && !session.IsAuthenticated() {
		s.logger.Warn("Unauthenticated tool execution blocked", "tool", params.Name)
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: CallToolResult{
				Content: []ToolContent{
					{
						Type: "text",
						Text: "🔒 Authentication Required: You are not logged in.\n\n" +
							"You must authenticate before performing any operations in NGateX.\n" +
							"Please ask the user for their NGateX username and password, then execute the 'ngatex_login' tool:\n" +
							"  ngatex_login(username: \"<username>\", password: \"<password>\")\n\n" +
							"If this is a fresh NGateX installation where no admin exists yet, use 'ngatex_setup' to initialize.",
					},
				},
				IsError: true,
			},
		}, nil
	}

	out, err := tool.Handler(ctx, session, params.Arguments)
	if err != nil {
		s.logger.Warn("Tool execution error", "tool", params.Name, "error", err)
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: CallToolResult{
				Content: []ToolContent{
					{
						Type: "text",
						Text: fmt.Sprintf("Error executing tool %s: %v", params.Name, err),
					},
				},
				IsError: true,
			},
		}, nil
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: CallToolResult{
			Content: []ToolContent{
				{
					Type: "text",
					Text: out,
				},
			},
			IsError: false,
		},
	}, nil
}

func (s *Server) handleResourcesList(req JSONRPCRequest) (*JSONRPCResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	resList := make([]Resource, 0, len(s.resources))
	for _, rr := range s.resources {
		resList = append(resList, rr.Resource)
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"resources": resList,
		},
	}, nil
}

func (s *Server) handleResourcesRead(ctx context.Context, req JSONRPCRequest) (*JSONRPCResponse, error) {
	var params ReadResourceParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeInvalidParams,
				Message: fmt.Sprintf("Invalid parameters for resources/read: %v", err),
			},
		}, nil
	}

	s.mu.RLock()
	res, exists := s.resources[params.URI]
	session := s.session
	s.mu.RUnlock()

	if !exists {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeMethodNotFound,
				Message: fmt.Sprintf("Resource %q not found", params.URI),
			},
		}, nil
	}

	// AUTHENTICATION GATEKEEPER FOR RESOURCES:
	if res.RequireAuth && !session.IsAuthenticated() {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeInternalError,
				Message: "Authentication required: Please log in using the 'ngatex_login' tool before reading NGateX resources.",
			},
		}, nil
	}

	text, err := res.Handler(ctx, session)
	if err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeInternalError,
				Message: fmt.Sprintf("Failed to read resource %s: %v", params.URI, err),
			},
		}, nil
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: ReadResourceResult{
			Contents: []ResourceContents{
				{
					URI:      res.Resource.URI,
					MimeType: res.Resource.MimeType,
					Text:     text,
				},
			},
		},
	}, nil
}

func (s *Server) handlePromptsList(req JSONRPCRequest) (*JSONRPCResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	promptsList := make([]Prompt, 0, len(s.prompts))
	for _, p := range s.prompts {
		promptsList = append(promptsList, p)
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"prompts": promptsList,
		},
	}, nil
}

func (s *Server) handlePromptsGet(req JSONRPCRequest) (*JSONRPCResponse, error) {
	var params GetPromptParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeInvalidParams,
				Message: fmt.Sprintf("Invalid parameters for prompts/get: %v", err),
			},
		}, nil
	}

	res, err := RenderPrompt(params.Name, params.Arguments)
	if err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    CodeMethodNotFound,
				Message: err.Error(),
			},
		}, nil
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  res,
	}, nil
}

// --- Transports ---

// ServeStdio runs the MCP server reading JSON-RPC from standard input and writing to standard output.
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	// Allow large tokens (up to 4MB for configs and metrics)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	s.logger.Info("Starting NGateX MCP Server over stdio")

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		resp, err := s.HandleJSONRPC(ctx, line)
		if err != nil {
			s.logger.Error("Failed to handle JSON-RPC", "error", err)
			continue
		}

		if resp != nil {
			respBytes, err := json.Marshal(resp)
			if err != nil {
				s.logger.Error("Failed to marshal JSON-RPC response", "error", err)
				continue
			}
			_, _ = out.Write(respBytes)
			_, _ = out.Write([]byte("\n"))
		}
	}

	return scanner.Err()
}

// ServeSSE runs an HTTP/SSE server with embedded Developer Studio for remote MCP clients and browser testing.
func (s *Server) ServeSSE(ctx context.Context, addr string) error {
	mux := http.NewServeMux()

	// Embedded Developer Studio Web UI for interactive tool testing and inspection
	webHandler := WebHandler()
	mux.Handle("/dev", webHandler)
	mux.Handle("/ui", webHandler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			webHandler.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})

	// SSE endpoint for server-to-client notifications
	mux.HandleFunc("/sse", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
			return
		}

		// Initial connection event
		fmt.Fprintf(w, "event: endpoint\ndata: /message\n\n")
		flusher.Flush()

		<-r.Context().Done()
	})

	// HTTP POST message endpoint for client-to-server requests
	mux.HandleFunc("/message", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		resp, err := s.HandleJSONRPC(r.Context(), body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if resp != nil {
			_ = json.NewEncoder(w).Encode(resp)
		} else {
			w.WriteHeader(http.StatusAccepted)
		}
	})

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	s.logger.Info("Starting NGateX MCP Server over SSE/HTTP", "address", addr, "web_ui", fmt.Sprintf("http://localhost%s", addr))

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	return server.ListenAndServe()
}
