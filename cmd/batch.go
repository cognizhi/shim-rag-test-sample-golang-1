package cmd

import (
	"fmt"
	"strings"

	"github.com/cognizhi/ragtest/ingestion-cli/client"
	"github.com/spf13/cobra"
)

var batchJobIDs []string

var batchStatusCmd = &cobra.Command{
	Use:   "batch-status",
	Short: "Query the ProcessingStatus of multiple IngestionJobs at once",
	Long: `Query the ProcessingStatus of several IngestionJobs from the Document
Ingestion API (java-1) in a single command.

Each job is polled concurrently, so checking a large batch of jobs after a
bulk submission is fast. Pass --job-id once per job you want to inspect.

ProcessingStatus values: PENDING, RUNNING, COMPLETED, FAILED

Example:
  ingestion-cli batch-status --job-id job-2001 --job-id job-2002 --job-id job-2003`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := client.Config{
			Java1BaseURL: java1URL,
			Java2BaseURL: java2URL,
		}

		if len(batchJobIDs) == 0 {
			return fmt.Errorf("at least one --job-id is required")
		}

		results := client.GetBatchJobStatus(cfg, batchJobIDs)

		fmt.Printf("%-20s %s\n", "JOB ID", "STATUS")
		fmt.Println(strings.Repeat("-", 40))
		for _, id := range batchJobIDs {
			fmt.Printf("%-20s %s\n", id, results[id])
		}
		return nil
	},
}

func init() {
	batchStatusCmd.Flags().StringArrayVar(&batchJobIDs, "job-id", nil, "IngestionJob ID to query (repeatable)")
	rootCmd.AddCommand(batchStatusCmd)
}
