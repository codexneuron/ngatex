package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryCacheSetGet(t *testing.T) {
	p, err := NewMemoryProvider()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	ctx := context.Background()

	// Set a value.
	if err := p.Set(ctx, "key1", []byte("value1"), 5*time.Minute); err != nil {
		t.Fatal(err)
	}

	// Get it back.
	val, found, err := p.Get(ctx, "key1")
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Error("expected key to be found")
	}
	if string(val) != "value1" {
		t.Errorf("expected value1, got %s", string(val))
	}
}

func TestMemoryCacheMiss(t *testing.T) {
	p, _ := NewMemoryProvider()
	defer p.Close()

	val, found, err := p.Get(context.Background(), "nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	if found {
		t.Error("expected miss for nonexistent key")
	}
	if val != nil {
		t.Errorf("expected nil value on miss, got %v", val)
	}
}

func TestMemoryCacheDelete(t *testing.T) {
	p, _ := NewMemoryProvider()
	defer p.Close()

	ctx := context.Background()
	p.Set(ctx, "key1", []byte("value1"), 0)

	if err := p.Delete(ctx, "key1"); err != nil {
		t.Fatal(err)
	}

	_, found, _ := p.Get(ctx, "key1")
	if found {
		t.Error("expected key to be deleted")
	}
}

func TestMemoryCacheTTLExpiration(t *testing.T) {
	p, _ := NewMemoryProvider()
	defer p.Close()

	ctx := context.Background()

	// Set with very short TTL.
	p.Set(ctx, "expiring", []byte("soon"), 50*time.Millisecond)

	// Should be found immediately.
	_, found, _ := p.Get(ctx, "expiring")
	if !found {
		t.Error("expected key to be found before expiry")
	}

	// Wait for expiry.
	time.Sleep(100 * time.Millisecond)

	_, found, _ = p.Get(ctx, "expiring")
	if found {
		t.Error("expected key to be expired")
	}
}

func TestMemoryCacheNoTTL(t *testing.T) {
	p, _ := NewMemoryProvider()
	defer p.Close()

	ctx := context.Background()

	// TTL=0 means no expiration.
	p.Set(ctx, "permanent", []byte("forever"), 0)

	val, found, _ := p.Get(ctx, "permanent")
	if !found || string(val) != "forever" {
		t.Error("expected permanent key to persist")
	}
}

func TestMemoryCacheOverwrite(t *testing.T) {
	p, _ := NewMemoryProvider()
	defer p.Close()

	ctx := context.Background()
	p.Set(ctx, "key", []byte("v1"), 0)
	p.Set(ctx, "key", []byte("v2"), 0)

	val, found, _ := p.Get(ctx, "key")
	if !found || string(val) != "v2" {
		t.Errorf("expected overwritten value v2, got %s", string(val))
	}
}

func TestCacheFactory(t *testing.T) {
	p, err := NewProvider("memory", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p == nil {
		t.Error("expected non-nil provider")
	}
	p.Close()

	_, err = NewProvider("unknown", "")
	if err == nil {
		t.Error("expected error for unknown driver")
	}
}
