.PHONY: build run test clean docker-build docker-run

# Build binary
build:
	go build -ldflags="-s -w" -o kinescope-mcp-server ./cmd/server

# Run server
run: build
	./kinescope-mcp-server

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -f kinescope-mcp-server

# Build Docker image
docker-build:
	docker build -t kinescope-mcp-server:latest .

# Run Docker container
docker-run:
	docker run -d -p 3000:3000 --name kinescope-mcp-server kinescope-mcp-server:latest

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Download dependencies
deps:
	go mod download
	go mod tidy
