package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cognizhi/ragtest/ingestion-cli/client"
	"github.com/spf13/cobra"
)

var (
	exportReportID  string
	exportName      string
	exportOutputDir string
)

var exportReportCmd = &cobra.Command{
	Use:   "export-report",
	Short: "Download a Report's content and save it to a local file",
	Long: `Download the rendered content of a Report from the Reporting Service
(java-2) and write it to a file on disk.

The file is written into the output directory (default ./reports). Use --name
to control the output file name; by default the report ID is used.

Example:
  ingestion-cli export-report --report-id rpt-3001
  ingestion-cli export-report --report-id rpt-3001 --name q3-summary.json --output-dir /var/exports`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := client.Config{
			Java1BaseURL: java1URL,
			Java2BaseURL: java2URL,
		}

		if exportReportID == "" {
			return fmt.Errorf("--report-id is required")
		}

		data, err := client.FetchReportContent(cfg, exportReportID)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error fetching report:", err)
			os.Exit(1)
		}

		name := exportName
		if name == "" {
			name = exportReportID + ".json"
		}

		if err := os.MkdirAll(exportOutputDir, 0755); err != nil {
			fmt.Fprintln(os.Stderr, "Error preparing output directory:", err)
			os.Exit(1)
		}

		dest := filepath.Join(exportOutputDir, name)
		if err := os.WriteFile(dest, data, 0644); err != nil {
			fmt.Fprintln(os.Stderr, "Error writing report:", err)
			os.Exit(1)
		}

		fmt.Printf("Report %s written to %s (%d bytes)\n", exportReportID, dest, len(data))
		return nil
	},
}

func init() {
	exportReportCmd.Flags().StringVar(&exportReportID, "report-id", "", "Report ID to export (required)")
	exportReportCmd.Flags().StringVar(&exportName, "name", "", "Output file name (default: <report-id>.json)")
	exportReportCmd.Flags().StringVar(&exportOutputDir, "output-dir", "reports", "Directory to write the report into")
	rootCmd.AddCommand(exportReportCmd)
}
