package html

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/o4f6bgpac3/invoice/internal/config"
	"github.com/o4f6bgpac3/invoice/internal/env"
	"github.com/o4f6bgpac3/invoice/internal/templates"
)

// GenerateHTML creates an HTML invoice file
func GenerateHTML(invoice *config.ProcessedInvoice, themeName string) (string, error) {
	// Generate HTML
	var buf bytes.Buffer
	var err error

	switch themeName {
	case "professional":
		data := &templates.ProfessionalInvoiceData{
			ProcessedInvoice: invoice,
			GeneratedAt:      time.Now(),
		}
		err = templates.ProfessionalInvoice(data).Render(context.Background(), &buf)
	case "modern":
		data := &templates.ModernInvoiceData{
			ProcessedInvoice: invoice,
			GeneratedAt:      time.Now(),
		}
		err = templates.ModernInvoice(data).Render(context.Background(), &buf)
	default:
		return "", fmt.Errorf("unknown theme: %s", themeName)
	}

	if err != nil {
		return "", fmt.Errorf("failed to render HTML template: %w", err)
	}

	// Load environment config
	envConfig, err := env.Load()
	if err != nil {
		return "", fmt.Errorf("failed to load environment config: %w", err)
	}

	// Create organized directory structure by date
	dateStr := invoice.InvoiceDate.Format("20060102")
	invoiceDir := envConfig.GetInvoiceSubDir(dateStr)

	// Ensure directory exists
	if err := os.MkdirAll(invoiceDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory %s: %w", invoiceDir, err)
	}

	// Generate filename and full path
	filename := fmt.Sprintf("%s.html", invoice.InvoiceNumber)
	fullPath := envConfig.GetInvoicePath(dateStr, filename)

	// Write HTML file
	if err := os.WriteFile(fullPath, buf.Bytes(), 0644); err != nil {
		return "", fmt.Errorf("failed to write HTML file: %w", err)
	}

	// Get absolute path
	absPath, err := filepath.Abs(fullPath)
	if err != nil {
		return fullPath, nil // Return relative path if absolute fails
	}

	return absPath, nil
}

// GenerateHTMLString returns the HTML content as a string without writing to file
func GenerateHTMLString(invoice *config.ProcessedInvoice, themeName string) (string, error) {
	// Generate HTML
	var buf bytes.Buffer
	var err error

	switch themeName {
	case "professional":
		data := &templates.ProfessionalInvoiceData{
			ProcessedInvoice: invoice,
			GeneratedAt:      time.Now(),
		}
		err = templates.ProfessionalInvoice(data).Render(context.Background(), &buf)
	case "modern":
		data := &templates.ModernInvoiceData{
			ProcessedInvoice: invoice,
			GeneratedAt:      time.Now(),
		}
		err = templates.ModernInvoice(data).Render(context.Background(), &buf)
	default:
		return "", fmt.Errorf("unknown theme: %s", themeName)
	}

	if err != nil {
		return "", fmt.Errorf("failed to render HTML template: %w", err)
	}

	return buf.String(), nil
}
