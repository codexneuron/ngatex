package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is the NGateX build version, overridable at build time via -ldflags.
var Version = "v0.1.0-dev"

// versionInfoCmd is registered separately from the lifecycle versionCmd
// to avoid collision — the lifecycle version is already registered in start.go.
// This file exists as a placeholder for extended version info if needed.

var versionInfoCmd = &cobra.Command{
	Use:    "ver",
	Hidden: true,
	Short:  "Print detailed version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("NGateX %s\n", Version)
		fmt.Println("Go: 1.24+")
		fmt.Println("OS: cross-platform")
	},
}

func init() {
	rootCmd.AddCommand(versionInfoCmd)
}
