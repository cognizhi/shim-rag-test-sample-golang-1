package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	java1URL string
	java2URL string
)

// rootCmd is the base command for the ingestion-cli tool.
var rootCmd = &cobra.Command{
	Use:   "ingestion-cli",
	Short: "Operations CLI for the Document Ingestion and Reporting ecosystem",
	Long: `ingestion-cli is the operator-facing command-line tool for the
multi-repository enterprise RAG test environment.

It provides commands to:
  - Create documents in the Document Ingestion API (java-1, port 8081)
  - Submit ingestion jobs and query their ProcessingStatus
  - List documents and retrieve their ingestion timeline
  - Fetch reports from the Reporting Service (java-2, port 8082)

Services:
  java-1 (Document Ingestion API): http://localhost:8081
  java-2 (Reporting Service):       http://localhost:8082

Environment variables:
  JAVA1_URL    Override the java-1 base URL
  JAVA2_URL    Override the java-2 base URL

All commands use the shared domain vocabulary:
  Document, DocumentSource, IngestionJob, ProcessingStatus, Report`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	java1Env := os.Getenv("JAVA1_URL")
	if java1Env == "" {
		java1Env = "http://localhost:8081"
	}
	java2Env := os.Getenv("JAVA2_URL")
	if java2Env == "" {
		java2Env = "http://localhost:8082"
	}

	rootCmd.PersistentFlags().StringVar(&java1URL, "java1-url", java1Env,
		"Base URL for the Document Ingestion API (java-1)")
	rootCmd.PersistentFlags().StringVar(&java2URL, "java2-url", java2Env,
		"Base URL for the Reporting Service (java-2)")
}
