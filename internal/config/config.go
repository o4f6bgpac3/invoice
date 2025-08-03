package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// InvoiceConfig represents the complete configuration for an invoice
type InvoiceConfig struct {
	Currency string           `yaml:"currency"`
	Company  CompanyInfo      `yaml:"company"`
	Client   ClientInfo       `yaml:"client"`
	Project  *ProjectInfo     `yaml:"project,omitempty"`
	Payment  PaymentInfo      `yaml:"payment"`
	Items    []WorkItem       `yaml:"items"`
	Expenses []ExpenseItem    `yaml:"expenses,omitempty"`
	Discount *DiscountInfo    `yaml:"discount,omitempty"`
	Tax      TaxInfo          `yaml:"tax"`
	Notes    string           `yaml:"notes,omitempty"`
	PaymentDetails string     `yaml:"payment_details,omitempty"`
}

// CompanyInfo represents the service provider's information
type CompanyInfo struct {
	Name    string `yaml:"name"`
	Email   string `yaml:"email"`
	Address string `yaml:"address"`
	Phone   string `yaml:"phone,omitempty"`
	Website string `yaml:"website,omitempty"`
	Logo    string `yaml:"logo,omitempty"`
}

// ClientInfo represents the client's information
type ClientInfo struct {
	Name    string `yaml:"name"`
	Email   string `yaml:"email"`
	Address string `yaml:"address"`
	Phone   string `yaml:"phone,omitempty"`
}

// ProjectInfo represents project-specific information
type ProjectInfo struct {
	Name      string `yaml:"name,omitempty"`
	PONumber  string `yaml:"po_number,omitempty"`
	Reference string `yaml:"reference,omitempty"`
}

// PaymentInfo represents payment terms and dates
type PaymentInfo struct {
	TermsDays   int        `yaml:"terms_days,omitempty"`
	DueDate     *time.Time `yaml:"due_date,omitempty"`
	DueOnReceipt bool      `yaml:"due_on_receipt,omitempty"`
}

// WorkItem represents an hourly work item
type WorkItem struct {
	Description string  `yaml:"description"`
	Hours       float64 `yaml:"hours"`
	Rate        float64 `yaml:"rate"`
}

// ExpenseItem represents a reimbursable expense
type ExpenseItem struct {
	Description string  `yaml:"description"`
	Amount      float64 `yaml:"amount"`
}

// DiscountInfo represents discount information
type DiscountInfo struct {
	Type   string  `yaml:"type"`   // "percentage" or "fixed"
	Value  float64 `yaml:"value"`  // percentage (10.0 = 10%) or fixed amount
	Reason string  `yaml:"reason,omitempty"`
}

// TaxInfo represents tax/VAT configuration
type TaxInfo struct {
	Enabled bool    `yaml:"enabled"`
	Rate    float64 `yaml:"rate"`
	Label   string  `yaml:"label"`
}

// ProcessedInvoice represents a fully processed invoice with calculated values
type ProcessedInvoice struct {
	Config          *InvoiceConfig
	InvoiceNumber   string
	InvoiceDate     time.Time
	DueDate         time.Time
	WorkSubtotal    float64
	ExpenseSubtotal float64
	DiscountAmount  float64
	TaxableAmount   float64
	TaxAmount       float64
	Total           float64
}

// LoadConfig loads and validates an invoice configuration from a YAML file
func LoadConfig(filename string) (*InvoiceConfig, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config InvoiceConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Set defaults
	if config.Currency == "" {
		config.Currency = "GBP"
	}

	if config.Tax.Label == "" {
		config.Tax.Label = "VAT"
	}

	// Validate required fields
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return &config, nil
}

// validateConfig performs basic validation on the configuration
func validateConfig(config *InvoiceConfig) error {
	if config.Company.Name == "" {
		return fmt.Errorf("company name is required")
	}
	if config.Company.Email == "" {
		return fmt.Errorf("company email is required")
	}
	if config.Client.Name == "" {
		return fmt.Errorf("client name is required")
	}
	if config.Client.Email == "" {
		return fmt.Errorf("client email is required")
	}
	if len(config.Items) == 0 && len(config.Expenses) == 0 {
		return fmt.Errorf("at least one work item or expense is required")
	}

	// Validate work items
	for i, item := range config.Items {
		if item.Description == "" {
			return fmt.Errorf("work item %d: description is required", i+1)
		}
		if item.Hours <= 0 {
			return fmt.Errorf("work item %d: hours must be greater than 0", i+1)
		}
		if item.Rate <= 0 {
			return fmt.Errorf("work item %d: rate must be greater than 0", i+1)
		}
	}

	// Validate expenses
	for i, expense := range config.Expenses {
		if expense.Description == "" {
			return fmt.Errorf("expense %d: description is required", i+1)
		}
		if expense.Amount <= 0 {
			return fmt.Errorf("expense %d: amount must be greater than 0", i+1)
		}
	}

	// Validate discount
	if config.Discount != nil {
		if config.Discount.Type != "percentage" && config.Discount.Type != "fixed" {
			return fmt.Errorf("discount type must be 'percentage' or 'fixed'")
		}
		if config.Discount.Value <= 0 {
			return fmt.Errorf("discount value must be greater than 0")
		}
		if config.Discount.Type == "percentage" && config.Discount.Value > 100 {
			return fmt.Errorf("percentage discount cannot exceed 100")
		}
	}

	return nil
}