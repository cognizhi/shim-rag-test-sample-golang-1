// ingestion-cli is the main entry point for the Operations CLI tool.
//
// This CLI is part of the multi-repository enterprise RAG test environment.
// It interacts with:
//   - shim-rag-test-sample-java-1 (Document Ingestion API, port 8081)
//   - shim-rag-test-sample-java-2 (Reporting Service, port 8082)
package main

import "github.com/cognizhi/ragtest/ingestion-cli/cmd"

func main() {
cmd.Execute()
}
