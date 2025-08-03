package cmd

import (
	"fmt"

	"github.com/o4f6bgpac3/invoice/internal/billing"
	"github.com/spf13/cobra"
)

var invoiceID string

var payCmd = &cobra.Command{
	Use:   "pay",
	Short: "Mark an invoice as paid",
	Long: `Mark an invoice as paid in the billing records.
This updates the payment status for tax documentation purposes.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if invoiceID == "" {
			return fmt.Errorf("invoice ID is required")
		}

		// Validate invoice ID format (YYYYMMDD-N)
		if !isValidInvoiceID(invoiceID) {
			return fmt.Errorf("invalid invoice ID format. Expected format: YYYYMMDD-N (e.g., 20250803-1)")
		}

		fmt.Printf("Marking invoice %s as paid\n", invoiceID)

		// Update payment status
		if err := billing.UpdatePaymentStatus(invoiceID, "paid"); err != nil {
			return fmt.Errorf("failed to update payment status: %w", err)
		}

		fmt.Printf("Invoice %s marked as paid\n", invoiceID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(payCmd)

	payCmd.Flags().StringVarP(&invoiceID, "id", "i", "", "Invoice ID to mark as paid (required)")
	payCmd.MarkFlagRequired("id")
}

func isValidInvoiceID(id string) bool {
	// Basic validation for YYYYMMDD-N format
	if len(id) < 10 {
		return false
	}

	parts := splitString(id, "-")
	if len(parts) != 2 {
		return false
	}

	datepart := parts[0]
	if len(datepart) != 8 {
		return false
	}

	// Check if datepart is all digits
	for _, r := range datepart {
		if r < '0' || r > '9' {
			return false
		}
	}

	// Check if sequence part is all digits
	for _, r := range parts[1] {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}

func splitString(s, sep string) []string {
	var result []string
	start := 0

	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	result = append(result, s[start:])

	return result
}
