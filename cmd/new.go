package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/o4f6bgpac3/invoice/internal/env"
	"github.com/spf13/cobra"
)

var (
	newDate string
)

var newCmd = &cobra.Command{
	Use:   "new [client-name]",
	Short: "Create a new invoice directory and template",
	Long: `Create a new invoice directory with the current date (or specified date) 
and generate a basic YAML template to get started.

Examples:
  invoice new stovemann-logo
  invoice new "acme-corp" --date 2025-12-25`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		clientName := args[0]

		// Load environment config
		envConfig, err := env.Load()
		if err != nil {
			return fmt.Errorf("failed to load environment config: %w", err)
		}

		// Parse date
		var invoiceDate time.Time
		if newDate != "" {
			invoiceDate, err = time.Parse("2006-01-02", newDate)
			if err != nil {
				return fmt.Errorf("invalid date format. Use YYYY-MM-DD: %w", err)
			}
		} else {
			invoiceDate = time.Now()
		}

		// Create directory structure
		dateStr := invoiceDate.Format("20060102")
		invoiceDir := envConfig.GetInvoiceSubDir(dateStr)

		fmt.Printf("Creating invoice directory: %s\n", invoiceDir)

		if err := os.MkdirAll(invoiceDir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		// Generate YAML template
		yamlFilename := fmt.Sprintf("%s.yaml", clientName)
		yamlPath := envConfig.GetInvoicePath(dateStr, yamlFilename)

		template := fmt.Sprintf(`# Invoice for %s
company:
  name: ""
  email: "" 
  website: ""
  address: |
    

client:
  name: "%s"
  email: ""
  phone: ""
  address: |
    

project:
  name: ""
  reference: ""

payment:
  due_on_receipt: true  # or use terms_days: 30

currency: "GBP"

items:
  - description: ""
    hours: 0.0
    rate: 0.0

notes: |
  

payment_details: |
  Preferred payment method: Bank transfer
  
  Name: 
  Bank: 
  Sort code: 
  Account number: 
`, clientName, clientName)

		if err := os.WriteFile(yamlPath, []byte(template), 0644); err != nil {
			return fmt.Errorf("failed to create YAML template: %w", err)
		}

		fmt.Printf("✓ Created: %s\n", yamlPath)
		fmt.Printf("\nNext steps:")
		fmt.Printf("\n1. Edit the YAML file with your invoice details")
		fmt.Printf("\n2. Generate invoice: ./invoice generate %s --output both\n", yamlPath)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(newCmd)

	newCmd.Flags().StringVarP(&newDate, "date", "d", "", "Invoice date (YYYY-MM-DD). Defaults to today")
}
