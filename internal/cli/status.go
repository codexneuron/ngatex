package cli

import (
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show NGateX gateway status",
	RunE: func(cmd *cobra.Command, args []string) error {
		var status map[string]interface{}
		if err := apiGet("/status", &status); err != nil {
			return err
		}
		printJSON(status)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
