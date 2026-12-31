package proxy

import (
	"encoding/binary"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func TestReverseProxyForwarding(t *testing.T) {
	// Create a test upstream server.
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Upstream", "true")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello from upstream"))
	}))
	defer upstream.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	rp, err := New(upstream.URL, WithLogger(logger))
	if err != nil {
		t.Fatalf("New proxy failed: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/test", nil)
	rec := httptest.NewRecorder()
	rp.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if body != "hello from upstream" {
		t.Errorf("expected 'hello from upstream', got %q", body)
	}
	if rec.Header().Get("X-Upstream") != "true" {
		t.Error("expected X-Upstream header from upstream")
	}
}

func TestReverseProxyForwardedHeaders(t *testing.T) {
	// Upstream that echoes back the forwarding headers.
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Got-Forwarded-Host", r.Header.Get("X-Forwarded-Host"))
		w.Header().Set("X-Got-Forwarded-Proto", r.Header.Get("X-Forwarded-Proto"))
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	rp, err := New(upstream.URL, WithLogger(logger))
	if err != nil {
		t.Fatalf("New proxy failed: %v", err)
	}

	req := httptest.NewRequest("GET", "/test", nil)
	req.Host = "api.example.com"
	rec := httptest.NewRecorder()
	rp.ServeHTTP(rec, req)

	if rec.Header().Get("X-Got-Forwarded-Host") != "api.example.com" {
		t.Errorf("expected X-Forwarded-Host api.example.com, got %s", rec.Header().Get("X-Got-Forwarded-Host"))
	}
	if rec.Header().Get("X-Got-Forwarded-Proto") != "http" {
		t.Errorf("expected X-Forwarded-Proto http, got %s", rec.Header().Get("X-Got-Forwarded-Proto"))
	}
}

func TestReverseProxyBadUpstream(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	// Point to a port that doesn't exist.
	rp, err := New("http://127.0.0.1:1", WithLogger(logger), WithTimeout(1000))
	if err != nil {
		t.Fatalf("New proxy failed: %v", err)
	}

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()
	rp.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("expected 502 for bad upstream, got %d", rec.Code)
	}
}

func TestReverseProxyMethodPreserved(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.Method))
	}))
	defer upstream.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	rp, err := New(upstream.URL, WithLogger(logger))
	if err != nil {
		t.Fatal(err)
	}

	for _, method := range []string{"GET", "POST", "PUT", "DELETE", "PATCH"} {
		req := httptest.NewRequest(method, "/test", nil)
		rec := httptest.NewRecorder()
		rp.ServeHTTP(rec, req)

		if rec.Body.String() != method {
			t.Errorf("expected method %s to be forwarded, upstream got %s", method, rec.Body.String())
		}
	}
}

func TestIsWebSocketUpgrade(t *testing.T) {
	tests := []struct {
		name     string
		headers  map[string]string
		expected bool
	}{
		{"websocket", map[string]string{"Upgrade": "websocket", "Connection": "upgrade"}, true},
		{"WebSocket caps", map[string]string{"Upgrade": "WebSocket", "Connection": "Upgrade"}, true},
		{"no upgrade", map[string]string{}, false},
		{"wrong upgrade", map[string]string{"Upgrade": "h2c", "Connection": "upgrade"}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/ws", nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			if got := IsWebSocketUpgrade(req); got != tc.expected {
				t.Errorf("IsWebSocketUpgrade = %v, want %v", got, tc.expected)
			}
		})
	}
}

func TestReverseProxyRedirectRewriting(t *testing.T) {
	// Create an upstream that redirects based on request headers/params.
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := r.URL.Query().Get("target")
		if target != "" {
			w.Header().Set("Location", target)
		} else {
			w.Header().Set("Location", "http://"+r.Host+"/login")
		}
		w.WriteHeader(http.StatusFound)
	}))
	defer upstream.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("manage redirects active - absolute matching url", func(t *testing.T) {
		rp, _ := New(upstream.URL, WithLogger(logger), WithManageRedirects(true))
		req := httptest.NewRequest("GET", "/test", nil)
		req.Host = "gateway.local"
		rec := httptest.NewRecorder()
		rp.ServeHTTP(rec, req)

		loc := rec.Header().Get("Location")
		if loc != "http://gateway.local/login" {
			t.Errorf("expected rewritten location http://gateway.local/login, got %s", loc)
		}
	})

	t.Run("manage redirects disabled - absolute matching url", func(t *testing.T) {
		rp, _ := New(upstream.URL, WithLogger(logger), WithManageRedirects(false))
		req := httptest.NewRequest("GET", "/test", nil)
		req.Host = "gateway.local"
		rec := httptest.NewRecorder()
		rp.ServeHTTP(rec, req)

		loc := rec.Header().Get("Location")
		// Host of upstream.URL has the port
		if loc == "http://gateway.local/login" {
			t.Errorf("expected location to not be rewritten, got %s", loc)
		}
	})

	t.Run("manage redirects active - relative url with prefix", func(t *testing.T) {
		rp, _ := New(upstream.URL, WithLogger(logger), WithManageRedirects(true))
		// Request with query target = relative path
		req := httptest.NewRequest("GET", "/test?target=/login", nil)
		req.Host = "gateway.local"
		req.Header.Set("X-Forwarded-Prefix", "/api/v1")
		rec := httptest.NewRecorder()
		rp.ServeHTTP(rec, req)

		loc := rec.Header().Get("Location")
		if loc != "/api/v1/login" {
			t.Errorf("expected location /api/v1/login, got %s", loc)
		}
	})

	t.Run("manage redirects active - relative url already has prefix", func(t *testing.T) {
		rp, _ := New(upstream.URL, WithLogger(logger), WithManageRedirects(true))
		req := httptest.NewRequest("GET", "/test?target=/api/v1/login", nil)
		req.Host = "gateway.local"
		req.Header.Set("X-Forwarded-Prefix", "/api/v1")
		rec := httptest.NewRecorder()
		rp.ServeHTTP(rec, req)

		loc := rec.Header().Get("Location")
		if loc != "/api/v1/login" {
			t.Errorf("expected location /api/v1/login (no duplicate prefix), got %s", loc)
		}
	})

	t.Run("manage redirects active - external absolute url", func(t *testing.T) {
		rp, _ := New(upstream.URL, WithLogger(logger), WithManageRedirects(true))
		req := httptest.NewRequest("GET", "/test?target=https://google.com/login", nil)
		req.Host = "gateway.local"
		rec := httptest.NewRecorder()
		rp.ServeHTTP(rec, req)

		loc := rec.Header().Get("Location")
		if loc != "https://google.com/login" {
			t.Errorf("expected external location to be untouched, got %s", loc)
		}
	})
}

func TestWebSocketProxy(t *testing.T) {
	// Start a mock TCP backend that acts as websocket echo
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Read upgrade request
		buf := make([]byte, 1024)
		n, _ := conn.Read(buf)
		reqStr := string(buf[:n])
		if !strings.Contains(reqStr, "Upgrade: websocket") {
			return
		}

		// Write upgrade response
		resp := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"
		conn.Write([]byte(resp))

		// Echo back anything received
		io.Copy(conn, conn)
	}()

	backendAddr := ln.Addr().String()

	// Create WebSocketProxy
	wsp := NewWebSocketProxy(backendAddr, slog.Default())

	// Start a local HTTP server hosting the websocket proxy
	server := httptest.NewServer(wsp)
	defer server.Close()

	// Make upgrade request
	clientConn, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer clientConn.Close()

	req := "GET /ws HTTP/1.1\r\nHost: localhost\r\nUpgrade: websocket\r\nConnection: upgrade\r\n\r\n"
	clientConn.Write([]byte(req))

	respBuf := make([]byte, 1024)
	n, err := clientConn.Read(respBuf)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(respBuf[:n]), "101 Switching Protocols") {
		t.Fatalf("expected 101 status, got: %s", string(respBuf[:n]))
	}

	// Send data frame
	payload := "hello ws"
	clientConn.Write([]byte(payload))

	// Read echoed data
	n, err = clientConn.Read(respBuf)
	if err != nil {
		t.Fatal(err)
	}
	if string(respBuf[:n]) != payload {
		t.Errorf("expected payload %q, got %q", payload, string(respBuf[:n]))
	}
}

func TestFastCGIProxy(t *testing.T) {
	// Start local TCP server simulating Laravel/PHP-FPM fastcgi responder
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Read fcgiBeginRequest
		header := make([]byte, 8)
		io.ReadFull(conn, header)
		contentLen := binary.BigEndian.Uint16(header[4:6])
		body := make([]byte, contentLen)
		io.ReadFull(conn, body)

		// Read params until empty params record is received
		for {
			io.ReadFull(conn, header)
			recType := header[1]
			cLen := binary.BigEndian.Uint16(header[4:6])
			if cLen > 0 {
				pBody := make([]byte, cLen)
				io.ReadFull(conn, pBody)
			}
			if recType == fcgiParams && cLen == 0 {
				break
			}
		}

		// Read empty stdin record (end of request body)
		io.ReadFull(conn, header)

		// Write fcgiStdout response: status and simple body
		respContent := []byte("Status: 200 OK\r\nContent-Type: text/plain\r\n\r\nHello FastCGI")
		writeRecord(conn, fcgiStdout, 1, respContent)

		// Write empty fcgiStdout to signal end of stream
		writeRecord(conn, fcgiStdout, 1, nil)

		// Write fcgiEndRequest
		endBody := make([]byte, 8)
		writeRecord(conn, fcgiEndRequest, 1, endBody)
	}()

	fcgiAddr := ln.Addr().String()
	proxy := NewFastCGIProxy("tcp", fcgiAddr, "/var/www/index.php")

	req := httptest.NewRequest("GET", "/test-fcgi", nil)
	rec := httptest.NewRecorder()
	proxy.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "Hello FastCGI" {
		t.Errorf("expected 'Hello FastCGI', got %q", rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "text/plain" {
		t.Errorf("expected header Content-Type: text/plain, got %s", rec.Header().Get("Content-Type"))
	}
}

func TestH2cAndGRPCProxy(t *testing.T) {
	// Create an h2c handler
	h2cHandler := h2c.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			t.Errorf("expected HTTP/2 request, got HTTP/%d.%d", r.ProtoMajor, r.ProtoMinor)
		}
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "grpc-status")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("grpc-payload"))
		w.Header().Set("grpc-status", "0")
	}), &http2.Server{})

	// Start standard local TCP server with h2c handler
	server := httptest.NewUnstartedServer(h2cHandler)
	server.EnableHTTP2 = true
	server.Start()
	defer server.Close()

	// Create reverse proxy targeting this h2c server
	rp, err := New(server.URL, WithLogger(slog.Default()))
	if err != nil {
		t.Fatal(err)
	}

	// Create request with application/grpc content-type
	req := httptest.NewRequest("POST", "/grpc.TestService/TestMethod", nil)
	req.Header.Set("Content-Type", "application/grpc")
	rec := httptest.NewRecorder()

	rp.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/grpc" {
		t.Errorf("expected Content-Type application/grpc, got %s", rec.Header().Get("Content-Type"))
	}
	if rec.Body.String() != "grpc-payload" {
		t.Errorf("expected 'grpc-payload', got %q", rec.Body.String())
	}
}
