// Package proxy implements the reverse proxy for HTTP/1.1, HTTP/2,
// WebSocket, and gRPC traffic.
package proxy

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type contextKey string

const (
	ManageRedirectsKey contextKey = "manage-redirects"
	TargetNodeKey      contextKey = "target-node"
)

// ReverseProxy implements a reverse proxy to an upstream URL.
// It wraps net/http/httputil.ReverseProxy with custom error handling,
// header forwarding, and timeout support.
type ReverseProxy struct {
	upstream        *url.URL
	proxy           *httputil.ReverseProxy
	logger          *slog.Logger
	timeoutMs       int
	manageRedirects bool
}

// Option configures a ReverseProxy.
type Option func(*ReverseProxy)

// WithTimeout sets the upstream request timeout in milliseconds.
func WithTimeout(ms int) Option {
	return func(rp *ReverseProxy) {
		rp.timeoutMs = ms
	}
}

// WithLogger sets the logger for the proxy.
func WithLogger(l *slog.Logger) Option {
	return func(rp *ReverseProxy) {
		rp.logger = l
	}
}

// WithManageRedirects configures redirect rewriting.
func WithManageRedirects(manage bool) Option {
	return func(rp *ReverseProxy) {
		rp.manageRedirects = manage
	}
}

// New creates a new ReverseProxy that forwards requests to the given upstream URL.
func New(upstreamURL string, opts ...Option) (*ReverseProxy, error) {
	u, err := url.Parse(upstreamURL)
	if err != nil {
		return nil, err
	}

	rp := &ReverseProxy{
		upstream:  u,
		logger:    slog.Default(),
		timeoutMs: 30000, // 30s default
	}
	for _, opt := range opts {
		opt(rp)
	}

	// Build the underlying httputil reverse proxy.
	h1 := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	rp.proxy = &httputil.ReverseProxy{
		Director:       rp.director,
		Transport:      NewH2cTransport(h1),
		ErrorHandler:   rp.errorHandler,
		ModifyResponse: rp.modifyResponse,
	}

	return rp, nil
}
// ServeHTTP proxies the request to the upstream, respecting the configured timeout.
func (rp *ReverseProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Start trace span for proxying
	spanName := "proxy.forward"
	if IsGRPCRequest(r) {
		spanName = "proxy.grpc"
	}

	targetNode := rp.upstream.Host
	if ctxVal, ok := r.Context().Value(TargetNodeKey).(string); ok {
		targetNode = ctxVal
	}

	tr := otel.GetTracerProvider().Tracer("ngatex-gateway")
	ctx, span := tr.Start(r.Context(), spanName, trace.WithAttributes(
		attribute.String("http.target_node", targetNode),
		attribute.String("http.method", r.Method),
		attribute.String("http.target", r.URL.Path),
	))
	defer span.End()
	r = r.WithContext(ctx)

	// Transparent WebSocket support
	if IsWebSocketUpgrade(r) {
		wsp := NewWebSocketProxy(resolveHost(rp.upstream), rp.logger)
		wsp.ServeHTTP(w, r)
		return
	}

	if rp.timeoutMs > 0 {
		ctxTimeout, cancel := context.WithTimeout(ctx, time.Duration(rp.timeoutMs)*time.Millisecond)
		defer cancel()
		r = r.WithContext(ctxTimeout)
	}
	rp.proxy.ServeHTTP(w, r)
}

// resolveHost returns the host and default port if port is missing in u.
func resolveHost(u *url.URL) string {
	host := u.Host
	if !strings.Contains(host, ":") {
		if u.Scheme == "https" {
			host = host + ":443"
		} else {
			host = host + ":80"
		}
	}
	return host
}

// director modifies the request to target the upstream.
func (rp *ReverseProxy) director(req *http.Request) {
	target := rp.upstream

	req.URL.Scheme = target.Scheme
	req.URL.Host = target.Host

	// Preserve the original path if the upstream has no path,
	// otherwise join upstream path with request path.
	if target.Path != "" && target.Path != "/" {
		req.URL.Path = singleJoiningSlash(target.Path, req.URL.Path)
	}

	// Forward the original Host header.
	if _, ok := req.Header["X-Forwarded-Host"]; !ok {
		req.Header.Set("X-Forwarded-Host", req.Host)
	}
	if _, ok := req.Header["X-Forwarded-Proto"]; !ok {
		scheme := "http"
		if req.TLS != nil {
			scheme = "https"
		}
		req.Header.Set("X-Forwarded-Proto", scheme)
	}
	if _, ok := req.Header["X-Forwarded-For"]; !ok {
		if clientIP := req.RemoteAddr; clientIP != "" {
			// Strip port.
			if host, _, err := net.SplitHostPort(clientIP); err == nil {
				clientIP = host
			}
			req.Header.Set("X-Forwarded-For", clientIP)
		}
	}

	// Inject the current trace context context into headers
	otel.GetTextMapPropagator().Inject(req.Context(), propagation.HeaderCarrier(req.Header))

	req.Host = target.Host
}

// errorHandler handles proxy errors.
func (rp *ReverseProxy) errorHandler(w http.ResponseWriter, r *http.Request, err error) {
	rp.logger.Error("proxy error",
		"upstream", rp.upstream.String(),
		"method", r.Method,
		"path", r.URL.Path,
		"error", err,
	)

	if r.Context().Err() == context.DeadlineExceeded {
		http.Error(w, "Gateway Timeout", http.StatusGatewayTimeout)
		return
	}
	http.Error(w, "Bad Gateway", http.StatusBadGateway)
}

// singleJoiningSlash joins two URL path segments with exactly one slash.
func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}

// modifyResponse intercepts and rewrites redirect responses from upstream.
func (rp *ReverseProxy) modifyResponse(resp *http.Response) error {
	// Check if redirect management is enabled either statically or via request context.
	manage := rp.manageRedirects
	if resp.Request != nil {
		if ctxVal, ok := resp.Request.Context().Value(ManageRedirectsKey).(bool); ok {
			manage = ctxVal
		}
	}

	if !manage {
		return nil
	}

	// Check if response is redirect.
	if resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return nil
	}

	location := resp.Header.Get("Location")
	if location == "" {
		return nil
	}

	locURL, err := url.Parse(location)
	if err != nil {
		return nil
	}

	if resp.Request == nil {
		return nil
	}

	// 1. Rewrite absolute URLs targeting the upstream host.
	if locURL.IsAbs() {
		if locURL.Host == rp.upstream.Host {
			origHost := resp.Request.Header.Get("X-Forwarded-Host")
			origProto := resp.Request.Header.Get("X-Forwarded-Proto")
			if origHost != "" {
				locURL.Host = origHost
			}
			if origProto != "" {
				locURL.Scheme = origProto
			}

			// Prepend prefix if stripped and not already present.
			if prefix := resp.Request.Header.Get("X-Forwarded-Prefix"); prefix != "" {
				locURL.Path = prependPrefix(locURL.Path, prefix)
			}
			resp.Header.Set("Location", locURL.String())
		}
	} else {
		// 2. Rewrite relative URLs with a leading slash.
		if strings.HasPrefix(locURL.Path, "/") {
			if prefix := resp.Request.Header.Get("X-Forwarded-Prefix"); prefix != "" {
				locURL.Path = prependPrefix(locURL.Path, prefix)
				resp.Header.Set("Location", locURL.String())
			}
		}
	}

	return nil
}

// prependPrefix prepends prefix to path, ensuring single slash, and avoiding double prepending.
func prependPrefix(path, prefix string) string {
	if prefix == "" || prefix == "/" {
		return path
	}
	if path == prefix || strings.HasPrefix(path, prefix+"/") {
		return path
	}
	return singleJoiningSlash(prefix, path)
}
