package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var featureCmd = &cobra.Command{
	Use:   "feature",
	Short: "Manage gateway feature nodes",
}

var featureListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all features",
	RunE: func(cmd *cobra.Command, args []string) error {
		var feats []map[string]interface{}
		if err := apiGet("/features", &feats); err != nil {
			return err
		}
		printJSON(feats)
		return nil
	},
}

var featureEnableCmd = &cobra.Command{
	Use:   "enable [name]",
	Short: "Enable a feature",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		var resp map[string]string
		if err := apiPut(fmt.Sprintf("/features/%s/enable", name), nil, &resp); err != nil {
			return err
		}
		printJSON(resp)
		return nil
	},
}

var featureDisableCmd = &cobra.Command{
	Use:   "disable [name]",
	Short: "Disable a feature",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		var resp map[string]string
		if err := apiPut(fmt.Sprintf("/features/%s/disable", name), nil, &resp); err != nil {
			return err
		}
		printJSON(resp)
		return nil
	},
}

var featureGetCmd = &cobra.Command{
	Use:   "get [name]",
	Short: "Get feature status",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		var feats []map[string]interface{}
		if err := apiGet("/features", &feats); err != nil {
			return err
		}
		for _, f := range feats {
			if f["name"] == name {
				printJSON(f)
				return nil
			}
		}
		return fmt.Errorf("feature %s not found", name)
	},
}

var featureSetCmd = &cobra.Command{
	Use:   "set [name] [key=value...]",
	Short: "Configure feature properties (stub)",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Custom ad-hoc property changes on runtime feature nodes are not fully persisted,
		// config file edits are preferred. Let's suggest that.
		return fmt.Errorf("runtime feature property changes should be configured in config.yaml. Use feature enable/disable for simple toggles")
	},
}

var featureStatusCmd = &cobra.Command{
	Use:   "status [name]",
	Short: "Show feature status",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return featureGetCmd.RunE(cmd, args)
	},
}

func init() {
	featureSetCmd.Flags().Bool("runtime", false, "Apply as live runtime override (same precedence as Management UI)")
	featureCmd.AddCommand(featureListCmd, featureEnableCmd, featureDisableCmd, featureGetCmd, featureSetCmd, featureStatusCmd)
	rootCmd.AddCommand(featureCmd)
}
