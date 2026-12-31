package monitoring

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/saim-sahabir/ngatex/internal/storage"
)

func TestAuditLogger(t *testing.T) {
	ctx := context.Background()

	// Set up in-memory SQLite storage for testing.
	store := storage.NewSQLiteProvider()
	if err := store.Init(ctx, storage.Config{DSN: ":memory:"}); err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	auditLog := NewAuditLogger(store, logger)

	// Log an event.
	auditLog.Log(ctx, "admin", "route.create", "route:r1", `{"path":"/api"}`, "127.0.0.1")

	// Verify it was stored.
	entries, err := store.ListAuditLogs(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(entries))
	}
	if entries[0].Action != "route.create" {
		t.Errorf("expected action route.create, got %s", entries[0].Action)
	}
	if entries[0].Actor != "admin" {
		t.Errorf("expected actor admin, got %s", entries[0].Actor)
	}
	if entries[0].IP != "127.0.0.1" {
		t.Errorf("expected IP 127.0.0.1, got %s", entries[0].IP)
	}
}
