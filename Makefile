.PHONY: test test-verbose build run clean deps coverage lint examples docker docker-run

# Default target
all: build

# Build the application
build:
	go build -v ./...

# Run tests
test:
	go test -v ./tests/...

# Run tests with verbose output
test-verbose:
	go test -v -cover ./tests/...

# Run the application
run:
	go run ./examples/basic/main.go

# Clean build artifacts
clean:
	go clean
	rm -f django-go
	rm -f coverage.out
	rm -f coverage.html

# Install dependencies
deps:
	go mod tidy
	go mod download

# Generate test coverage report
coverage:
	go test -coverprofile=coverage.out ./tests/...
	go tool cover -html=coverage.out -o coverage.html

# Run linting
lint:
	golangci-lint run ./...

# Build and run examples
examples:
	go run ./examples/basic/main.go
	go run ./examples/admin/main.go

# Build Docker image
docker:
	docker build -t django-go .

# Run Docker container
docker-run:
	docker run -p 8000:8000 django-go
