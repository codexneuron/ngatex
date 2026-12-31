package cli

import (
	"testing"
)

func TestRootCommand(t *testing.T) {
	// Verify the root command is properly initialized.
	if rootCmd.Use != "ngatex" {
		t.Errorf("expected root command Use to be 'ngatex', got %q", rootCmd.Use)
	}
	if rootCmd.Short == "" {
		t.Error("expected root command to have a short description")
	}
}
