// Package cli implements the ngatex CLI using cobra.
// It provides the root command and all subcommands for managing the gateway.
package cli

import (
	"github.com/spf13/cobra"
)

// rootCmd is the base command for the ngatex CLI.
var rootCmd = &cobra.Command{
	Use:   "ngatex",
	Short: "NGateX — Production-grade API Gateway",
	Long: `NGateX is a lightweight, high-performance, self-hosted API Gateway.

Run 'ngatex start' to launch the gateway server, or use subcommands
to manage routes, services, certificates, and more.`,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringP("config", "c", "config.yaml", "Path to configuration file")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose output")
}
