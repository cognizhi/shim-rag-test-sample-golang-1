package client_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cognizhi/ragtest/ingestion-cli/client"
)

func TestCreateDocument(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/documents" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		w.Write([]byte(`{
			"id": "doc-1001",
			"title": "Quarterly Risk Summary",
			"sourceId": "src-hr-shared-drive",
			"tags": ["finance", "rag-test", "baseline"],
			"version": "1.0",
			"contentType": "application/pdf"
		}`))
	}))
	defer ts.Close()

	cfg := client.Config{Java1BaseURL: ts.URL, Java2BaseURL: "http://unused"}
	doc, err := client.CreateDocument(cfg, client.CreateDocumentRequest{
		Title:    "Quarterly Risk Summary",
		SourceID: "src-hr-shared-drive",
		Tags:     []string{"finance", "rag-test", "baseline"},
		Version:  "1.0",
	})
	if err != nil {
		t.Fatalf("CreateDocument failed: %v", err)
	}
	if doc.ID != "doc-1001" {
		t.Errorf("expected doc-1001, got %s", doc.ID)
	}
	if doc.Title != "Quarterly Risk Summary" {
		t.Errorf("unexpected title: %s", doc.Title)
	}
}

func TestListDocuments(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte(`[{"id":"doc-1001","title":"Quarterly Risk Summary","sourceId":"src-hr-shared-drive"}]`))
	}))
	defer ts.Close()

	cfg := client.Config{Java1BaseURL: ts.URL}
	docs, err := client.ListDocuments(cfg)
	if err != nil {
		t.Fatalf("ListDocuments failed: %v", err)
	}
	if len(docs) != 1 {
		t.Errorf("expected 1 document, got %d", len(docs))
	}
}

func TestSubmitIngestionJob(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "ingestion-jobs") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		resp := client.IngestionJob{
			ID:               "job-2001",
			DocumentID:       "doc-1001",
			RequestedBy:      "system-seeder",
			ProcessingStatus: "COMPLETED",
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	cfg := client.Config{Java1BaseURL: ts.URL}
	job, err := client.SubmitIngestionJob(cfg, "doc-1001", "system-seeder")
	if err != nil {
		t.Fatalf("SubmitIngestionJob failed: %v", err)
	}
	if job.ProcessingStatus != "COMPLETED" {
		t.Errorf("expected COMPLETED, got %s", job.ProcessingStatus)
	}
}

func TestGetJobStatus(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte(`{"id":"job-2001","documentId":"doc-1001","processingStatus":"COMPLETED"}`))
	}))
	defer ts.Close()

	cfg := client.Config{Java1BaseURL: ts.URL}
	job, err := client.GetJobStatus(cfg, "job-2001")
	if err != nil {
		t.Fatalf("GetJobStatus failed: %v", err)
	}
	if job.ProcessingStatus != "COMPLETED" {
		t.Errorf("expected COMPLETED, got %s", job.ProcessingStatus)
	}
}
