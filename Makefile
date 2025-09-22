.PHONY: build test clean run fmt vet mod-tidy pprof swagger setup

# Variables
GO=go
BINARY_NAME=main
BINARY_UNIX=$(BINARY_NAME)_unix

# Build
build:
	$(GO) build -o $(BINARY_NAME) -v ./cmd

# Test
test:
	$(GO) test -v ./tests/...

# Clean
clean:
	$(GO) clean
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)

# Run
run:
	$(GO) run ./cmd

# Format
fmt:
	$(GO) fmt ./...

# Vet
vet:
	$(GO) vet ./...

# Tidy
mod-tidy:
	$(GO) mod tidy

# pprof
pprof:
	$(GO) tool pprof http://localhost:6060/debug/pprof/profile

# Swagger
swagger:
	swag init -g cmd/main.go

# Setup
setup:
	$(GO) mod download
	$(GO) mod tidy
