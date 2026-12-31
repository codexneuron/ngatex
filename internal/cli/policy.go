package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var policyCmd = &cobra.Command{
	Use:   "policy",
	Short: "Manage security policies",
}

var policyListCmd = &cobra.Command{
	Use:   "list",
	Short: "List active security policies on features",
	RunE: func(cmd *cobra.Command, args []string) error {
		var feats []map[string]interface{}
		if err := apiGet("/features", &feats); err != nil {
			return err
		}
		var cfg map[string]interface{}
		if err := apiGet("/config", &cfg); err != nil {
			return err
		}

		policies := make(map[string]interface{})
		for _, f := range feats {
			if f["name"] == "cors" || f["name"] == "rate_limit" {
				policies[f["name"].(string)] = f["enabled"]
			}
		}
		if tls, ok := cfg["tls"].(map[string]interface{}); ok {
			policies["tls"] = tls["enabled"]
		} else {
			policies["tls"] = false
		}

		fmt.Println("Active Security Policies:")
		printJSON(policies)
		return nil
	},
}

var policySetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set a security policy parameter",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Security policies are managed via configs/config.yaml under individual sections (tls, features.cors, features.rate_limit).")
		return nil
	},
}

var policyDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Disable a security policy parameter",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Please update config.yaml to disable individual policy modules.")
		return nil
	},
}

func init() {
	policyCmd.AddCommand(policyListCmd, policySetCmd, policyDeleteCmd)
	rootCmd.AddCommand(policyCmd)
}
