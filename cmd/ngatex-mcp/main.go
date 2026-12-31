package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/saim-sahabir/ngatex/mcp_server"
	"github.com/saim-sahabir/ngatex/pkg/client"
)

var version = "0.1.0"

func main() {
	transport := flag.String("transport", "stdio", "MCP transport protocol: 'stdio' or 'sse'")
	port := flag.Int("port", 8082, "Port for SSE transport")
	adminURL := flag.String("admin-url", "http://127.0.0.1:8081/api/v1", "NGateX Admin API URL")
	apiKey := flag.String("api-key", "", "NGateX Admin API Key")
	token := flag.String("token", "", "NGateX Admin JWT Token")
	requireAuth := flag.Bool("require-auth", true, "Enforce user authentication before tool execution (default true)")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	var opts []client.Option
	if *apiKey != "" {
		opts = append(opts, client.WithAPIKey(*apiKey))
	}
	if *token != "" {
		opts = append(opts, client.WithToken(*token))
	}

	apiClient := client.New(*adminURL, opts...)

	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	srv := mcp_server.NewServer(mcp_server.ServerConfig{
		Client:       apiClient,
		ServerName:   "ngatex-mcp",
		Version:      version,
		Logger:       logger,
		RequiresAuth: requireAuth,
	})

	var err error
	if *transport == "stdio" {
		err = srv.ServeStdio(ctx, os.Stdin, os.Stdout)
	} else if *transport == "sse" || *transport == "http" {
		addr := fmt.Sprintf(":%d", *port)
		err = srv.ServeSSE(ctx, addr)
	} else {
		fmt.Fprintf(os.Stderr, "Unknown transport: %s\n", *transport)
		os.Exit(1)
	}

	if err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "MCP server error: %v\n", err)
		os.Exit(1)
	}
}
