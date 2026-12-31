package proxy

// HTTP/3 support is planned via quic-go.
// This is a stub for future implementation.
//
// When implemented, this will:
// 1. Listen with quic.ListenAddrEarly for HTTP/3 connections.
// 2. Advertise HTTP/3 via Alt-Svc headers on HTTP/1.1 and HTTP/2 responses.
// 3. Proxy requests to upstream over HTTP/3 when the upstream supports it.
//
// For now, HTTP/1.1 and HTTP/2 are fully supported.
