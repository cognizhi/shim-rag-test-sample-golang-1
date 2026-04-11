package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/cognizhi/ragtest/ingestion-cli/client"
	"github.com/spf13/cobra"
)

var (
	jobDocumentID string
	jobRequestedBy string
	jobID         string
)

var submitJobCmd = &cobra.Command{
	Use:   "submit-job",
	Short: "Submit an IngestionJob for a Document",
	Long: `Submit an IngestionJob to the Document Ingestion API (java-1).

An IngestionJob is a processing request that tracks the document's journey
through the ingestion pipeline. The job's ProcessingStatus progresses from
PENDING → RUNNING → COMPLETED (or FAILED).

Example:
  ingestion-cli submit-job --document-id doc-1001
  ingestion-cli submit-job --document-id doc-1001 --requested-by system-seeder`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := client.Config{
			Java1BaseURL: java1URL,
			Java2BaseURL: java2URL,
		}

		if jobDocumentID == "" {
			return fmt.Errorf("--document-id is required")
		}

		job, err := client.SubmitIngestionJob(cfg, jobDocumentID, jobRequestedBy)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error submitting ingestion job:", err)
			os.Exit(1)
		}

		out, _ := json.MarshalIndent(job, "", "  ")
		fmt.Println(string(out))
		return nil
	},
}

var jobStatusCmd = &cobra.Command{
	Use:   "job-status",
	Short: "Get the ProcessingStatus of an IngestionJob",
	Long: `Retrieve the current state of an IngestionJob from the Document
Ingestion API (java-1).

ProcessingStatus values: PENDING, RUNNING, COMPLETED, FAILED

Example:
  ingestion-cli job-status --job-id job-2001`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := client.Config{
			Java1BaseURL: java1URL,
			Java2BaseURL: java2URL,
		}

		if jobID == "" {
			return fmt.Errorf("--job-id is required")
		}

		job, err := client.GetJobStatus(cfg, jobID)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error retrieving job status:", err)
			os.Exit(1)
		}

		fmt.Printf("Job ID:           %s\n", job.ID)
		fmt.Printf("Document ID:      %s\n", job.DocumentID)
		fmt.Printf("Requested By:     %s\n", job.RequestedBy)
		fmt.Printf("Processing Status: %s\n", job.ProcessingStatus)
		fmt.Printf("Submitted At:     %s\n", job.SubmittedAt)
		if job.CompletedAt != "" {
			fmt.Printf("Completed At:     %s\n", job.CompletedAt)
		}
		if job.ErrorMessage != "" {
			fmt.Printf("Error:            %s\n", job.ErrorMessage)
		}
		return nil
	},
}

func init() {
	submitJobCmd.Flags().StringVar(&jobDocumentID, "document-id", "", "Document ID to submit job for (required)")
	submitJobCmd.Flags().StringVar(&jobRequestedBy, "requested-by", "ingestion-cli", "Requester identity")

	jobStatusCmd.Flags().StringVar(&jobID, "job-id", "", "IngestionJob ID to query (required)")

	rootCmd.AddCommand(submitJobCmd)
	rootCmd.AddCommand(jobStatusCmd)
}
