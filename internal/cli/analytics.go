package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var analyticsCmd = &cobra.Command{
	Use:   "analytics",
	Short: "View traffic analytics summary",
	RunE: func(cmd *cobra.Command, args []string) error {
		var status map[string]interface{}
		if err := apiGet("/status", &status); err != nil {
			return err
		}
		fmt.Println("NGateX Gateway Analytics Summary:")
		printJSON(status)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(analyticsCmd)
}
