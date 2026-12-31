package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/internal/storage"
)

var routeCmd = &cobra.Command{
	Use:   "route",
	Short: "Manage gateway routes",
}

var routeListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all routes",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		apiPath := "/routes"
		if projectID != "" {
			apiPath += "?project_id=" + projectID
		}
		var routes []storage.RouteRecord
		if err := apiGet(apiPath, &routes); err != nil {
			return err
		}
		printJSON(routes)
		return nil
	},
}

var routeAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new route",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("id")
		path, _ := cmd.Flags().GetString("path")
		methods, _ := cmd.Flags().GetString("methods")
		upstream, _ := cmd.Flags().GetString("upstream")
		stripPrefix, _ := cmd.Flags().GetBool("strip-prefix")
		timeoutMs, _ := cmd.Flags().GetInt("timeout-ms")
		manageRedirects, _ := cmd.Flags().GetBool("manage-redirects")
		projectID, _ := cmd.Flags().GetString("project")

		if path == "" || upstream == "" {
			return fmt.Errorf("both --path and --upstream are required")
		}

		route := &storage.RouteRecord{
			ID:              id,
			ProjectID:       projectID,
			Path:            path,
			Methods:         methods,
			Upstream:        upstream,
			StripPrefix:     stripPrefix,
			TimeoutMs:       timeoutMs,
			ManageRedirects: manageRedirects,
		}

		var result storage.RouteRecord
		if err := apiPost("/routes", route, &result); err != nil {
			return err
		}

		fmt.Println("Route added successfully:")
		printJSON(result)
		return nil
	},
}

var routeUpdateCmd = &cobra.Command{
	Use:   "update [id]",
	Short: "Update an existing route",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		path, _ := cmd.Flags().GetString("path")
		methods, _ := cmd.Flags().GetString("methods")
		upstream, _ := cmd.Flags().GetString("upstream")
		stripPrefix, _ := cmd.Flags().GetBool("strip-prefix")
		timeoutMs, _ := cmd.Flags().GetInt("timeout-ms")

		// First, get the current route to preserve unchanged fields.
		var current storage.RouteRecord
		if err := apiGet("/routes/"+id, &current); err != nil {
			return err
		}

		if cmd.Flags().Changed("path") {
			current.Path = path
		}
		if cmd.Flags().Changed("methods") {
			current.Methods = methods
		}
		if cmd.Flags().Changed("upstream") {
			current.Upstream = upstream
		}
		if cmd.Flags().Changed("strip-prefix") {
			current.StripPrefix = stripPrefix
		}
		if cmd.Flags().Changed("timeout-ms") {
			current.TimeoutMs = timeoutMs
		}
		if cmd.Flags().Changed("manage-redirects") {
			manageRedirects, _ := cmd.Flags().GetBool("manage-redirects")
			current.ManageRedirects = manageRedirects
		}

		var result storage.RouteRecord
		if err := apiPut("/routes/"+id, &current, &result); err != nil {
			return err
		}

		fmt.Println("Route updated successfully:")
		printJSON(result)
		return nil
	},
}

var routeDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a route",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		if err := apiDelete("/routes/" + id); err != nil {
			return err
		}
		fmt.Printf("Route %s deleted successfully.\n", id)
		return nil
	},
}

func init() {
	routeCmd.PersistentFlags().String("project", "", "Project Workspace ID")
	routeAddCmd.Flags().String("id", "", "Route ID (optional)")
	routeAddCmd.Flags().String("path", "", "Route request path pattern (e.g. /api/v1/*)")
	routeAddCmd.Flags().String("methods", "", "HTTP methods allowed, comma-separated (e.g. GET,POST)")
	routeAddCmd.Flags().String("upstream", "", "Upstream target URL")
	routeAddCmd.Flags().Bool("strip-prefix", false, "Strip the matched path prefix before proxying")
	routeAddCmd.Flags().Int("timeout-ms", 0, "Route-specific request timeout in milliseconds")
	routeAddCmd.Flags().Bool("manage-redirects", false, "Rewrite absolute redirect URLs from upstream to match gateway host/proto")

	routeUpdateCmd.Flags().String("path", "", "Route request path pattern (e.g. /api/v1/*)")
	routeUpdateCmd.Flags().String("methods", "", "HTTP methods allowed, comma-separated (e.g. GET,POST)")
	routeUpdateCmd.Flags().String("upstream", "", "Upstream target URL")
	routeUpdateCmd.Flags().Bool("strip-prefix", false, "Strip the matched path prefix before proxying")
	routeUpdateCmd.Flags().Int("timeout-ms", 0, "Route-specific request timeout in milliseconds")
	routeUpdateCmd.Flags().Bool("manage-redirects", false, "Rewrite absolute redirect URLs from upstream to match gateway host/proto")

	routeCmd.AddCommand(routeListCmd, routeAddCmd, routeUpdateCmd, routeDeleteCmd)
	rootCmd.AddCommand(routeCmd)
}
