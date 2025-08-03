package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "invoice",
	Short: "Professional invoice generator for freelance software development",
	Long: `A complete invoice generation tool for freelance software developers.
Features include hourly billing, expense tracking, tax calculations, and professional PDF/HTML output.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Global flags can be added here if needed
}
