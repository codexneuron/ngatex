package cache

import (
	"context"
	"sync"
	"time"
)

// MemoryProvider implements cache.Provider using a simple in-memory map with TTL.
// For production, this can be swapped with Ristretto for better performance
// and memory management, but this built-in implementation has zero dependencies.
type MemoryProvider struct {
	mu    sync.RWMutex
	items map[string]*cacheItem
	done  chan struct{}
}

type cacheItem struct {
	value     []byte
	expiresAt time.Time
}

// NewMemoryProvider creates a new in-memory cache provider.
func NewMemoryProvider() (*MemoryProvider, error) {
	m := &MemoryProvider{
		items: make(map[string]*cacheItem),
		done:  make(chan struct{}),
	}
	// Start background cleanup goroutine.
	go m.cleanup()
	return m, nil
}

// Get retrieves a value by key.
func (m *MemoryProvider) Get(_ context.Context, key string) ([]byte, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item, ok := m.items[key]
	if !ok {
		return nil, false, nil
	}
	if !item.expiresAt.IsZero() && time.Now().After(item.expiresAt) {
		return nil, false, nil // Expired.
	}

	// Return a copy to avoid data races.
	val := make([]byte, len(item.value))
	copy(val, item.value)
	return val, true, nil
}

// Set stores a value with the given TTL. A zero TTL means no expiration.
func (m *MemoryProvider) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	item := &cacheItem{
		value: make([]byte, len(value)),
	}
	copy(item.value, value)

	if ttl > 0 {
		item.expiresAt = time.Now().Add(ttl)
	}

	m.items[key] = item
	return nil
}

// Delete removes a value by key.
func (m *MemoryProvider) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, key)
	return nil
}

// Close stops the cleanup goroutine.
func (m *MemoryProvider) Close() error {
	close(m.done)
	return nil
}

// cleanup periodically removes expired items.
func (m *MemoryProvider) cleanup() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.done:
			return
		case <-ticker.C:
			m.mu.Lock()
			now := time.Now()
			for key, item := range m.items {
				if !item.expiresAt.IsZero() && now.After(item.expiresAt) {
					delete(m.items, key)
				}
			}
			m.mu.Unlock()
		}
	}
}

// Compile-time interface check.
var _ Provider = (*MemoryProvider)(nil)
