package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/internal/storage"
)

var apikeyCmd = &cobra.Command{
	Use:   "apikey",
	Short: "Manage API keys",
}

var apikeyListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all API keys",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		apiPath := "/apikeys"
		if projectID != "" {
			apiPath += "?project_id=" + projectID
		}
		var keys []storage.APIKeyRecord
		if err := apiGet(apiPath, &keys); err != nil {
			return err
		}
		printJSON(keys)
		return nil
	},
}

var apikeyCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new API key",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("id")
		keyVal, _ := cmd.Flags().GetString("key")
		name, _ := cmd.Flags().GetString("name")
		userID, _ := cmd.Flags().GetString("user-id")
		projectID, _ := cmd.Flags().GetString("project")

		if keyVal == "" || name == "" {
			return fmt.Errorf("both --key and --name are required")
		}

		keyRecord := &storage.APIKeyRecord{
			ID:        id,
			ProjectID: projectID,
			Key:       keyVal,
			Name:      name,
			UserID:    userID,
		}

		var result storage.APIKeyRecord
		if err := apiPost("/apikeys", keyRecord, &result); err != nil {
			return err
		}

		fmt.Println("API key created successfully:")
		printJSON(result)
		return nil
	},
}

var apikeyRevokeCmd = &cobra.Command{
	Use:   "revoke [id]",
	Short: "Revoke an API key",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		if err := apiDelete("/apikeys/" + id); err != nil {
			return err
		}
		fmt.Printf("API key %s revoked successfully.\n", id)
		return nil
	},
}

func init() {
	apikeyCmd.PersistentFlags().String("project", "", "Project Workspace ID")
	apikeyCreateCmd.Flags().String("id", "", "API Key Record ID (optional)")
	apikeyCreateCmd.Flags().String("key", "", "Actual API Key value (required)")
	apikeyCreateCmd.Flags().String("name", "", "Name/Description of the key (required)")
	apikeyCreateCmd.Flags().String("user-id", "", "Associated User ID")

	apikeyCmd.AddCommand(apikeyListCmd, apikeyCreateCmd, apikeyRevokeCmd)
	rootCmd.AddCommand(apikeyCmd)
}
