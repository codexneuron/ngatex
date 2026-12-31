// Package certificate defines the certificate provider interface
// for TLS certificate management (local certs, Let's Encrypt).
package certificate

import (
	"context"
	"crypto/tls"

	"github.com/saim-sahabir/ngatex/internal/config"
)

// Provider defines the interface for certificate providers.
type Provider interface {
	// GetCertificate returns the TLS certificate for the given domain.
	GetCertificate(ctx context.Context, domain string) (*tls.Certificate, error)

	// Close shuts down the certificate provider.
	Close() error
}

// NewProvider creates a certificate provider based on the TLS configuration.
func NewProvider(cfg config.TLSConfig) (Provider, error) {
	if cfg.AutoCert {
		return NewAutoCertProvider("certs-cache", nil), nil
	}
	return NewLocalProvider(cfg.CertFile, cfg.KeyFile)
}
