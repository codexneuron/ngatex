package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/internal/storage"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage users",
}

var userListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all users",
	RunE: func(cmd *cobra.Command, args []string) error {
		var users []storage.UserRecord
		if err := apiGet("/users", &users); err != nil {
			return err
		}
		printJSON(users)
		return nil
	},
}

var userAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a user",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("id")
		username, _ := cmd.Flags().GetString("username")
		password, _ := cmd.Flags().GetString("password")
		role, _ := cmd.Flags().GetString("role")

		if username == "" {
			return fmt.Errorf("--username is required")
		}

		user := &storage.UserRecord{
			ID:           id,
			Username:     username,
			PasswordHash: password, // For now, passing cleartext/hash from client as-is.
			Role:         role,
		}

		var result storage.UserRecord
		if err := apiPost("/users", user, &result); err != nil {
			return err
		}

		fmt.Println("User added successfully:")
		printJSON(result)
		return nil
	},
}

var userUpdateCmd = &cobra.Command{
	Use:   "update [id]",
	Short: "Update a user",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		username, _ := cmd.Flags().GetString("username")
		password, _ := cmd.Flags().GetString("password")
		role, _ := cmd.Flags().GetString("role")

		var current storage.UserRecord
		if err := apiGet("/users/"+id, &current); err != nil {
			return err
		}

		if cmd.Flags().Changed("username") {
			current.Username = username
		}
		if cmd.Flags().Changed("password") {
			current.PasswordHash = password
		}
		if cmd.Flags().Changed("role") {
			current.Role = role
		}

		var result storage.UserRecord
		if err := apiPut("/users/"+id, &current, &result); err != nil {
			return err
		}

		fmt.Println("User updated successfully:")
		printJSON(result)
		return nil
	},
}

var userDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a user",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		if err := apiDelete("/users/" + id); err != nil {
			return err
		}
		fmt.Printf("User %s deleted successfully.\n", id)
		return nil
	},
}

func init() {
	userAddCmd.Flags().String("id", "", "User ID (optional)")
	userAddCmd.Flags().String("username", "", "Username (required)")
	userAddCmd.Flags().String("password", "", "User password or hash")
	userAddCmd.Flags().String("role", "Viewer", "User role (SuperAdmin | Admin | Viewer)")

	userUpdateCmd.Flags().String("username", "", "Username")
	userUpdateCmd.Flags().String("password", "", "User password or hash")
	userUpdateCmd.Flags().String("role", "", "User role")

	userCmd.AddCommand(userListCmd, userAddCmd, userUpdateCmd, userDeleteCmd)
	rootCmd.AddCommand(userCmd)
}
