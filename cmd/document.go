package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/cognizhi/ragtest/ingestion-cli/client"
	"github.com/spf13/cobra"
)

var (
	docTitle       string
	docSource      string
	docTags        []string
	docVersion     string
	docContentType string
)

var createDocumentCmd = &cobra.Command{
	Use:   "create-document",
	Short: "Create a new Document in the Document Ingestion API",
	Long: `Create a new Document record in the Document Ingestion API (java-1).

A Document is the primary domain entity in the ingestion ecosystem. After
creation, submit an IngestionJob using the submit-job command.

The document ID is auto-generated unless provided via the payload.

Example:
  ingestion-cli create-document \
    --title "Quarterly Risk Summary" \
    --source src-hr-shared-drive \
    --tag finance --tag rag-test \
    --version 1.0 \
    --content-type application/pdf`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := client.Config{
			Java1BaseURL: java1URL,
			Java2BaseURL: java2URL,
		}

		if docTitle == "" {
			return fmt.Errorf("--title is required")
		}
		if docSource == "" {
			return fmt.Errorf("--source is required")
		}

		req := client.CreateDocumentRequest{
			Title:       docTitle,
			SourceID:    docSource,
			Tags:        docTags,
			Version:     docVersion,
			ContentType: docContentType,
		}

		doc, err := client.CreateDocument(cfg, req)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error creating document:", err)
			os.Exit(1)
		}

		out, _ := json.MarshalIndent(doc, "", "  ")
		fmt.Println(string(out))
		return nil
	},
}

var listDocumentsCmd = &cobra.Command{
	Use:   "list-documents",
	Short: "List all Documents in the Document Ingestion API",
	Long: `List all Document records from the Document Ingestion API (java-1).

Example:
  ingestion-cli list-documents`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := client.Config{
			Java1BaseURL: java1URL,
			Java2BaseURL: java2URL,
		}

		docs, err := client.ListDocuments(cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error listing documents:", err)
			os.Exit(1)
		}

		if len(docs) == 0 {
			fmt.Println("No documents found.")
			return nil
		}

		fmt.Printf("%-15s %-40s %-25s %s\n", "ID", "TITLE", "SOURCE", "TAGS")
		fmt.Println(strings.Repeat("-", 100))
		for _, d := range docs {
			tags := strings.Join(d.Tags, ", ")
			fmt.Printf("%-15s %-40s %-25s %s\n", d.ID, truncate(d.Title, 38), d.SourceID, tags)
		}
		return nil
	},
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func init() {
	createDocumentCmd.Flags().StringVar(&docTitle, "title", "", "Document title (required)")
	createDocumentCmd.Flags().StringVar(&docSource, "source", "", "DocumentSource ID (required)")
	createDocumentCmd.Flags().StringArrayVar(&docTags, "tag", nil, "Tag to attach (repeatable)")
	createDocumentCmd.Flags().StringVar(&docVersion, "version", "1.0", "Document version")
	createDocumentCmd.Flags().StringVar(&docContentType, "content-type", "application/pdf", "Content MIME type")

	rootCmd.AddCommand(createDocumentCmd)
	rootCmd.AddCommand(listDocumentsCmd)
}
