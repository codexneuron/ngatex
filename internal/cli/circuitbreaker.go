package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var circuitbreakerCmd = &cobra.Command{
	Use:   "circuitbreaker",
	Short: "Manage circuit breakers",
}

var circuitbreakerListCmd = &cobra.Command{
	Use:   "list",
	Short: "Show circuit breaker feature status",
	RunE: func(cmd *cobra.Command, args []string) error {
		var feats []map[string]interface{}
		if err := apiGet("/features", &feats); err != nil {
			return err
		}
		for _, f := range feats {
			if f["name"] == "circuit_breaker" {
				printJSON(f)
				return nil
			}
		}
		fmt.Println("Circuit breaker feature status: disabled (not found in registry)")
		return nil
	},
}

var circuitbreakerSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Configure circuit breaker settings",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Please configure circuit breaker parameters (threshold, timeout) in config.yaml under features.circuit_breaker. Use 'ngatex feature enable circuit_breaker' to toggle at runtime.")
		return nil
	},
}

var circuitbreakerDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Disable circuit breaker",
	RunE: func(cmd *cobra.Command, args []string) error {
		var resp map[string]string
		if err := apiPut("/features/circuit_breaker/disable", nil, &resp); err != nil {
			return err
		}
		printJSON(resp)
		return nil
	},
}

func init() {
	circuitbreakerCmd.AddCommand(circuitbreakerListCmd, circuitbreakerSetCmd, circuitbreakerDeleteCmd)
	rootCmd.AddCommand(circuitbreakerCmd)
}
