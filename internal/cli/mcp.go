package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/mcp_server"
	"github.com/saim-sahabir/ngatex/pkg/client"
)

var (
	mcpTransport   string
	mcpPort        int
	mcpAdminURL    string
	mcpAPIKey      string
	mcpToken       string
	mcpRequireAuth bool
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Start the NGateX Model Context Protocol (MCP) server for LLMs",
	Long: `Start the NGateX Model Context Protocol (MCP) server to allow AI agents and LLMs
(Claude Desktop, Cursor, Antigravity, VS Code, OpenAI, etc.) to configure, manage,
observe, and operate NGateX from A to Z.

Transports:
  stdio (default)  - Communicates via standard input/output (ideal for Claude Desktop, Cursor, IDEs)
  sse              - Starts an HTTP/SSE streaming server for remote agent workflows

Examples:
  ngatex mcp
  ngatex mcp --transport sse --port 8082
  ngatex mcp --admin-url http://127.0.0.1:8081 --api-key my-api-key`,
	RunE: runMCP,
}

func init() {
	rootCmd.AddCommand(mcpCmd)

	mcpCmd.Flags().StringVarP(&mcpTransport, "transport", "t", "stdio", "MCP transport protocol: 'stdio' or 'sse'")
	mcpCmd.Flags().IntVarP(&mcpPort, "port", "p", 8082, "Port to listen on when using 'sse' transport")
	mcpCmd.Flags().StringVar(&mcpAdminURL, "admin-url", "", "Base URL of the running NGateX Admin API (default: resolved from config)")
	mcpCmd.Flags().StringVar(&mcpAPIKey, "api-key", "", "API key for authenticating with NGateX Admin API")
	mcpCmd.Flags().StringVar(&mcpToken, "token", "", "Bearer JWT token for authenticating with NGateX Admin API")
	mcpCmd.Flags().BoolVar(&mcpRequireAuth, "require-auth", true, "Enforce user authentication before tool execution")
}

func runMCP(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful termination
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	var opts []client.Option
	if mcpAPIKey != "" {
		opts = append(opts, client.WithAPIKey(mcpAPIKey))
	}
	if mcpToken != "" {
		opts = append(opts, client.WithToken(mcpToken))
	}

	targetURL := mcpAdminURL
	if targetURL == "" {
		_, resolvedURL, err := getAdminClient()
		if err == nil && resolvedURL != "" {
			targetURL = resolvedURL
		} else {
			targetURL = "http://127.0.0.1:8081/api/v1"
		}
	}

	apiClient := client.New(targetURL, opts...)

	// Configure logger to output to stderr so stdout remains clean for stdio JSON-RPC
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	srv := mcp_server.NewServer(mcp_server.ServerConfig{
		Client:       apiClient,
		ServerName:   "ngatex-mcp",
		Version:      "0.1.0",
		Logger:       logger,
		RequiresAuth: &mcpRequireAuth,
	})

	switch mcpTransport {
	case "stdio":
		return srv.ServeStdio(ctx, os.Stdin, os.Stdout)
	case "sse", "http":
		addr := fmt.Sprintf(":%d", mcpPort)
		return srv.ServeSSE(ctx, addr)
	default:
		return fmt.Errorf("unknown transport %q (supported: 'stdio', 'sse')", mcpTransport)
	}
}
