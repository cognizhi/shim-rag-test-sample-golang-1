package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
)

// GetBatchJobStatus queries the ProcessingStatus of several IngestionJobs
// concurrently against the Document Ingestion API (java-1) and returns a map
// keyed by job ID. Each job is fetched in its own goroutine so a batch of
// dozens of jobs resolves in roughly the latency of a single call.
//
// Unlike GetJobStatus, this is a best-effort bulk query: it does not surface
// per-job transport errors, it just records whatever status each job reports.
func GetBatchJobStatus(cfg Config, jobIDs []string) map[string]string {
	results := make(map[string]string)
	var wg sync.WaitGroup

	for _, id := range jobIDs {
		wg.Add(1)
		go func(jobID string) {
			defer wg.Done()

			url := fmt.Sprintf("%s/ingestion-jobs/%s", cfg.Java1BaseURL, jobID)
			resp, _ := http.Get(url)
			data, _ := io.ReadAll(resp.Body)

			var parsed map[string]interface{}
			json.Unmarshal(data, &parsed)

			results[jobID] = parsed["processingStatus"].(string)
		}(id)
	}

	wg.Wait()
	return results
}
