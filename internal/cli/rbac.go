package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/internal/storage"
)

var rbacCmd = &cobra.Command{
	Use:   "rbac",
	Short: "Manage RBAC roles and assignments",
}

var rbacRoleCmd = &cobra.Command{
	Use:   "role",
	Short: "Manage roles",
}

var rbacRoleListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all roles",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Output the predefined three-tier roles.
		roles := []map[string]interface{}{
			{
				"role":        "SuperAdmin",
				"description": "Full access to all resources and operations.",
				"permissions": []string{"read", "write", "delete", "admin"},
			},
			{
				"role":        "Admin",
				"description": "Can manage routes, services, features, and users.",
				"permissions": []string{"read", "write", "delete"},
			},
			{
				"role":        "Viewer",
				"description": "Read-only access to all resources.",
				"permissions": []string{"read"},
			},
		}
		printJSON(roles)
		return nil
	},
}

var rbacRoleAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a role (Unsupported in standard 3-tier model)",
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("custom roles are not supported in the standard three-tier RBAC engine (predefined roles: SuperAdmin, Admin, Viewer)")
	},
}

var rbacRoleAssignCmd = &cobra.Command{
	Use:   "assign [user_id] [role]",
	Short: "Assign a role to a user",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		userID := args[0]
		role := args[1]

		if role != "SuperAdmin" && role != "Admin" && role != "Viewer" {
			return fmt.Errorf("invalid role %q. Allowed: SuperAdmin, Admin, Viewer", role)
		}

		// Retrieve current user record.
		var current storage.UserRecord
		if err := apiGet("/users/"+userID, &current); err != nil {
			return err
		}

		current.Role = role

		var result storage.UserRecord
		if err := apiPut("/users/"+userID, &current, &result); err != nil {
			return err
		}

		fmt.Printf("Role %s successfully assigned to user %s.\n", role, userID)
		printJSON(result)
		return nil
	},
}

var rbacRoleRevokeCmd = &cobra.Command{
	Use:   "revoke [user_id]",
	Short: "Revoke a role from a user (resets to Viewer)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		userID := args[0]

		var current storage.UserRecord
		if err := apiGet("/users/"+userID, &current); err != nil {
			return err
		}

		current.Role = "Viewer"

		var result storage.UserRecord
		if err := apiPut("/users/"+userID, &current, &result); err != nil {
			return err
		}

		fmt.Printf("Role revoked from user %s (reset to Viewer).\n", userID)
		printJSON(result)
		return nil
	},
}

func init() {
	rbacRoleCmd.AddCommand(rbacRoleListCmd, rbacRoleAddCmd, rbacRoleAssignCmd, rbacRoleRevokeCmd)
	rbacCmd.AddCommand(rbacRoleCmd)
	rootCmd.AddCommand(rbacCmd)
}
