# Jobs — IngestionJob CLI Reference (Baseline)

> **Baseline label:** This document uses the term "jobs" for the CLI reference.
> It was later renamed to `docs/ingestion-jobs.md` to align with the updated
> terminology used in java-1, where "job history" became "ingestion timeline".

## Baseline CLI Commands for IngestionJob Operations

### submit-job

Submit an IngestionJob to the Document Ingestion API (java-1).

```bash
ingestion-cli submit-job --document-id doc-1001
ingestion-cli submit-job --document-id doc-1001 --requested-by system-seeder
```

### job-status

Get the current ProcessingStatus of an IngestionJob.

```bash
ingestion-cli job-status --job-id job-2001
```

Output:
```
Job ID:            job-2001
Document ID:       doc-1001
Requested By:      system-seeder
Processing Status: COMPLETED
Submitted At:      2024-01-15T10:00:00Z
Completed At:      2024-01-15T10:00:02Z
```

## ProcessingStatus Values

| Status | Meaning |
|---|---|
| `PENDING` | Job submitted, not yet started |
| `RUNNING` | Job is being processed |
| `COMPLETED` | Job finished successfully |
| `FAILED` | Job encountered an error |

## Notes

- `submit-job` maps to `POST /documents/{id}/ingestion-jobs` on java-1.
- `job-status` maps to `GET /ingestion-jobs/{id}` on java-1.
- See `docs/integration-walkthrough.md` for the full end-to-end workflow.
