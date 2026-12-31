// Package cache defines the cache provider interface and implementations.
package cache

import (
	"context"
	"fmt"
	"time"
)

// Provider defines the interface for cache backends.
type Provider interface {
	// Get retrieves a value by key. Returns the value, whether it was found, and any error.
	Get(ctx context.Context, key string) ([]byte, bool, error)

	// Set stores a value with the given TTL.
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error

	// Delete removes a value by key.
	Delete(ctx context.Context, key string) error

	// Close shuts down the cache provider.
	Close() error
}

// NewProvider creates a cache provider based on the driver name.
func NewProvider(driver string, redisURL string) (Provider, error) {
	switch driver {
	case "memory", "":
		return NewMemoryProvider()
	case "redis":
		return NewRedisProvider(redisURL)
	default:
		return nil, fmt.Errorf("unknown cache driver: %q", driver)
	}
}
