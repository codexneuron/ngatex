package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/internal/config"
)

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Manage database backups",
}

func getDBPath() (string, string, error) {
	cfgPath, _ := rootCmd.Flags().GetString("config")
	if cfgPath == "" {
		cfgPath = "config.yaml"
	}
	cfgMgr, err := config.NewManager(cfgPath)
	if err != nil {
		return "", "", err
	}
	cfg := cfgMgr.Get()
	return cfg.Database.Driver, cfg.Database.DSN, nil
}

var backupCreateCmd = &cobra.Command{
	Use:   "create [output_file]",
	Short: "Create a backup of the SQLite database",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		driver, dsn, err := getDBPath()
		if err != nil {
			return err
		}

		if driver != "sqlite" {
			return fmt.Errorf("backup create only supports sqlite driver. For %s, please use native database tools", driver)
		}

		var destPath string
		if len(args) > 0 {
			destPath = args[0]
		} else {
			destPath = fmt.Sprintf("ngatex_backup_%s.db", time.Now().Format("20060102_150405"))
		}

		// Open source file.
		src, err := os.Open(dsn)
		if err != nil {
			return fmt.Errorf("failed to open database file %s: %w", dsn, err)
		}
		defer src.Close()

		// Open destination file.
		dst, err := os.Create(destPath)
		if err != nil {
			return fmt.Errorf("failed to create backup file %s: %w", destPath, err)
		}
		defer dst.Close()

		// Copy.
		if _, err := io.Copy(dst, src); err != nil {
			return fmt.Errorf("failed to copy database file: %w", err)
		}

		fmt.Printf("Database backed up successfully to %s\n", destPath)
		return nil
	},
}

var backupRestoreCmd = &cobra.Command{
	Use:   "restore [backup_file]",
	Short: "Restore SQLite database from a backup file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		driver, dsn, err := getDBPath()
		if err != nil {
			return err
		}

		if driver != "sqlite" {
			return fmt.Errorf("backup restore only supports sqlite driver")
		}

		backupFile := args[0]
		if _, err := os.Stat(backupFile); os.IsNotExist(err) {
			return fmt.Errorf("backup file %s does not exist", backupFile)
		}

		// Perform simple copy back.
		src, err := os.Open(backupFile)
		if err != nil {
			return fmt.Errorf("failed to open backup file %s: %w", backupFile, err)
		}
		defer src.Close()

		// Remove WAL and SHM files to prevent SQLite corruption
		_ = os.Remove(dsn + "-wal")
		_ = os.Remove(dsn + "-shm")

		dst, err := os.Create(dsn)
		if err != nil {
			return fmt.Errorf("failed to overwrite database file %s: %w", dsn, err)
		}
		defer dst.Close()

		if _, err := io.Copy(dst, src); err != nil {
			return fmt.Errorf("failed to restore database file: %w", err)
		}

		fmt.Printf("Database restored successfully from %s\n", backupFile)
		return nil
	},
}

var backupListCmd = &cobra.Command{
	Use:   "list",
	Short: "List backup files in current directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		files, err := filepath.Glob("ngatex_backup_*.db")
		if err != nil {
			return err
		}
		if len(files) == 0 {
			fmt.Println("No backups found in current directory.")
			return nil
		}
		for _, f := range files {
			info, err := os.Stat(f)
			if err == nil {
				fmt.Printf("- %s (%d bytes)\n", f, info.Size())
			} else {
				fmt.Printf("- %s\n", f)
			}
		}
		return nil
	},
}

func init() {
	backupCmd.AddCommand(backupCreateCmd, backupRestoreCmd, backupListCmd)
	rootCmd.AddCommand(backupCmd)
}
