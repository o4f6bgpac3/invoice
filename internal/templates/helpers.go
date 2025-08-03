package templates

import (
	"fmt"
	"github.com/o4f6bgpac3/invoice/internal/config"
)

// formatCurrency formats a currency amount
func formatCurrency(amount float64, currencyCode string) string {
	return config.FormatCurrency(amount, currencyCode)
}

// formatHours formats hours with 2 decimal places
func formatHours(hours float64) string {
	return fmt.Sprintf("%.2f", hours)
}

// formatFloat formats a float with 1 decimal place
func formatFloat(value float64) string {
	return fmt.Sprintf("%.1f", value)
}

// formatDueDate formats the due date, handling "due on receipt"
func formatDueDate(processedInvoice *config.ProcessedInvoice) string {
	if processedInvoice.Config.Payment.DueOnReceipt {
		return "On receipt"
	}
	return processedInvoice.DueDate.Format("2 January 2006")
}
