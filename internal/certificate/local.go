package certificate

import (
	"context"
	"crypto/tls"
	"fmt"
	"sync"
)

// LocalProvider implements certificate.Provider by loading a certificate
// from a static cert and key file configured on disk.
type LocalProvider struct {
	mu       sync.RWMutex
	certFile string
	keyFile  string
	cert     *tls.Certificate
}

// NewLocalProvider creates a new local certificate provider.
func NewLocalProvider(certFile, keyFile string) (*LocalProvider, error) {
	if certFile == "" || keyFile == "" {
		return nil, fmt.Errorf("local provider: certFile and keyFile must be specified")
	}
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("local provider load keypair: %w", err)
	}
	return &LocalProvider{
		certFile: certFile,
		keyFile:  keyFile,
		cert:     &cert,
	}, nil
}

// GetCertificate returns the pre-loaded static TLS certificate.
func (l *LocalProvider) GetCertificate(ctx context.Context, domain string) (*tls.Certificate, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.cert, nil
}

// Close shuts down the provider.
func (l *LocalProvider) Close() error {
	return nil
}
