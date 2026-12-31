package proxy

// HTTP/2 support is built into Go's net/http package.
// When TLS is enabled, HTTP/2 is negotiated automatically via ALPN.
// The ReverseProxy in proxy.go already sets ForceAttemptHTTP2: true
// on the transport, enabling HTTP/2 over TLS without additional code.
//
// For HTTP/2 cleartext (h2c), a wrapper can be added here if needed.
// Currently, HTTP/2 is fully supported through the main ReverseProxy.
