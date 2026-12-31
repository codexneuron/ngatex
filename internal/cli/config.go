package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage gateway configuration",
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show the active configuration from the running server",
	RunE: func(cmd *cobra.Command, args []string) error {
		var cfg interface{}
		if err := apiGet("/config", &cfg); err != nil {
			return err
		}
		printJSON(cfg)
		return nil
	},
}

var configValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate the local configuration file",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfgPath, _ := rootCmd.Flags().GetString("config")
		if cfgPath == "" {
			cfgPath = "config.yaml"
		}

		_, err := config.NewManager(cfgPath)
		if err != nil {
			return fmt.Errorf("configuration file is invalid: %w", err)
		}

		fmt.Printf("Configuration file %s is valid.\n", cfgPath)
		return nil
	},
}

var configReloadCmd = &cobra.Command{
	Use:   "reload",
	Short: "Notify about configuration reload mechanism",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("NGateX implements automatic hot-reloading. Simply update your config.yaml and the gateway will reload it automatically via file watch.")
		return nil
	},
}

func init() {
	configCmd.AddCommand(configShowCmd, configValidateCmd, configReloadCmd)
	rootCmd.AddCommand(configCmd)
}
