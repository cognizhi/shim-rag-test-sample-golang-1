#!/usr/bin/env bash
# Sample workflow demonstrating the ingestion-cli end-to-end.
# Requires java-1 running on :8081 and java-2 on :8082.
# Build first: go build -o ingestion-cli .

set -e

echo "=== Step 1: Create a Document ==="
./ingestion-cli create-document \
  --title "Quarterly Risk Summary" \
  --source src-hr-shared-drive \
  --tag finance --tag rag-test --tag baseline \
  --version 1.0 \
  --content-type application/pdf

echo ""
echo "=== Step 2: List Documents ==="
./ingestion-cli list-documents

echo ""
echo "=== Step 3: Submit IngestionJob (replace doc-1001 with your document ID) ==="
./ingestion-cli submit-job --document-id doc-1001 --requested-by system-seeder

echo ""
echo "=== Step 4: Check Job Status (replace job-2001 with your job ID) ==="
./ingestion-cli job-status --job-id job-2001

echo ""
echo "=== Done. To retrieve a report, first generate one via java-2, then: ==="
echo "./ingestion-cli get-report --report-id <report-id>"
