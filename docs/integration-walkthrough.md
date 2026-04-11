# Integration Walkthrough — ingestion-cli

## Full Local Workflow

This walkthrough demonstrates the end-to-end document ingestion workflow using
the CLI. It requires both java-1 (port 8081) and java-2 (port 8082) to be running.

## Prerequisites

1. Start java-1:
   ```bash
   cd ../shim-rag-test-sample-java-1
   ./mvnw spring-boot:run
   ```

2. Start java-2:
   ```bash
   cd ../shim-rag-test-sample-java-2
   ./mvnw spring-boot:run
   ```

3. Build the CLI:
   ```bash
   cd ../shim-rag-test-sample-golang-1
   go build -o ingestion-cli .
   ```

## Step 1: Create a Document

```bash
./ingestion-cli create-document \
  --title "Quarterly Risk Summary" \
  --source src-hr-shared-drive \
  --tag finance \
  --tag rag-test \
  --tag baseline \
  --version 1.0 \
  --content-type application/pdf
```

Note the returned `id` (e.g., `doc-1001`).

## Step 2: List Documents

```bash
./ingestion-cli list-documents
```

## Step 3: Submit an IngestionJob

```bash
./ingestion-cli submit-job --document-id doc-1001 --requested-by system-seeder
```

Note the returned job `id` (e.g., `job-2001`).

## Step 4: Check Job Status

```bash
./ingestion-cli job-status --job-id job-2001
```

The `processingStatus` should show `COMPLETED` in this test environment.

## Step 5: Get a Report (from java-2)

First, generate a report using the java-2 API directly (or via python-1):
```bash
curl -X POST http://localhost:8082/report-requests \
  -H "Content-Type: application/json" \
  -d '{"reportType": "INGESTION_SUMMARY"}'
```

Then retrieve it via CLI:
```bash
./ingestion-cli get-report --report-id rpt-<id-from-above>
```

## Cross-Repository Context

| Step | CLI Command | Service | API Endpoint |
|---|---|---|---|
| Create document | `create-document` | java-1 | `POST /documents` |
| List documents | `list-documents` | java-1 | `GET /documents` |
| Submit job | `submit-job` | java-1 | `POST /documents/{id}/ingestion-jobs` |
| Check status | `job-status` | java-1 | `GET /ingestion-jobs/{id}` |
| Get report | `get-report` | java-2 | `GET /reports/{id}` |
