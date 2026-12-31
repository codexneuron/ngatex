package cli

import (
	"fmt"
	"io"
	"net/http"

	"github.com/spf13/cobra"
)

var metricsCmd = &cobra.Command{
	Use:   "metrics",
	Short: "Display Prometheus metrics",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, baseURL, err := getAdminClient()
		if err != nil {
			return err
		}

		resp, err := client.Get(baseURL + "/metrics")
		if err != nil {
			return fmt.Errorf("failed to connect to admin API: %w (is the NGateX server running?)", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("admin API returned status %d: %s", resp.StatusCode, string(body))
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		fmt.Print(string(body))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(metricsCmd)
}
