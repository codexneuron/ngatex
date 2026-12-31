package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var ratelimitCmd = &cobra.Command{
	Use:   "ratelimit",
	Short: "Manage rate limits",
}

var ratelimitListCmd = &cobra.Command{
	Use:   "list",
	Short: "Show rate limit feature status",
	RunE: func(cmd *cobra.Command, args []string) error {
		var feats []map[string]interface{}
		if err := apiGet("/features", &feats); err != nil {
			return err
		}
		for _, f := range feats {
			if f["name"] == "rate_limit" {
				printJSON(f)
				return nil
			}
		}
		fmt.Println("Rate limiting feature status: disabled (not found in registry)")
		return nil
	},
}

var ratelimitSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Configure rate limiting settings",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Please configure rate limiting parameters (rps, burst) in config.yaml under features.rate_limit. Use 'ngatex feature enable rate_limit' to toggle at runtime.")
		return nil
	},
}

var ratelimitDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Disable rate limiting",
	RunE: func(cmd *cobra.Command, args []string) error {
		var resp map[string]string
		if err := apiPut("/features/rate_limit/disable", nil, &resp); err != nil {
			return err
		}
		printJSON(resp)
		return nil
	},
}

func init() {
	ratelimitCmd.AddCommand(ratelimitListCmd, ratelimitSetCmd, ratelimitDeleteCmd)
	rootCmd.AddCommand(ratelimitCmd)
}
