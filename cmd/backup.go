package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/o4f6bgpac3/invoice/internal/env"
	"github.com/spf13/cobra"
)

var (
	backupForce bool
)

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Backup invoice files to configured location",
	Long: `Backup all invoice files (YAML configs, HTML, PDF, and JSON records) 
to the location specified in your .env file's BACKUP_DIR setting.

Creates a timestamped backup with the structure:
backup-YYYYMMDD-HHMMSS/
├── invoices/
│   └── YYYY/
│       └── MM/
│           ├── config.yaml
│           ├── invoice.html
│           ├── invoice.pdf
│           └── record.json
└── backup-info.txt`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Load environment config
		envConfig, err := env.Load()
		if err != nil {
			return fmt.Errorf("failed to load environment config: %w", err)
		}

		if envConfig.BackupDir == "" {
			return fmt.Errorf("BACKUP_DIR not configured in .env file")
		}

		// Check if invoice directory exists
		if _, err := os.Stat(envConfig.InvoiceDir); os.IsNotExist(err) {
			fmt.Printf("No invoices directory found at %s\n", envConfig.InvoiceDir)
			return nil
		}

		return runBackup(envConfig, true) // true = verbose for manual backup
	},
}

func init() {
	rootCmd.AddCommand(backupCmd)

	backupCmd.Flags().BoolVarP(&backupForce, "force", "f", false, "Force backup even if destination exists")
}

// runBackup performs the actual backup operation
func runBackup(envConfig *env.Config, verbose bool) error {
	// Create timestamped backup directory
	timestamp := time.Now().Format("20060102-150405")
	backupName := fmt.Sprintf("backup-%s", timestamp)
	backupPath := filepath.Join(envConfig.BackupDir, backupName)

	if verbose {
		fmt.Printf("Creating backup: %s\n", backupPath)
	}

	// Ensure backup directory exists
	if err := os.MkdirAll(backupPath, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	// Copy all invoice files
	sourceDir := envConfig.InvoiceDir
	destDir := filepath.Join(backupPath, "invoices")

	if verbose {
		fmt.Printf("Copying files from %s to %s\n", sourceDir, destDir)
	}

	fileCount, err := copyDirectory(sourceDir, destDir)
	if err != nil {
		return fmt.Errorf("failed to copy invoice files: %w", err)
	}

	// Create backup info file
	infoFile := filepath.Join(backupPath, "backup-info.txt")
	infoContent := fmt.Sprintf(`Invoice Backup Information

Backup Date: %s
Source Directory: %s
Files Copied: %d
Backup Type: %s
`, time.Now().Format("2006-01-02 15:04:05"), sourceDir, fileCount, envConfig.BackupType)

	if err := os.WriteFile(infoFile, []byte(infoContent), 0644); err != nil {
		if verbose {
			fmt.Printf("Warning: Failed to create backup info file: %v\n", err)
		}
	}

	if verbose {
		fmt.Printf("✓ Backup completed successfully!\n")
		fmt.Printf("  Location: %s\n", backupPath)
		fmt.Printf("  Files backed up: %d\n", fileCount)
	}

	return nil
}

// copyDirectory recursively copies a directory and returns the number of files copied
func copyDirectory(src, dst string) (int, error) {
	fileCount := 0

	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Calculate relative path
		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		// Skip hidden files and directories
		if strings.HasPrefix(filepath.Base(path), ".") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		destPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			// Create directory
			return os.MkdirAll(destPath, info.Mode())
		}

		// Copy file
		if err := copyFile(path, destPath); err != nil {
			return fmt.Errorf("failed to copy %s: %w", path, err)
		}

		fileCount++
		return nil
	})

	return fileCount, err
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	// Open source file
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	// Create destination directory if needed
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	// Create destination file
	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	// Copy file contents
	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return err
	}

	// Copy file permissions
	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}

	return os.Chmod(dst, srcInfo.Mode())
}
