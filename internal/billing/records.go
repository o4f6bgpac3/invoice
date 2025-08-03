package billing

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/o4f6bgpac3/invoice/internal/config"
	"github.com/o4f6bgpac3/invoice/internal/env"
)

// InvoiceRecord represents a billing record for tax purposes
type InvoiceRecord struct {
	InvoiceNumber   string                `json:"invoice_number"`
	InvoiceDate     time.Time             `json:"invoice_date"`
	DueDate         time.Time             `json:"due_date"`
	ClientName      string                `json:"client_name"`
	ClientEmail     string                `json:"client_email"`
	ProjectName     string                `json:"project_name,omitempty"`
	PONumber        string                `json:"po_number,omitempty"`
	Currency        string                `json:"currency"`
	WorkSubtotal    float64               `json:"work_subtotal"`
	ExpenseSubtotal float64               `json:"expense_subtotal"`
	DiscountAmount  float64               `json:"discount_amount"`
	TaxAmount       float64               `json:"tax_amount"`
	Total           float64               `json:"total"`
	Status          string                `json:"status"` // "unpaid", "paid"
	PaidDate        *time.Time            `json:"paid_date,omitempty"`
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
	Config          *config.InvoiceConfig `json:"config"` // Full config for reference
}

// SaveRecord saves an invoice record to the records directory
func SaveRecord(processedInvoice *config.ProcessedInvoice) error {
	// Create record
	record := &InvoiceRecord{
		InvoiceNumber:   processedInvoice.InvoiceNumber,
		InvoiceDate:     processedInvoice.InvoiceDate,
		DueDate:         processedInvoice.DueDate,
		ClientName:      processedInvoice.Config.Client.Name,
		ClientEmail:     processedInvoice.Config.Client.Email,
		Currency:        processedInvoice.Config.Currency,
		WorkSubtotal:    processedInvoice.WorkSubtotal,
		ExpenseSubtotal: processedInvoice.ExpenseSubtotal,
		DiscountAmount:  processedInvoice.DiscountAmount,
		TaxAmount:       processedInvoice.TaxAmount,
		Total:           processedInvoice.Total,
		Status:          "unpaid",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		Config:          processedInvoice.Config,
	}

	// Add project info if available
	if processedInvoice.Config.Project != nil {
		record.ProjectName = processedInvoice.Config.Project.Name
		record.PONumber = processedInvoice.Config.Project.PONumber
	}

	// Load environment config
	envConfig, err := env.Load()
	if err != nil {
		return fmt.Errorf("failed to load environment config: %w", err)
	}

	// Create organized directory structure by date
	dateStr := record.InvoiceDate.Format("20060102")
	recordsDir := envConfig.GetInvoiceSubDir(dateStr)

	// Ensure directory exists
	if err := os.MkdirAll(recordsDir, 0755); err != nil {
		return fmt.Errorf("failed to create records directory: %w", err)
	}

	// Generate filename and full path
	filename := generateRecordFilename(record)
	fullPath := envConfig.GetInvoicePath(dateStr, filename)

	// Save record
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal record: %w", err)
	}

	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write record file: %w", err)
	}

	return nil
}

// LoadRecord loads an invoice record by invoice number
func LoadRecord(invoiceNumber string) (*InvoiceRecord, error) {
	// Load environment config
	envConfig, err := env.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load environment config: %w", err)
	}

	// Search for record files in all date directories
	pattern := filepath.Join(envConfig.InvoiceDir, "*", "*.json")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("failed to search record files: %w", err)
	}

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		var record InvoiceRecord
		if err := json.Unmarshal(data, &record); err != nil {
			continue
		}

		if record.InvoiceNumber == invoiceNumber {
			return &record, nil
		}
	}

	return nil, fmt.Errorf("invoice record not found: %s", invoiceNumber)
}

// UpdatePaymentStatus updates the payment status of an invoice
func UpdatePaymentStatus(invoiceNumber, status string) error {
	record, err := LoadRecord(invoiceNumber)
	if err != nil {
		return err
	}

	record.Status = status
	record.UpdatedAt = time.Now()

	if status == "paid" {
		now := time.Now()
		record.PaidDate = &now
	} else {
		record.PaidDate = nil
	}

	// Load environment config and save updated record in organized structure
	envConfig, err := env.Load()
	if err != nil {
		return fmt.Errorf("failed to load environment config: %w", err)
	}

	// Create organized directory structure by date
	dateStr := record.InvoiceDate.Format("20060102")

	// Generate filename and full path
	filename := generateRecordFilename(record)
	fullPath := envConfig.GetInvoicePath(dateStr, filename)

	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated record: %w", err)
	}

	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write updated record: %w", err)
	}

	return nil
}

// ListAllRecords returns all invoice records
func ListAllRecords() ([]*InvoiceRecord, error) {
	// Load environment config
	envConfig, err := env.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load environment config: %w", err)
	}

	// Search for record files in all date directories
	pattern := filepath.Join(envConfig.InvoiceDir, "*", "*.json")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("failed to search record files: %w", err)
	}

	var records []*InvoiceRecord

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		var record InvoiceRecord
		if err := json.Unmarshal(data, &record); err != nil {
			continue
		}

		records = append(records, &record)
	}

	return records, nil
}

// generateRecordFilename creates a filename for the billing record
func generateRecordFilename(record *InvoiceRecord) string {
	// Clean client name for filename
	clientName := strings.ToLower(record.ClientName)
	clientName = strings.ReplaceAll(clientName, " ", "-")
	clientName = strings.ReplaceAll(clientName, ".", "")
	clientName = strings.ReplaceAll(clientName, ",", "")

	// Extract date and sequence from invoice number (YYYYMMDD-N)
	parts := strings.Split(record.InvoiceNumber, "-")
	if len(parts) >= 2 {
		dateStr := parts[0]
		sequence := parts[1]
		return fmt.Sprintf("%s-%s-%s.json", dateStr, clientName, sequence)
	}

	// Fallback
	return fmt.Sprintf("%s-%s.json", record.InvoiceNumber, clientName)
}
