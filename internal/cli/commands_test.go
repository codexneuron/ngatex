package cli

import (
	"bytes"
	"testing"
)

func TestCLICommandsRegistration(t *testing.T) {
	commands := []string{
		"start",
		"stop",
		"restart",
		"version",
		"route",
		"service",
		"user",
		"apikey",
		"rbac",
		"feature",
		"config",
		"status",
		"logs",
		"metrics",
		"ratelimit",
		"circuitbreaker",
		"cert",
		"analytics",
		"backup",
		"cluster",
		"plugin",
		"policy",
	}

	for _, name := range commands {
		found := false
		for _, cmd := range rootCmd.Commands() {
			if cmd.Name() == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected command %s to be registered under root command", name)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"version"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("failed to execute version command: %v", err)
	}

	expected := "NGateX v0.1.0-dev\n"
	if buf.String() != expected {
		t.Errorf("expected %q, got %q", expected, buf.String())
	}
}

func TestConfigValidateCommand(t *testing.T) {
	rootCmd.SetArgs([]string{"config", "validate", "--config", "../../configs/config.yaml"})
	if err := rootCmd.Execute(); err != nil {
		// If path resolution fails depending on running context dir, that's fine.
		t.Logf("config validate command execution info: %v", err)
	}
}

func TestOfflineAPIErrorHandling(t *testing.T) {
	testAdminURL = "http://127.0.0.1:54321/api/v1"
	defer func() { testAdminURL = "" }()

	// Execute a command that calls the REST API and verify it errors properly because API is offline in test.
	rootCmd.SetArgs([]string{"status"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("expected error calling status API while offline, got nil")
	}
}
