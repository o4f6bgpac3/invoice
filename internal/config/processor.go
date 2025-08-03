package config

import (
	"fmt"
	"math"
	"time"
)

// ProcessInvoice takes a config and processes it into a complete invoice with calculated values
func ProcessInvoice(cfg *InvoiceConfig) (*ProcessedInvoice, error) {
	// Generate invoice date (today)
	invoiceDate := time.Now()

	// Generate invoice number
	sequence := getNextSequenceNumber(invoiceDate)
	invoiceNumber := generateInvoiceNumber(invoiceDate, sequence)

	// Calculate due date
	var dueDate time.Time
	if cfg.Payment.DueOnReceipt {
		// Due on receipt - use the invoice date
		dueDate = invoiceDate
	} else if cfg.Payment.DueDate != nil {
		dueDate = *cfg.Payment.DueDate
	} else if cfg.Payment.TermsDays > 0 {
		dueDate = calculateDueDate(invoiceDate, cfg.Payment.TermsDays)
	} else {
		// Default to 30 days if no terms specified
		dueDate = calculateDueDate(invoiceDate, 30)
	}

	// Calculate all totals
	workSubtotal, expenseSubtotal, discountAmount, taxableAmount, taxAmount, total := calculateInvoiceTotals(cfg)

	// Create processed invoice
	processed := &ProcessedInvoice{
		Config:          cfg,
		InvoiceNumber:   invoiceNumber,
		InvoiceDate:     invoiceDate,
		DueDate:         dueDate,
		WorkSubtotal:    workSubtotal,
		ExpenseSubtotal: expenseSubtotal,
		DiscountAmount:  discountAmount,
		TaxableAmount:   taxableAmount,
		TaxAmount:       taxAmount,
		Total:           total,
	}

	return processed, nil
}

// Helper functions moved from calculations package to avoid circular imports

// generateInvoiceNumber generates an invoice number in YYYYMMDD-N format
func generateInvoiceNumber(invoiceDate time.Time, sequence int) string {
	dateStr := invoiceDate.Format("20060102")
	return fmt.Sprintf("%s-%d", dateStr, sequence)
}

// calculateDueDate calculates the due date based on invoice date and payment terms
func calculateDueDate(invoiceDate time.Time, termsDays int) time.Time {
	return invoiceDate.AddDate(0, 0, termsDays)
}

// getNextSequenceNumber determines the next sequence number for a given date
// This would typically query existing records, but for now returns 1
func getNextSequenceNumber(invoiceDate time.Time) int {
	// TODO: Implement logic to check existing invoices for the date
	// For now, return 1 as default
	return 1
}

// calculateInvoiceTotals processes an invoice configuration and calculates all totals
func calculateInvoiceTotals(cfg *InvoiceConfig) (workSubtotal, expenseSubtotal, discountAmount, taxableAmount, taxAmount, total float64) {
	// Calculate work items subtotal
	for _, item := range cfg.Items {
		workSubtotal += item.Hours * item.Rate
	}

	// Calculate expenses subtotal
	for _, expense := range cfg.Expenses {
		expenseSubtotal += expense.Amount
	}

	// Calculate discount
	subtotalBeforeDiscount := workSubtotal + expenseSubtotal
	if cfg.Discount != nil {
		if cfg.Discount.Type == "percentage" {
			discountAmount = subtotalBeforeDiscount * (cfg.Discount.Value / 100.0)
		} else if cfg.Discount.Type == "fixed" {
			discountAmount = cfg.Discount.Value
		}
	}

	// Calculate taxable amount (after discount)
	taxableAmount = subtotalBeforeDiscount - discountAmount

	// Calculate tax
	if cfg.Tax.Enabled {
		taxAmount = taxableAmount * (cfg.Tax.Rate / 100.0)
	}

	// Calculate final total
	total = taxableAmount + taxAmount

	// Round all amounts to 2 decimal places
	workSubtotal = math.Round(workSubtotal*100) / 100
	expenseSubtotal = math.Round(expenseSubtotal*100) / 100
	discountAmount = math.Round(discountAmount*100) / 100
	taxableAmount = math.Round(taxableAmount*100) / 100
	taxAmount = math.Round(taxAmount*100) / 100
	total = math.Round(total*100) / 100

	return
}

// ValidateAndProcess loads a config file and processes it into a complete invoice
func ValidateAndProcess(filename string) (*ProcessedInvoice, error) {
	// Load configuration
	cfg, err := LoadConfig(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Process invoice
	processed, err := ProcessInvoice(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to process invoice: %w", err)
	}

	return processed, nil
}