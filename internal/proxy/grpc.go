package proxy

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/http2"
)

// H2cTransport routes cleartext HTTP/2 and gRPC requests to an h2c client,
// while letting normal HTTP/1.1 or HTTPS requests use the standard transport.
type H2cTransport struct {
	HTTP1Transport *http.Transport
	H2cTransport   *http2.Transport
}

// NewH2cTransport creates a new H2cTransport wrapping the given HTTP/1.1 transport.
func NewH2cTransport(h1 *http.Transport) *H2cTransport {
	return &H2cTransport{
		HTTP1Transport: h1,
		H2cTransport: &http2.Transport{
			AllowHTTP: true,
			DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
				return (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext(ctx, network, addr)
			},
		},
	}
}

// RoundTrip executes a single HTTP transaction.
func (t *H2cTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Detect cleartext HTTP/2 or gRPC requests
	isGrpc := strings.HasPrefix(req.Header.Get("Content-Type"), "application/grpc")
	isH2c := req.Header.Get("Upgrade") == "h2c" || req.ProtoMajor == 2

	if req.URL.Scheme == "http" && (isGrpc || isH2c) {
		// Set protocol version to HTTP/2
		req.Proto = "HTTP/2.0"
		req.ProtoMajor = 2
		req.ProtoMinor = 0
		return t.H2cTransport.RoundTrip(req)
	}
	return t.HTTP1Transport.RoundTrip(req)
}

// IsGRPCRequest checks if the incoming request is gRPC traffic.
func IsGRPCRequest(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/grpc")
}
