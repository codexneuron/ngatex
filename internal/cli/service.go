package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/internal/storage"
)

var serviceCmd = &cobra.Command{
	Use:   "service",
	Short: "Manage upstream services",
}

var serviceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all services",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		apiPath := "/services"
		if projectID != "" {
			apiPath += "?project_id=" + projectID
		}
		var services []storage.ServiceRecord
		if err := apiGet(apiPath, &services); err != nil {
			return err
		}
		printJSON(services)
		return nil
	},
}

var serviceAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new service",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("id")
		name, _ := cmd.Flags().GetString("name")
		endpoints, _ := cmd.Flags().GetString("endpoints")
		loadBalancer, _ := cmd.Flags().GetString("load-balancer")
		projectID, _ := cmd.Flags().GetString("project")

		if name == "" {
			return fmt.Errorf("--name is required")
		}

		svc := &storage.ServiceRecord{
			ID:           id,
			ProjectID:    projectID,
			Name:         name,
			Endpoints:    endpoints,
			LoadBalancer: loadBalancer,
		}

		var result storage.ServiceRecord
		if err := apiPost("/services", svc, &result); err != nil {
			return err
		}

		fmt.Println("Service added successfully:")
		printJSON(result)
		return nil
	},
}

var serviceUpdateCmd = &cobra.Command{
	Use:   "update [id]",
	Short: "Update a service",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		name, _ := cmd.Flags().GetString("name")
		endpoints, _ := cmd.Flags().GetString("endpoints")
		loadBalancer, _ := cmd.Flags().GetString("load-balancer")

		var current storage.ServiceRecord
		if err := apiGet("/services/"+id, &current); err != nil {
			return err
		}

		if cmd.Flags().Changed("name") {
			current.Name = name
		}
		if cmd.Flags().Changed("endpoints") {
			current.Endpoints = endpoints
		}
		if cmd.Flags().Changed("load-balancer") {
			current.LoadBalancer = loadBalancer
		}

		var result storage.ServiceRecord
		if err := apiPut("/services/"+id, &current, &result); err != nil {
			return err
		}

		fmt.Println("Service updated successfully:")
		printJSON(result)
		return nil
	},
}

var serviceDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a service",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		if err := apiDelete("/services/" + id); err != nil {
			return err
		}
		fmt.Printf("Service %s deleted successfully.\n", id)
		return nil
	},
}

func init() {
	serviceCmd.PersistentFlags().String("project", "", "Project Workspace ID")
	serviceAddCmd.Flags().String("id", "", "Service ID (optional)")
	serviceAddCmd.Flags().String("name", "", "Service name (required)")
	serviceAddCmd.Flags().String("endpoints", "[]", "JSON string representing endpoints array (e.g. '[{\"address\":\"127.0.0.1\",\"port\":9000,\"healthy\":true}]')")
	serviceAddCmd.Flags().String("load-balancer", "round_robin", "Load balancer algorithm (round_robin | least_connections | random)")

	serviceUpdateCmd.Flags().String("name", "", "Service name")
	serviceUpdateCmd.Flags().String("endpoints", "", "JSON string representing endpoints array")
	serviceUpdateCmd.Flags().String("load-balancer", "", "Load balancer algorithm")

	serviceCmd.AddCommand(serviceListCmd, serviceAddCmd, serviceUpdateCmd, serviceDeleteCmd)
	rootCmd.AddCommand(serviceCmd)
}
