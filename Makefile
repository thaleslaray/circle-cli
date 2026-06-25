.PHONY: build test lint install clean

build:
	go build -o bin/circle-cli ./cmd/circle-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/circle-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/circle-cli-mcp ./cmd/circle-cli-mcp

install-mcp:
	go install ./cmd/circle-cli-mcp

build-all: build build-mcp
