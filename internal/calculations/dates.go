package calculations

import (
	"fmt"
	"time"
)

// GenerateInvoiceNumber generates an invoice number in YYYYMMDD-N format
func GenerateInvoiceNumber(invoiceDate time.Time, sequence int) string {
	dateStr := invoiceDate.Format("20060102")
	return fmt.Sprintf("%s-%d", dateStr, sequence)
}

// CalculateDueDate calculates the due date based on invoice date and payment terms
func CalculateDueDate(invoiceDate time.Time, termsDays int) time.Time {
	return invoiceDate.AddDate(0, 0, termsDays)
}

// GetNextSequenceNumber determines the next sequence number for a given date
// This would typically query existing records, but for now returns 1
func GetNextSequenceNumber(invoiceDate time.Time) int {
	// TODO: Implement logic to check existing invoices for the date
	// For now, return 1 as default
	return 1
}

// ParseInvoiceNumber extracts date and sequence from an invoice number
func ParseInvoiceNumber(invoiceNumber string) (time.Time, int, error) {
	if len(invoiceNumber) < 10 {
		return time.Time{}, 0, fmt.Errorf("invalid invoice number format")
	}

	// Extract date part (YYYYMMDD)
	datePart := invoiceNumber[:8]
	invoiceDate, err := time.Parse("20060102", datePart)
	if err != nil {
		return time.Time{}, 0, fmt.Errorf("invalid date in invoice number: %w", err)
	}

	// Extract sequence part
	var sequence int
	_, err = fmt.Sscanf(invoiceNumber[9:], "%d", &sequence)
	if err != nil {
		return time.Time{}, 0, fmt.Errorf("invalid sequence in invoice number: %w", err)
	}

	return invoiceDate, sequence, nil
}