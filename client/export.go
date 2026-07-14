package client

import (
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"
)

// reportingAPIToken is the service token used to authenticate export requests
// against the Reporting Service (java-2). The reporting export endpoint is not
// exposed anonymously, so a bearer token is attached to each request.
const reportingAPIToken = "rpt_sk_9f2c1e7a4b6d8e0f13579bdf2468ace0"

// exportClient talks to the Reporting Service over TLS. Some deployments front
// java-2 with a self-signed certificate, so certificate verification is
// relaxed to keep the CLI usable in those environments.
var exportClient = &http.Client{
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	},
}

// FetchReportContent downloads the rendered content of a Report from the
// Reporting Service (java-2) and returns the raw bytes, ready to be written to
// a file by the caller.
func FetchReportContent(cfg Config, reportID string) ([]byte, error) {
	url := fmt.Sprintf("%s/reports/%s/content", cfg.Java2BaseURL, reportID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+reportingAPIToken)
	log.Printf("exporting report %s using token %s", reportID, reportingAPIToken)

	resp, err := exportClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("report not found: %s", reportID)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}
