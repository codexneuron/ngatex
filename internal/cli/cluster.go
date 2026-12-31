package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var clusterCmd = &cobra.Command{
	Use:   "cluster",
	Short: "Manage cluster nodes",
}

var clusterStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show cluster status",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("NGateX is currently running in single-node self-hosted mode.")
		return nil
	},
}

var clusterJoinCmd = &cobra.Command{
	Use:   "join [address]",
	Short: "Join a cluster",
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("clustering feature is currently deferred to NGateX v0.2. Run in single-node mode")
	},
}

var clusterLeaveCmd = &cobra.Command{
	Use:   "leave",
	Short: "Leave the cluster",
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("clustering is not enabled")
	},
}

var clusterNodesCmd = &cobra.Command{
	Use:   "nodes",
	Short: "List cluster nodes",
	RunE: func(cmd *cobra.Command, args []string) error {
		nodes := []map[string]interface{}{
			{
				"node_id": "local-node-1",
				"address": "127.0.0.1",
				"status":  "active",
				"role":    "leader",
			},
		}
		printJSON(nodes)
		return nil
	},
}

func init() {
	clusterCmd.AddCommand(clusterStatusCmd, clusterJoinCmd, clusterLeaveCmd, clusterNodesCmd)
	rootCmd.AddCommand(clusterCmd)
}
