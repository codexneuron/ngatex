package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage workspace projects",
}

type ProjectRecord struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all projects",
	RunE: func(cmd *cobra.Command, args []string) error {
		var list []ProjectRecord
		if err := apiGet("/projects", &list); err != nil {
			return err
		}
		printJSON(list)
		return nil
	},
}

var projectAddCmd = &cobra.Command{
	Use:   "add [id] [name]",
	Short: "Create a new project workspace",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		name := args[1]
		desc, _ := cmd.Flags().GetString("description")

		payload := ProjectRecord{
			ID:          id,
			Name:        name,
			Description: desc,
		}

		var result ProjectRecord
		if err := apiPost("/projects", payload, &result); err != nil {
			return err
		}
		fmt.Printf("Successfully created project workspace %s (%s)\n", result.Name, result.ID)
		printJSON(result)
		return nil
	},
}

var projectDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a project workspace",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		if err := apiDelete(fmt.Sprintf("/projects/%s", id)); err != nil {
			return err
		}
		fmt.Printf("Successfully deleted project workspace %s\n", id)
		return nil
	},
}

func init() {
	projectAddCmd.Flags().String("description", "", "Project workspace description")
	projectCmd.AddCommand(projectListCmd, projectAddCmd, projectDeleteCmd)
	rootCmd.AddCommand(projectCmd)
}
