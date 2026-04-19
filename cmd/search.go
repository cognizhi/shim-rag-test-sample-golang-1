package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/cognizhi/ragtest/ingestion-cli/client"
	"github.com/spf13/cobra"
)

var (
	searchTag      string
	searchSourceID string
)

// searchDocumentsCmd is BRANCH-ONLY: feature/metadata-search
// This command does NOT exist on main or v1.0.0-baseline.
// It maps to the branch-only GET /documents/search endpoint in java-1.
var searchDocumentsCmd = &cobra.Command{
	Use:   "search-documents",
	Short: "Search Documents by tag or source (branch-only: feature/metadata-search)",
	Long: `Search Documents in the Document Ingestion API using metadata filters.

BRANCH-ONLY: This command exists only on feature/metadata-search.
It calls the branch-only GET /documents/search endpoint in java-1.

On main, this command is not available and the endpoint does not exist.

Example:
  ingestion-cli search-documents --tag finance
  ingestion-cli search-documents --source src-hr-shared-drive
  ingestion-cli search-documents --tag rag-test --source src-legal-archive`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := client.Config{
			Java1BaseURL: java1URL,
			Java2BaseURL: java2URL,
		}

		if searchTag == "" && searchSourceID == "" {
			return fmt.Errorf("at least one of --tag or --source is required")
		}

		docs, err := client.SearchDocuments(cfg, searchTag, searchSourceID)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error searching documents:", err)
			os.Exit(1)
		}

		if len(docs) == 0 {
			fmt.Println("No documents matched the search criteria.")
			return nil
		}

		out, _ := json.MarshalIndent(docs, "", "  ")
		fmt.Println(string(out))
		return nil
	},
}

func init() {
	searchDocumentsCmd.Flags().StringVar(&searchTag, "tag", "", "Filter by tag")
	searchDocumentsCmd.Flags().StringVar(&searchSourceID, "source", "", "Filter by DocumentSource ID")
	rootCmd.AddCommand(searchDocumentsCmd)
}
