package pdf

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/o4f6bgpac3/invoice/internal/config"
	"github.com/o4f6bgpac3/invoice/internal/env"
	"github.com/o4f6bgpac3/invoice/internal/html"
)

const (
	defaultGotenbergURL = "http://localhost:3000"
	healthCheckPath     = "/health"
	convertHTMLPath     = "/forms/chromium/convert/html"
)

// GotenbergClient handles PDF generation via Gotenberg service
type GotenbergClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewGotenbergClient creates a new Gotenberg client
func NewGotenbergClient() *GotenbergClient {
	return &GotenbergClient{
		BaseURL: defaultGotenbergURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GeneratePDF creates a PDF invoice using Gotenberg service
func GeneratePDF(invoice *config.ProcessedInvoice, themeName string) (string, error) {
	client := NewGotenbergClient()

	// Check if Gotenberg is available
	if err := client.HealthCheck(); err != nil {
		return "", fmt.Errorf("Gotenberg service unavailable: %w. Please run 'docker-compose up -d' to start Gotenberg", err)
	}

	// Generate HTML content
	htmlContent, err := html.GenerateHTMLString(invoice, themeName)
	if err != nil {
		return "", fmt.Errorf("failed to generate HTML: %w", err)
	}

	// Convert HTML to PDF via Gotenberg
	pdfData, err := client.ConvertHTMLToPDF(htmlContent, invoice.InvoiceNumber)
	if err != nil {
		return "", fmt.Errorf("failed to convert HTML to PDF: %w", err)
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
	filename := fmt.Sprintf("%s.pdf", invoice.InvoiceNumber)
	fullPath := envConfig.GetInvoicePath(dateStr, filename)

	// Save PDF to file
	if err := os.WriteFile(fullPath, pdfData, 0644); err != nil {
		return "", fmt.Errorf("failed to write PDF file: %w", err)
	}

	// Get absolute path
	absPath, err := filepath.Abs(fullPath)
	if err != nil {
		return fullPath, nil
	}

	return absPath, nil
}

// HealthCheck verifies that Gotenberg service is running
func (c *GotenbergClient) HealthCheck() error {
	resp, err := c.HTTPClient.Get(c.BaseURL + healthCheckPath)
	if err != nil {
		return fmt.Errorf("failed to connect to Gotenberg: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Gotenberg health check failed with status: %d", resp.StatusCode)
	}

	return nil
}

// ConvertHTMLToPDF sends HTML content to Gotenberg and returns PDF data
func (c *GotenbergClient) ConvertHTMLToPDF(htmlContent, invoiceNumber string) ([]byte, error) {
	// Create multipart form
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add HTML file
	htmlWriter, err := writer.CreateFormFile("files", "index.html")
	if err != nil {
		return nil, fmt.Errorf("failed to create HTML form file: %w", err)
	}

	if _, err := htmlWriter.Write([]byte(htmlContent)); err != nil {
		return nil, fmt.Errorf("failed to write HTML content: %w", err)
	}

	// Add PDF configuration options
	pdfOptions := map[string]string{
		"paperWidth":      "8.27",  // A4 width in inches
		"paperHeight":     "11.7",  // A4 height in inches
		"marginTop":       "0.79",  // 20mm in inches
		"marginBottom":    "0.79",  // 20mm in inches
		"marginLeft":      "0.79",  // 20mm in inches
		"marginRight":     "0.79",  // 20mm in inches
		"printBackground": "true",  // Enable background colors and images
		"scale":           "1.0",   // Full scale
		"landscape":       "false", // Portrait orientation
	}

	for key, value := range pdfOptions {
		if err := writer.WriteField(key, value); err != nil {
			return nil, fmt.Errorf("failed to write PDF option %s: %w", key, err)
		}
	}

	// Close the multipart writer
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close multipart writer: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.BaseURL+convertHTMLPath, &buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Send request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request to Gotenberg: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Gotenberg conversion failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Read PDF data
	pdfData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read PDF response: %w", err)
	}

	return pdfData, nil
}
