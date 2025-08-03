package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/o4f6bgpac3/invoice/internal/billing"
	"github.com/o4f6bgpac3/invoice/internal/branding"
	"github.com/o4f6bgpac3/invoice/internal/config"
	"github.com/o4f6bgpac3/invoice/internal/env"
	"github.com/o4f6bgpac3/invoice/internal/html"
	"github.com/o4f6bgpac3/invoice/internal/pdf"
	"github.com/spf13/cobra"
)

var (
	brandingTheme string
	output        string
)

var generateCmd = &cobra.Command{
	Use:   "generate [config-file]",
	Short: "Generate invoice from configuration file",
	Long: `Generate a professional invoice from a YAML configuration file.
Outputs can be PDF, HTML, or both formats.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		configFile := args[0]

		// Validate config file exists
		if !strings.HasSuffix(configFile, ".yaml") && !strings.HasSuffix(configFile, ".yml") {
			return fmt.Errorf("config file must have .yaml or .yml extension")
		}

		// Validate output format
		validOutputs := []string{"pdf", "html", "both"}
		if !contains(validOutputs, output) {
			return fmt.Errorf("output must be one of: %s", strings.Join(validOutputs, ", "))
		}

		// Validate branding theme
		if err := branding.ValidateTheme(brandingTheme); err != nil {
			return err
		}

		fmt.Printf("Generating invoice from: %s\n", configFile)
		fmt.Printf("Using branding: %s\n", brandingTheme)
		fmt.Printf("Output format: %s\n", output)

		// Process invoice
		processedInvoice, err := config.ValidateAndProcess(configFile)
		if err != nil {
			return fmt.Errorf("failed to process invoice: %w", err)
		}

		fmt.Printf("Invoice Number: %s\n", processedInvoice.InvoiceNumber)
		fmt.Printf("Total: %s\n", config.FormatCurrency(processedInvoice.Total, processedInvoice.Config.Currency))

		// Generate outputs
		var outputFiles []string

		if output == "html" || output == "both" {
			htmlFile, err := html.GenerateHTML(processedInvoice, brandingTheme)
			if err != nil {
				return fmt.Errorf("failed to generate HTML: %w", err)
			}
			outputFiles = append(outputFiles, htmlFile)
			fmt.Printf("Generated HTML: %s\n", htmlFile)
		}

		if output == "pdf" || output == "both" {
			pdfFile, err := pdf.GeneratePDF(processedInvoice, brandingTheme)
			if err != nil {
				return fmt.Errorf("failed to generate PDF: %w", err)
			}
			outputFiles = append(outputFiles, pdfFile)
			fmt.Printf("Generated PDF: %s\n", pdfFile)
		}

		// Save billing record
		if err := billing.SaveRecord(processedInvoice); err != nil {
			fmt.Printf("Warning: Failed to save billing record: %v\n", err)
		} else {
			fmt.Printf("Billing record saved for tax purposes\n")
		}

		// Automatic backup after successful generation
		if err := performAutoBackup(); err != nil {
			fmt.Printf("Warning: Auto-backup failed: %v\n", err)
		} else {
			fmt.Printf("Auto-backup completed\n")
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)

	generateCmd.Flags().StringVarP(&brandingTheme, "branding", "b", "professional", "Branding theme to use (professional, minimal)")
	generateCmd.Flags().StringVarP(&output, "output", "o", "pdf", "Output format (pdf, html, both)")
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// performAutoBackup runs the backup command automatically
func performAutoBackup() error {
	// Load environment config
	envConfig, err := env.Load()
	if err != nil {
		return fmt.Errorf("failed to load environment config: %w", err)
	}

	if envConfig.BackupDir == "" {
		return fmt.Errorf("BACKUP_DIR not configured - skipping auto-backup")
	}

	// Check if invoice directory exists
	if _, err := os.Stat(envConfig.InvoiceDir); os.IsNotExist(err) {
		return fmt.Errorf("no invoices directory found")
	}

	// Import the backup functionality from backup.go
	// We'll call the same logic but without the cobra command wrapper
	return runBackup(envConfig, false) // false = not verbose for auto-backup
}
