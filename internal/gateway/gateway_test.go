package gateway

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/saim-sahabir/ngatex/internal/config"
)

func TestNewGateway(t *testing.T) {
	// Create a temp config file.
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	yamlContent := `
server:
  port: 8080
routes:
  - id: "test"
    path: "/api/*"
    upstream: "http://localhost:3000"
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	cfgMgr, err := config.NewManager(cfgPath)
	if err != nil {
		t.Fatalf("config manager: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	gw := New(cfgMgr, logger)
	if gw == nil {
		t.Fatal("expected non-nil Gateway")
	}
	if gw.configMgr == nil {
		t.Error("expected config manager to be set")
	}
	if gw.table == nil {
		t.Error("expected route table to be set")
	}
}
