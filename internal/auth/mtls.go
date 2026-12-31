package auth

import (
	"context"
	"crypto/x509"
	"net/http"
)

// MTLSAuthenticator validates client certificates against a trusted CA.
type MTLSAuthenticator struct {
	trustedCAs *x509.CertPool
}

// MTLSConfig configures the mTLS authenticator.
type MTLSConfig struct {
	// TrustedCAs is the pool of trusted certificate authorities.
	TrustedCAs *x509.CertPool
}

// NewMTLSAuthenticator creates a new mTLS authenticator.
func NewMTLSAuthenticator(cfg MTLSConfig) *MTLSAuthenticator {
	return &MTLSAuthenticator{
		trustedCAs: cfg.TrustedCAs,
	}
}

// Name returns "mtls".
func (m *MTLSAuthenticator) Name() string { return "mtls" }

// Authenticate verifies the client certificate presented in the TLS handshake.
func (m *MTLSAuthenticator) Authenticate(_ context.Context, r *http.Request) (*Identity, error) {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return nil, ErrUnauthenticated
	}

	cert := r.TLS.PeerCertificates[0]

	// Verify the certificate against the trusted CAs if configured.
	if m.trustedCAs != nil {
		opts := x509.VerifyOptions{
			Roots: m.trustedCAs,
		}
		if _, err := cert.Verify(opts); err != nil {
			return nil, ErrTokenInvalid
		}
	}

	return &Identity{
		ID:         cert.SerialNumber.String(),
		Username:   cert.Subject.CommonName,
		AuthMethod: "mtls",
	}, nil
}

var _ Authenticator = (*MTLSAuthenticator)(nil)
