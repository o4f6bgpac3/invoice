package calculations

import (
	"github.com/o4f6bgpac3/invoice/internal/config"
	"math"
)

// CalculateInvoiceTotals processes an invoice configuration and calculates all totals
func CalculateInvoiceTotals(cfg *config.InvoiceConfig) (workSubtotal, expenseSubtotal, discountAmount, taxableAmount, taxAmount, total float64) {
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

// CalculateWorkItemTotal calculates the total for a single work item
func CalculateWorkItemTotal(hours, rate float64) float64 {
	return math.Round(hours*rate*100) / 100
}
