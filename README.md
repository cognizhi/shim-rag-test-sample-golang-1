# shim-rag-test-sample-golang-1 — Operations CLI

## Project Overview

This is the **operator-facing CLI tool** in the multi-repository enterprise
RAG test environment. It is a Go command-line application that interacts with
the Document Ingestion API (`java-1`) and the Reporting Service (`java-2`) to
enable document creation, ingestion job management, and report retrieval.

---

## Repository Role in the Ecosystem

| Repository | Relationship |
|---|---|
| `java-1` (Ingestion API) | Primary target; all document and job commands call java-1 |
| `java-2` (Reporting Service) | Report retrieval via `get-report` |
| `python-1` (Seeder/Utility) | Seeds data before CLI-based operations; shares same payload shapes |
| `react-web-1` (Dashboard) | Documents and explains this CLI's role in the workflow |

---

## Domain Concepts

This CLI uses the full shared domain vocabulary:

| Term | CLI Usage |
|---|---|
| `Document` | Created via `create-document`; listed via `list-documents` |
| `DocumentSource` | Specified as `--source` flag when creating a document |
| `IngestionJob` | Submitted via `submit-job`; queried via `job-status` |
| `ProcessingStatus` | Shown in `job-status` output: PENDING, RUNNING, COMPLETED, FAILED |
| `Report` | Retrieved from java-2 via `get-report` |

---

## Local Setup

### Prerequisites

- Go 1.22+

### Build

```bash
go build -o ingestion-cli .
```

### Run Tests

```bash
go test ./...
```

---

## Commands

```
create-document   Create a Document in java-1
list-documents    List all Documents from java-1
submit-job        Submit an IngestionJob to java-1
job-status        Get IngestionJob ProcessingStatus from java-1
get-report        Retrieve a Report from java-2
```

---

## Example Commands

```bash
# Create a document
./ingestion-cli create-document \
  --title "Quarterly Risk Summary" \
  --source src-hr-shared-drive \
  --tag finance --tag rag-test --tag baseline \
  --version 1.0 \
  --content-type application/pdf

# Submit an ingestion job
./ingestion-cli submit-job --document-id doc-1001

# Check job status (ingestion timeline)
./ingestion-cli job-status --job-id job-2001

# List all documents
./ingestion-cli list-documents

# Get a report from java-2
./ingestion-cli get-report --report-id rpt-3001
```

---

## Service Configuration

By default the CLI targets:
- **java-1**: `http://localhost:8081`
- **java-2**: `http://localhost:8082`

Override via environment variables or flags:

```bash
export JAVA1_URL=http://custom-host:8081
export JAVA2_URL=http://custom-host:8082

# Or per-command:
./ingestion-cli list-documents --java1-url http://remote:8081
```

---

## Key Folders and Files

```
main.go                         — Entry point
cmd/
  root.go                       — Root command and config
  document.go                   — create-document, list-documents
  job.go                        — submit-job, job-status
  report.go                     — get-report
client/
  client.go                     — HTTP client for java-1 and java-2
  client_test.go                — Unit tests with mock HTTP servers
docs/
  jobs.md                       — Baseline job reference (renamed in v1.1.0)
  integration-walkthrough.md    — End-to-end local workflow
examples/
  workflow.sh                   — Sample shell workflow
```

---

## Baseline vs Branch-Only Features

| Feature | Branch | Status on `main` |
|---|---|---|
| Baseline CRUD + job management | `main` | Available |
| `search-documents` command | `feature/metadata-search` | Not available |
| `retry-job` command | `feature/metadata-search` | Not available |

---

## Version History

| Tag | Notes |
|---|---|
| `v1.0.0-baseline` | Initial CLI with all baseline commands; `docs/jobs.md` present |
| `v1.1.0` | `docs/jobs.md` renamed to `docs/ingestion-jobs.md` |
