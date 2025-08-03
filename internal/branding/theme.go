package branding

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Theme represents a visual theme for invoices
type Theme struct {
	Name        string         `yaml:"name"`
	Description string         `yaml:"description"`
	Colors      ColorScheme    `yaml:"colors"`
	Typography  Typography     `yaml:"typography"`
	Layout      Layout         `yaml:"layout"`
	Table       TableStyle     `yaml:"table"`
	Logo        LogoConfig     `yaml:"logo"`
	Invoice     InvoiceStyle   `yaml:"invoice"`
}

// ColorScheme defines the comprehensive color palette
type ColorScheme struct {
	// Primary colors
	Primary   string `yaml:"primary"`
	Secondary string `yaml:"secondary"`
	Success   string `yaml:"success"`
	
	// Background colors
	Background      string `yaml:"background"`
	Surface         string `yaml:"surface"`
	SurfaceElevated string `yaml:"surface_elevated"`
	
	// Border colors
	Border      string `yaml:"border"`
	BorderLight string `yaml:"border_light"`
	BorderDark  string `yaml:"border_dark"`
	
	// Text colors
	Text          string `yaml:"text"`
	TextSecondary string `yaml:"text_secondary"`
	TextMuted     string `yaml:"text_muted"`
	
	// Table colors
	TableHeader string `yaml:"table_header"`
	TableRowAlt string `yaml:"table_row_alt"`
	
	// Accent colors
	Accent      string `yaml:"accent"`
	AccentLight string `yaml:"accent_light"`
	AccentDark  string `yaml:"accent_dark"`
}

// Typography defines the complete typography system
type Typography struct {
	// Font families
	Primary   string `yaml:"primary"`
	Secondary string `yaml:"secondary"`
	Monospace string `yaml:"monospace"`
	
	// Font sizes
	HeadingLarge string `yaml:"heading_large"`
	Heading      string `yaml:"heading"`
	Subheading   string `yaml:"subheading"`
	Body         string `yaml:"body"`
	BodySmall    string `yaml:"body_small"`
	Caption      string `yaml:"caption"`
	
	// Font weights
	WeightLight     string `yaml:"weight_light"`
	WeightNormal    string `yaml:"weight_normal"`
	WeightMedium    string `yaml:"weight_medium"`
	WeightSemibold  string `yaml:"weight_semibold"`
	WeightBold      string `yaml:"weight_bold"`
}

// Layout defines comprehensive spacing and layout properties
type Layout struct {
	// Page structure
	PageMargin       string `yaml:"page_margin"`
	ContentMaxWidth  string `yaml:"content_max_width"`
	SectionSpacing   string `yaml:"section_spacing"`
	ElementSpacing   string `yaml:"element_spacing"`
	LineHeight       string `yaml:"line_height"`
	LineHeightTight  string `yaml:"line_height_tight"`
	
	// Border radius
	BorderRadius      string `yaml:"border_radius"`
	BorderRadiusSmall string `yaml:"border_radius_small"`
	BorderRadiusLarge string `yaml:"border_radius_large"`
	
	// Shadows
	ShadowSmall  string `yaml:"shadow_small"`
	ShadowMedium string `yaml:"shadow_medium"`
	ShadowLarge  string `yaml:"shadow_large"`
}

// TableStyle defines modern table appearance
type TableStyle struct {
	BorderWidth         string `yaml:"border_width"`
	CellPadding         string `yaml:"cell_padding"`
	CellPaddingCompact  string `yaml:"cell_padding_compact"`
	HeaderFontWeight    string `yaml:"header_font_weight"`
	RowHoverColor       string `yaml:"row_hover_color"`
}

// LogoConfig defines logo display settings
type LogoConfig struct {
	MaxWidth  string `yaml:"max_width"`
	MaxHeight string `yaml:"max_height"`
	Position  string `yaml:"position"`
}

// InvoiceStyle defines invoice-specific styling
type InvoiceStyle struct {
	HeaderBackground string `yaml:"header_background"`
	HeaderTextColor  string `yaml:"header_text_color"`
	NumberHighlight  string `yaml:"number_highlight"`
	StatusPaid       string `yaml:"status_paid"`
	StatusUnpaid     string `yaml:"status_unpaid"`
	StatusOverdue    string `yaml:"status_overdue"`
}

// LoadTheme loads a theme from a YAML file
func LoadTheme(themeName string) (*Theme, error) {
	themeFile := fmt.Sprintf("themes/%s.yaml", themeName)
	
	data, err := os.ReadFile(themeFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read theme file %s: %w", themeFile, err)
	}

	var theme Theme
	if err := yaml.Unmarshal(data, &theme); err != nil {
		return nil, fmt.Errorf("failed to parse theme YAML: %w", err)
	}

	return &theme, nil
}

// GetAvailableThemes returns a list of available theme names
func GetAvailableThemes() []string {
	return []string{"professional", "modern", "minimal"}
}

// ValidateTheme checks if a theme name is valid
func ValidateTheme(themeName string) error {
	availableThemes := GetAvailableThemes()
	for _, theme := range availableThemes {
		if theme == themeName {
			return nil
		}
	}
	return fmt.Errorf("theme '%s' not found. Available themes: %v", themeName, availableThemes)
}