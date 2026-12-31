package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var pluginCmd = &cobra.Command{
	Use:   "plugin",
	Short: "Manage plugins",
}

var pluginListCmd = &cobra.Command{
	Use:   "list",
	Short: "List installed plugins",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Output static stub plugins.
		plugins := []map[string]interface{}{
			{
				"name":        "prometheus_metrics",
				"version":     "0.1.0",
				"description": "Exposes gateway and request metrics on /api/metrics",
				"enabled":     true,
			},
		}
		printJSON(plugins)
		return nil
	},
}

var pluginInstallCmd = &cobra.Command{
	Use:   "install [name]",
	Short: "Install a plugin",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("plugin installation is currently deferred to NGateX v0.2")
	},
}

var pluginEnableCmd = &cobra.Command{
	Use:   "enable [name]",
	Short: "Enable a plugin",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("plugin %s is already enabled or managed via feature toggles", args[0])
	},
}

var pluginDisableCmd = &cobra.Command{
	Use:   "disable [name]",
	Short: "Disable a plugin",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("built-in plugins cannot be disabled")
	},
}

func init() {
	pluginCmd.AddCommand(pluginListCmd, pluginInstallCmd, pluginEnableCmd, pluginDisableCmd)
	rootCmd.AddCommand(pluginCmd)
}
