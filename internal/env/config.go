package env

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// Config holds environment configuration
type Config struct {
	InvoiceDir string
	BackupDir  string
	BackupType string
}

// Load loads environment configuration
func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	return &Config{
		InvoiceDir: getEnv("INVOICE_DIR", "invoices"),
		BackupDir:  getEnv("BACKUP_DIR", ""),
		BackupType: getEnv("BACKUP_TYPE", "local"),
	}, nil
}

// GetInvoiceDir returns the full path to the invoice directory
func (c *Config) GetInvoiceDir() string {
	return c.InvoiceDir
}

// GetInvoiceSubDir returns a subdirectory path within invoices (e.g., "20250803")
func (c *Config) GetInvoiceSubDir(dateStr string) string {
	return filepath.Join(c.InvoiceDir, dateStr)
}

// GetInvoicePath returns the full path for an invoice file
func (c *Config) GetInvoicePath(dateStr, filename string) string {
	return filepath.Join(c.InvoiceDir, dateStr, filename)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}