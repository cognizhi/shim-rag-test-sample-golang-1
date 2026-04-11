// Package client provides HTTP client functions for communicating with the
// Document Ingestion API (java-1, port 8081) and the Reporting Service
// (java-2, port 8082).
//
// The client maps CLI commands to REST API calls using the shared domain
// vocabulary: Document, IngestionJob, ProcessingStatus, Report.
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Config holds the service endpoint configuration.
type Config struct {
	Java1BaseURL string // Document Ingestion API (default: http://localhost:8081)
	Java2BaseURL string // Reporting / Validation Service (default: http://localhost:8082)
}

// DefaultConfig returns the default service URLs.
func DefaultConfig() Config {
	return Config{
		Java1BaseURL: "http://localhost:8081",
		Java2BaseURL: "http://localhost:8082",
	}
}

var httpClient = &http.Client{Timeout: 30 * time.Second}

func doRequest(method, url string, body interface{}) ([]byte, int, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(data)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, 0, fmt.Errorf("create request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read response: %w", err)
	}
	return respBody, resp.StatusCode, nil
}

// Document represents a Document from the ingestion domain.
type Document struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	SourceID    string            `json:"sourceId"`
	Tags        []string          `json:"tags"`
	Version     string            `json:"version"`
	ContentType string            `json:"contentType"`
	CreatedAt   string            `json:"createdAt"`
	UpdatedAt   string            `json:"updatedAt"`
	Metadata    map[string]string `json:"metadata"`
}

// IngestionJob represents a job in the ingestion pipeline.
type IngestionJob struct {
	ID               string `json:"id"`
	DocumentID       string `json:"documentId"`
	RequestedBy      string `json:"requestedBy"`
	ProcessingStatus string `json:"processingStatus"`
	SubmittedAt      string `json:"submittedAt"`
	StartedAt        string `json:"startedAt"`
	CompletedAt      string `json:"completedAt"`
	ErrorMessage     string `json:"errorMessage"`
}

// Report represents a generated report from java-2.
type Report struct {
	ID            string                   `json:"id"`
	Type          string                   `json:"type"`
	GeneratedAt   string                   `json:"generatedAt"`
	DocumentCount int                      `json:"documentCount"`
	JobCount      int                      `json:"jobCount"`
	Summary       string                   `json:"summary"`
	Entries       []map[string]interface{} `json:"entries"`
}

// CreateDocumentRequest is the payload for POST /documents.
type CreateDocumentRequest struct {
	ID          string            `json:"id,omitempty"`
	Title       string            `json:"title"`
	SourceID    string            `json:"sourceId"`
	Tags        []string          `json:"tags,omitempty"`
	Version     string            `json:"version,omitempty"`
	ContentType string            `json:"contentType,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// CreateDocument calls POST /documents on java-1.
func CreateDocument(cfg Config, req CreateDocumentRequest) (*Document, error) {
	body, status, err := doRequest("POST", cfg.Java1BaseURL+"/documents", req)
	if err != nil {
		return nil, err
	}
	if status != 201 {
		return nil, fmt.Errorf("unexpected status %d: %s", status, string(body))
	}
	var doc Document
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return &doc, nil
}

// ListDocuments calls GET /documents on java-1.
func ListDocuments(cfg Config) ([]Document, error) {
	body, status, err := doRequest("GET", cfg.Java1BaseURL+"/documents", nil)
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, fmt.Errorf("unexpected status %d: %s", status, string(body))
	}
	var docs []Document
	if err := json.Unmarshal(body, &docs); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return docs, nil
}

// SubmitIngestionJob calls POST /documents/{id}/ingestion-jobs on java-1.
func SubmitIngestionJob(cfg Config, documentID, requestedBy string) (*IngestionJob, error) {
	payload := map[string]string{"requestedBy": requestedBy}
	body, status, err := doRequest("POST",
		fmt.Sprintf("%s/documents/%s/ingestion-jobs", cfg.Java1BaseURL, documentID),
		payload)
	if err != nil {
		return nil, err
	}
	if status != 201 {
		return nil, fmt.Errorf("unexpected status %d: %s", status, string(body))
	}
	var job IngestionJob
	if err := json.Unmarshal(body, &job); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return &job, nil
}

// GetJobStatus calls GET /ingestion-jobs/{id} on java-1.
func GetJobStatus(cfg Config, jobID string) (*IngestionJob, error) {
	body, status, err := doRequest("GET",
		fmt.Sprintf("%s/ingestion-jobs/%s", cfg.Java1BaseURL, jobID), nil)
	if err != nil {
		return nil, err
	}
	if status == 404 {
		return nil, fmt.Errorf("job not found: %s", jobID)
	}
	if status != 200 {
		return nil, fmt.Errorf("unexpected status %d: %s", status, string(body))
	}
	var job IngestionJob
	if err := json.Unmarshal(body, &job); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return &job, nil
}

// GetReport calls GET /reports/{id} on java-2.
func GetReport(cfg Config, reportID string) (*Report, error) {
	body, status, err := doRequest("GET",
		fmt.Sprintf("%s/reports/%s", cfg.Java2BaseURL, reportID), nil)
	if err != nil {
		return nil, err
	}
	if status == 404 {
		return nil, fmt.Errorf("report not found: %s", reportID)
	}
	if status != 200 {
		return nil, fmt.Errorf("unexpected status %d: %s", status, string(body))
	}
	var report Report
	if err := json.Unmarshal(body, &report); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return &report, nil
}
