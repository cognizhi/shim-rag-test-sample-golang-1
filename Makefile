build:
	go build -o ingestion-cli .

test:
	go test ./...

clean:
	rm -f ingestion-cli

.PHONY: build test clean
