.PHONY: help build clean test fmt fix run

help:
	@echo "Available commands:"
	@echo "  help   - Show this help message"
	@echo "  build  - Build the project"
	@echo "  test   - Run tests"
	@echo "  fmt    - Format Go code"
	@echo "  fix    - Format Go code (alias for fmt)"
	@echo "  run    - Run the demo"
	@echo "  clean  - Clean build artifacts"

build:
	go build ./...

test:
	go test ./...

fmt:
	go fmt ./...

fix: fmt

run:
	go run main.go

clean:
	go clean
	rm -rf embeddings_cache/
