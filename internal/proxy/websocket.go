package proxy

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
)

// WebSocketProxy proxies WebSocket connections by hijacking the connection
// and performing bidirectional byte-level forwarding.
type WebSocketProxy struct {
	upstream string
	logger   *slog.Logger
}

// NewWebSocketProxy creates a WebSocket proxy to the given upstream address.
func NewWebSocketProxy(upstream string, logger *slog.Logger) *WebSocketProxy {
	return &WebSocketProxy{
		upstream: upstream,
		logger:   logger,
	}
}

// IsWebSocketUpgrade checks if the request is a WebSocket upgrade.
func IsWebSocketUpgrade(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket") &&
		strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade")
}

// ServeHTTP hijacks the client connection and establishes a bidirectional
// tunnel to the upstream WebSocket server.
func (wsp *WebSocketProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Connect to upstream.
	upstreamConn, err := net.Dial("tcp", wsp.upstream)
	if err != nil {
		wsp.logger.Error("websocket proxy: dial upstream", "error", err, "upstream", wsp.upstream)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer upstreamConn.Close()

	// Hijack the client connection.
	hj, ok := w.(http.Hijacker)
	if !ok {
		wsp.logger.Error("websocket proxy: response writer does not support hijacking")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	clientConn, _, err := hj.Hijack()
	if err != nil {
		wsp.logger.Error("websocket proxy: hijack failed", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer clientConn.Close()

	// Forward the original HTTP request to the upstream (including upgrade headers).
	if err := r.Write(upstreamConn); err != nil {
		wsp.logger.Error("websocket proxy: write request to upstream", "error", err)
		return
	}

	// Bidirectional copy.
	errc := make(chan error, 2)
	go func() {
		_, err := io.Copy(upstreamConn, clientConn)
		errc <- err
	}()
	go func() {
		_, err := io.Copy(clientConn, upstreamConn)
		errc <- err
	}()

	// Wait for either direction to finish.
	<-errc
	wsp.logger.Debug("websocket connection closed", "upstream", wsp.upstream)
}
