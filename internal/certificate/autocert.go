package certificate

import (
	"context"
	"crypto/tls"
	"golang.org/x/crypto/acme/autocert"
)

// AutoCertProvider implements certificate.Provider by wrapping autocert.Manager.
type AutoCertProvider struct {
	manager *autocert.Manager
}

// NewAutoCertProvider creates a new autocert provider.
func NewAutoCertProvider(cacheDir string, hostWhitelist []string) *AutoCertProvider {
	if cacheDir == "" {
		cacheDir = "certs-cache"
	}
	var hostPolicy autocert.HostPolicy
	if len(hostWhitelist) > 0 {
		hostPolicy = autocert.HostWhitelist(hostWhitelist...)
	} else {
		// Allow any host by default if whitelist is empty.
		hostPolicy = func(ctx context.Context, host string) error {
			return nil
		}
	}
	manager := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: hostPolicy,
		Cache:      autocert.DirCache(cacheDir),
	}
	return &AutoCertProvider{manager: manager}
}

// GetCertificate retrieves the certificate dynamically using Let's Encrypt autocert.
func (a *AutoCertProvider) GetCertificate(ctx context.Context, domain string) (*tls.Certificate, error) {
	hello := &tls.ClientHelloInfo{
		ServerName: domain,
	}
	return a.manager.GetCertificate(hello)
}

// Close shuts down the provider.
func (a *AutoCertProvider) Close() error {
	return nil
}
