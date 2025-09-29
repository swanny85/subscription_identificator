# Makefile for Subscription Identificator

BINARY_NAME=subscription_identificator
BINARY_MAC=$(BINARY_NAME)
BINARY_MAC_UNIVERSAL=$(BINARY_NAME)_universal

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build flags
LDFLAGS=-ldflags "-s -w"

all: build

build: build-mac

build-mac:
	@echo "Building for macOS (current architecture)..."
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_MAC) .
	@echo "Making binary executable..."
	chmod +x $(BINARY_MAC)
	@echo "Build complete: $(BINARY_MAC)"

build-mac-amd64:
	@echo "Building for macOS (Intel)..."
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)_amd64 .
	chmod +x $(BINARY_NAME)_amd64

build-mac-arm64:
	@echo "Building for macOS (Apple Silicon)..."
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)_arm64 .
	chmod +x $(BINARY_NAME)_arm64

build-mac-universal: build-mac-amd64 build-mac-arm64
	@echo "Creating universal binary..."
	lipo -create -output $(BINARY_MAC_UNIVERSAL) $(BINARY_NAME)_amd64 $(BINARY_NAME)_arm64
	chmod +x $(BINARY_MAC_UNIVERSAL)
	rm $(BINARY_NAME)_amd64 $(BINARY_NAME)_arm64
	@echo "Universal binary created: $(BINARY_MAC_UNIVERSAL)"

clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -f $(BINARY_MAC)
	rm -f $(BINARY_MAC_UNIVERSAL)
	rm -f $(BINARY_NAME)_amd64
	rm -f $(BINARY_NAME)_arm64

deps:
	@echo "Installing dependencies..."
	$(GOGET) github.com/xuri/excelize/v2
	$(GOGET) github.com/PuerkitoBio/goquery
	$(GOGET) github.com/charmbracelet/bubbletea
	$(GOGET) github.com/charmbracelet/bubbles
	$(GOGET) github.com/charmbracelet/lipgloss
	$(GOMOD) tidy

run:
	@echo "Running application..."
	$(GOCMD) run .

test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

.PHONY: all build build-mac build-mac-amd64 build-mac-arm64 build-mac-universal clean deps run test