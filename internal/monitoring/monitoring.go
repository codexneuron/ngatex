// Package monitoring provides Prometheus metrics, OpenTelemetry tracing,
// and audit logging for the gateway.
package monitoring

import (
	"context"
	"log/slog"
	"time"

	"github.com/saim-sahabir/ngatex/internal/storage"
)

// AuditLogger records audit events to the storage provider.
type AuditLogger struct {
	store  storage.Provider
	logger *slog.Logger
}

// NewAuditLogger creates a new audit logger backed by the given storage provider.
func NewAuditLogger(store storage.Provider, logger *slog.Logger) *AuditLogger {
	return &AuditLogger{
		store:  store,
		logger: logger,
	}
}

// Log records an audit event.
func (a *AuditLogger) Log(ctx context.Context, actor, action, resource, detail, ip string) {
	entry := &storage.AuditLogEntry{
		ID:        generateID(),
		Timestamp: time.Now().UTC(),
		Actor:     actor,
		Action:    action,
		Resource:  resource,
		Detail:    detail,
		IP:        ip,
	}

	if err := a.store.InsertAuditLog(ctx, entry); err != nil {
		a.logger.Error("audit log write failed",
			"error", err,
			"actor", actor,
			"action", action,
		)
		return
	}

	a.logger.Info("audit",
		"actor", actor,
		"action", action,
		"resource", resource,
		"ip", ip,
	)
}

// generateID creates a simple unique ID for audit entries.
func generateID() string {
	return time.Now().UTC().Format("20060102150405.000000000")
}
