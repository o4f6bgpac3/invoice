# Professional Invoice Generator

A complete invoice generation tool for freelance software developers, built in Go with professional PDF and HTML output via Gotenberg.

## Features

- **Professional Invoice Generation**: Clean, print-friendly invoices in HTML and PDF formats
- **Hourly Billing**: Support for fractional hours (e.g., 3.25 hours)
- **Expense Tracking**: Separate line items for reimbursable expenses
- **Discount Support**: Percentage or fixed-amount discounts
- **Configurable Currency**: Defaults to GBP, supports USD, EUR, CAD, AUD
- **Auto-Generated Invoice Numbers**: Format: YYYYMMDD-N (e.g., 20250803-1)
- **Due Date Calculation**: Automatic calculation based on payment terms
- **Payment Tracking**: Mark invoices as paid and track status
- **Tax Documentation**: Billing records saved for tax purposes
- **Project References**: Support for PO numbers and project codes
- **Multiple Output Formats**: HTML for email, PDF for printing via Gotenberg
- **Customizable Branding**: Professional, modern, and minimal themes
- **Automated Backup**: Automatic backup of invoice files after generation
- **Directory Organization**: Date-based organization (YYYYMMDD folders)

## Prerequisites

- Go 1.23+
- Docker and Docker Compose (for PDF generation via Gotenberg)

## Installation

```bash
# Clone the repository
git clone https://github.com/o4f6bgpac3/invoice
cd invoice

# Build the application
go build -o invoice

# Start Gotenberg service for PDF generation
docker-compose up -d

# Generate templ templates (if modifying)
templ generate
```

## Quick Start

1. Start the PDF generation service:
   ```bash
   docker-compose up -d
   ```

2. Create a new invoice:
   ```bash
   ./invoice new client-name
   ```

3. Edit the generated YAML file with your invoice details

4. Generate your invoice:
   ```bash
   ./invoice generate invoices/YYYYMMDD/client-name.yaml --output both
   ```

5. Track payment status:
   ```bash
   ./invoice status --list
   ./invoice pay --id 20250803-1
   ```

## Commands

### Create New Invoice
```bash
# Create new invoice directory and template
./invoice new client-name

# Create with specific date
./invoice new client-name --date 2025-12-25
```

### Generate Invoice
```bash
# Generate PDF (default)
./invoice generate config.yaml

# Generate HTML
./invoice generate config.yaml --output html

# Generate both formats
./invoice generate config.yaml --output both

# Use different branding theme
./invoice generate config.yaml --branding modern
```

### Payment Tracking
```bash
# List all invoices
./invoice status --list

# Check specific invoice
./invoice status --id 20250803-1

# Mark invoice as paid
./invoice pay --id 20250803-1
```

### Backup Management
```bash
# Manual backup of all invoice files
./invoice backup

# Force backup (overwrite existing)
./invoice backup --force
```

## Configuration

### Basic Invoice Configuration

```yaml
# Currency (defaults to GBP)
currency: "GBP"

# Your company information
company:
  name: "Your Software Development"
  email: "hello@yourcompany.com"
  address: |
    Your Address
    City, Country

# Client information
client:
  name: "Client Company Ltd"
  email: "client@example.com"
  address: |
    123 Business Street
    London, UK

# Payment terms (auto-calculates due date)
payment:
  terms_days: 30

# Work items (hourly billing)
items:
  - description: "Website Development"
    hours: 16.0
    rate: 75.00
  - description: "Bug Fixes"
    hours: 4.5
    rate: 75.00

# Tax configuration
tax:
  enabled: false  # Set to true when VAT registered
  rate: 20.0
  label: "VAT"

notes: "Payment terms: Net 30 days"
```

### Advanced Features

#### Project Information
```yaml
project:
  name: "E-commerce Platform"
  po_number: "PO-2025-001"
  reference: "Project Alpha"
```

#### Expenses
```yaml
expenses:
  - description: "Software License"
    amount: 50.00
  - description: "Travel Expenses"
    amount: 125.50
```

#### Discounts
```yaml
discount:
  type: "percentage"    # or "fixed"
  value: 10.0          # 10% or £10.00
  reason: "Early payment discount"
```

#### Logo Support
```yaml
company:
  logo: "assets/logo.png"  # Path to logo file
```

## Branding Themes

### Professional Theme (Default)
- Sophisticated design with modern typography
- Blue accent colors (#1E40AF)
- Professional color palette with gradients
- Inter font family for modern look

### Modern Theme
- Sleek contemporary design with bold typography
- Purple/indigo color palette (#6366F1)
- Larger spacing and font sizes
- Roboto font family

### Minimal Theme
- Ultra-clean design for maximum ink conservation
- Black and white color scheme
- Compact layout and typography
- Arial font family

Switch themes with:
```bash
./invoice generate config.yaml --branding modern
./invoice generate config.yaml --branding minimal
```

## File Structure

```
invoice/
├── cmd/                    # CLI commands (generate, new, status, pay, backup)
├── internal/
│   ├── config/            # Configuration parsing and processing
│   ├── templates/         # templ HTML templates (professional, modern)
│   ├── pdf/               # PDF generation via Gotenberg
│   ├── html/              # HTML generation
│   ├── billing/           # Payment tracking and records
│   ├── branding/          # Theme system
│   ├── calculations/      # Date and total calculations
│   └── env/               # Environment configuration
├── themes/                # YAML theme definitions (professional, modern, minimal)
├── examples/              # Example YAML configurations
├── invoices/              # Generated invoices organized by date (YYYYMMDD/)
├── docker-compose.yml     # Gotenberg PDF service
└── assets/                # Logo and static assets
```

## Currency Support

Supported currencies:
- GBP (£) - Default
- USD ($)
- EUR (€)
- CAD (C$)
- AUD (A$)

## Tax Documentation

All invoices are automatically saved as billing records in the `records/` directory for tax purposes. These files contain:
- Complete invoice details
- Payment status and dates
- Client information
- Tax calculations

## Examples

See the `examples/` directory for:
- `hourly-simple.yaml` - Basic hourly billing
- `full-featured.yaml` - All features demonstrated
- `expenses.yaml` - Invoice with expenses and discounts

## Environment Configuration

Create a `.env` file to configure directories and backup settings:

```bash
# Invoice storage directory
INVOICE_DIR=invoices

# Backup directory (required for backup functionality)
BACKUP_DIR=/path/to/backups

# Backup type identifier
BACKUP_TYPE=automatic
```

## Development

### Prerequisites
- Go 1.23+
- Docker and Docker Compose
- templ CLI tool (`go install github.com/a-h/templ/cmd/templ@latest`)

### Building from Source
```bash
go mod tidy
templ generate
go build -o invoice

# Start Gotenberg for PDF generation
docker-compose up -d
```

### Project Architecture
- **CLI Framework**: Cobra for command structure
- **Templates**: templ for type-safe HTML generation
- **PDF Generation**: Gotenberg service via Docker
- **Configuration**: YAML for invoice configs, themes
- **Storage**: Local file system with date-based organization

## Docker Services

The project uses Gotenberg for high-quality PDF generation:

```bash
# Start PDF generation service
docker-compose up -d

# Check service health
curl http://localhost:3000/health

# Stop service
docker-compose down
```

## Features in Detail

### Automatic Backup
- Triggered after each invoice generation
- Creates timestamped backups with full invoice history
- Configurable backup directory via `.env`
- Preserves directory structure and metadata

### Date-based Organization
- Invoices organized in `YYYYMMDD/` folders
- Automatic directory creation
- Supports multiple invoices per day with sequential numbering

### Billing Records
- JSON records stored for tax documentation
- Payment status tracking
- Complete audit trail of invoice lifecycle

## License

This invoice generator is designed for freelance software developers and small businesses. Customize the branding and company information as needed.