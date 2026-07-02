
APP=opcua-recorder
ENTRYPOINT=./cmd/$(APP)/main.go
OUTPUT_DIR=./bin
APP_EXECUTABLE=$(OUTPUT_DIR)/$(APP)
SHELL := /bin/bash # Use bash syntax

# Detect operating system
ifeq ($(OS),Windows_NT)
    # Windows (DOS / PowerShell)
    MKDIR = mkdir $(subst /,\\,$1)
	RM_DIR  = rmdir $(subst /,\\,$1) -r
else
    # Unix/Linux/Mac (Bash)
    MKDIR = mkdir -p $1
	RM_DIR  = rm -rf $1
endif

.PHONY: check-quality
check-quality: lint fmt vet

.PHONY: lint
lint:
	golangci-lint run --enable-all

.PHONY: vet
vet:
	$(info Running the go vet command to check for code issues)
	@go vet ./...

.PHONY: fmt
fmt:
	$(info Running the go fmt command to format the code)
	@go fmt ./...

.PHONY: tidy
tidy:
	$(info Running the go mod tidy command to clean up dependencies)
	@go mod tidy -v

.PHONY: test
test: tidy
	$(info Running the go test command to execute tests)
	go test -v ./... -coverprofile=coverage.out -json > report.json

.PHONY: coverage
coverage: test
	$(info Generating HTML coverage report)
	go tool cover -html=coverage.out

.PHONY: build
build: clean
	$(info Building the application)
	$(MKDIR, $(OUTPUT_DIR))
	go build -o $(APP_EXECUTABLE) $(ENTRYPOINT)
	$(info Build completed. Executable created at $(APP_EXECUTABLE))

.PHONY: run
run:
	$(info Running the application)
	@go run $(ENTRYPOINT)

.PHONY: run-dev
run-dev:
	$(info Running the application in development mode with live reload)
	@air

.PHONY: clean
clean:
	$(info Cleaning up build artifacts and temporary files)
	@go clean
	$(RM_DIR, $(OUTPUT_DIR))

.PHONY: all
all: check-quality test build

.PHONY: help
## Help
help: ## Show this help.
	@echo ''
	@echo 'Usage:'
	@echo '  ${YELLOW}make${RESET} ${GREEN}<target>${RESET}'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} { \
		if (/^[a-zA-Z_-]+:.*?##.*$$/) {printf "    ${YELLOW}%-20s${GREEN}%s${RESET}\n", $$1, $$2} \
		else if (/^## .*$$/) {printf "  ${CYAN}%s${RESET}\n", substr($$1,4)} \
		}' $(MAKEFILE_LIST)