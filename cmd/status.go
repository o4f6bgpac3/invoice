package cmd

import (
	"fmt"

	"github.com/o4f6bgpac3/invoice/internal/billing"
	"github.com/spf13/cobra"
)

var (
	statusInvoiceID string
	listAll         bool
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check invoice payment status",
	Long: `Check the payment status of a specific invoice or list all invoices.
Used for tracking payments for tax documentation purposes.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if listAll {
			fmt.Println("Listing all invoices and their payment status:")

			records, err := billing.ListAllRecords()
			if err != nil {
				return fmt.Errorf("failed to list invoices: %w", err)
			}

			if len(records) == 0 {
				fmt.Println("No invoices found")
				return nil
			}

			fmt.Printf("%-15s %-20s %-12s %-10s %-15s\n", "Invoice", "Client", "Date", "Status", "Total")
			fmt.Printf("%-15s %-20s %-12s %-10s %-15s\n", "-------", "------", "----", "------", "-----")

			for _, record := range records {
				total := fmt.Sprintf("%.2f %s", record.Total, record.Currency)
				fmt.Printf("%-15s %-20s %-12s %-10s %-15s\n",
					record.InvoiceNumber,
					record.ClientName,
					record.InvoiceDate.Format("2006-01-02"),
					record.Status,
					total)
			}

			return nil
		}

		if statusInvoiceID == "" {
			return fmt.Errorf("invoice ID is required when not using --list")
		}

		// Validate invoice ID format
		if !isValidInvoiceID(statusInvoiceID) {
			return fmt.Errorf("invalid invoice ID format. Expected format: YYYYMMDD-N (e.g., 20250803-1)")
		}

		fmt.Printf("Checking status for invoice: %s\n", statusInvoiceID)

		// Load and display invoice record
		record, err := billing.LoadRecord(statusInvoiceID)
		if err != nil {
			return fmt.Errorf("failed to load invoice record: %w", err)
		}

		fmt.Printf("Invoice Number: %s\n", record.InvoiceNumber)
		fmt.Printf("Client: %s\n", record.ClientName)
		fmt.Printf("Date: %s\n", record.InvoiceDate.Format("2006-01-02"))
		fmt.Printf("Due Date: %s\n", record.DueDate.Format("2006-01-02"))
		fmt.Printf("Total: %.2f %s\n", record.Total, record.Currency)
		fmt.Printf("Status: %s\n", record.Status)

		if record.PaidDate != nil {
			fmt.Printf("Paid Date: %s\n", record.PaidDate.Format("2006-01-02"))
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)

	statusCmd.Flags().StringVarP(&statusInvoiceID, "id", "i", "", "Invoice ID to check status for")
	statusCmd.Flags().BoolVarP(&listAll, "list", "l", false, "List all invoices and their payment status")
}
