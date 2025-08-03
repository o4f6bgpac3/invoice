package config

import (
	"fmt"
)

// CurrencyInfo represents currency formatting information
type CurrencyInfo struct {
	Code   string
	Symbol string
	Position string // "before" or "after"
}

// SupportedCurrencies defines the currencies supported by the invoice generator
var SupportedCurrencies = map[string]CurrencyInfo{
	"GBP": {Code: "GBP", Symbol: "£", Position: "before"},
	"USD": {Code: "USD", Symbol: "$", Position: "before"},
	"EUR": {Code: "EUR", Symbol: "€", Position: "before"},
	"CAD": {Code: "CAD", Symbol: "C$", Position: "before"},
	"AUD": {Code: "AUD", Symbol: "A$", Position: "before"},
}

// FormatCurrency formats an amount according to the specified currency
func FormatCurrency(amount float64, currencyCode string) string {
	currency, exists := SupportedCurrencies[currencyCode]
	if !exists {
		// Fallback to GBP if currency not supported
		currency = SupportedCurrencies["GBP"]
	}

	formattedAmount := fmt.Sprintf("%.2f", amount)
	
	if currency.Position == "before" {
		return fmt.Sprintf("%s%s", currency.Symbol, formattedAmount)
	}
	return fmt.Sprintf("%s %s", formattedAmount, currency.Symbol)
}

// GetCurrencySymbol returns the symbol for a given currency code
func GetCurrencySymbol(currencyCode string) string {
	if currency, exists := SupportedCurrencies[currencyCode]; exists {
		return currency.Symbol
	}
	return SupportedCurrencies["GBP"].Symbol // Default to GBP
}

// ValidateCurrency checks if a currency code is supported
func ValidateCurrency(currencyCode string) error {
	if _, exists := SupportedCurrencies[currencyCode]; !exists {
		return fmt.Errorf("unsupported currency: %s", currencyCode)
	}
	return nil
}