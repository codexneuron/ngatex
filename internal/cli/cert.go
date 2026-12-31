package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var certCmd = &cobra.Command{
	Use:   "cert",
	Short: "Manage TLS certificates",
}

var certListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured certificates",
	RunE: func(cmd *cobra.Command, args []string) error {
		var cfg map[string]interface{}
		if err := apiGet("/config", &cfg); err != nil {
			return err
		}
		if tls, ok := cfg["tls"].(map[string]interface{}); ok {
			printJSON(tls)
		} else {
			fmt.Println("No TLS configuration found in config.")
		}
		return nil
	},
}

var certAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a certificate config guidance",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("To add certificates, configure 'tls.cert_file' and 'tls.key_file' in config.yaml, or set 'tls.auto_cert' to true for Let's Encrypt.")
		return nil
	},
}

var certRenewCmd = &cobra.Command{
	Use:   "renew",
	Short: "Renew Let's Encrypt certificates",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Automatic certificate renewal is handled automatically when 'tls.auto_cert' is enabled.")
		return nil
	},
}

var certDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Disable TLS certificate options",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("To remove certificates, edit configs/config.yaml to clear 'tls.cert_file' and 'tls.key_file'.")
		return nil
	},
}

func init() {
	certCmd.AddCommand(certListCmd, certAddCmd, certRenewCmd, certDeleteCmd)
	rootCmd.AddCommand(certCmd)
}
