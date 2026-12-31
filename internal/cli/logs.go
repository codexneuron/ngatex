package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/internal/storage"
)

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "View and search gateway audit logs",
	RunE: func(cmd *cobra.Command, args []string) error {
		var auditLogs []storage.AuditLogEntry
		if err := apiGet("/audit", &auditLogs); err != nil {
			return err
		}
		printJSON(auditLogs)
		return nil
	},
}

var logsTailCmd = &cobra.Command{
	Use:   "tail",
	Short: "Tail live gateway audit logs",
	RunE: func(cmd *cobra.Command, args []string) error {
		follow, _ := cmd.Flags().GetBool("follow")
		limit, _ := cmd.Flags().GetInt("limit")
		if limit <= 0 {
			limit = 20
		}

		path := fmt.Sprintf("/audit?limit=%d", limit)
		var auditLogs []storage.AuditLogEntry
		if err := apiGet(path, &auditLogs); err != nil {
			return err
		}

		// Print initial logs in chronological order
		for i := len(auditLogs) - 1; i >= 0; i-- {
			printAuditLog(auditLogs[i])
		}

		if !follow {
			return nil
		}

		// Keep track of seen log IDs
		seen := make(map[string]bool)
		for _, log := range auditLogs {
			seen[log.ID] = true
		}

		for {
			time.Sleep(2 * time.Second)
			var newLogs []storage.AuditLogEntry
			if err := apiGet("/audit?limit=20", &newLogs); err != nil {
				continue
			}

			var toPrint []storage.AuditLogEntry
			for _, log := range newLogs {
				if !seen[log.ID] {
					toPrint = append(toPrint, log)
					seen[log.ID] = true
				}
			}

			// Print new logs in chronological order
			for i := len(toPrint) - 1; i >= 0; i-- {
				printAuditLog(toPrint[i])
			}
		}
	},
}

var logsSearchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search gateway audit logs",
	RunE: func(cmd *cobra.Command, args []string) error {
		action, _ := cmd.Flags().GetString("action")
		actor, _ := cmd.Flags().GetString("actor")
		since, _ := cmd.Flags().GetString("since")
		limit, _ := cmd.Flags().GetInt("limit")

		params := []string{}
		if action != "" {
			params = append(params, "action="+action)
		}
		if actor != "" {
			params = append(params, "actor="+actor)
		}
		if since != "" {
			params = append(params, "since="+since)
		}
		if limit > 0 {
			params = append(params, fmt.Sprintf("limit=%d", limit))
		}

		path := "/audit"
		if len(params) > 0 {
			path += "?" + strings.Join(params, "&")
		}

		var auditLogs []storage.AuditLogEntry
		if err := apiGet(path, &auditLogs); err != nil {
			return err
		}
		printJSON(auditLogs)
		return nil
	},
}

func printAuditLog(log storage.AuditLogEntry) {
	fmt.Printf("[%s] %s | %s | %s | %s | %s\n",
		log.Timestamp.Format(time.RFC3339),
		log.IP,
		log.Actor,
		log.Action,
		log.Resource,
		log.Detail,
	)
}

func init() {
	logsTailCmd.Flags().BoolP("follow", "f", false, "Follow log output")
	logsTailCmd.Flags().IntP("limit", "l", 20, "Number of initial log entries to show")

	logsSearchCmd.Flags().StringP("action", "a", "", "Filter by action")
	logsSearchCmd.Flags().StringP("actor", "u", "", "Filter by actor")
	logsSearchCmd.Flags().StringP("since", "s", "", "Filter by timestamp (RFC3339 or 'YYYY-MM-DD HH:MM:SS')")
	logsSearchCmd.Flags().IntP("limit", "l", 100, "Maximum number of entries to return")

	logsCmd.AddCommand(logsTailCmd, logsSearchCmd)
	rootCmd.AddCommand(logsCmd)
}
