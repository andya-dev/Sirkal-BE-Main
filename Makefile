# ==============================
# Project Configuration
# ==============================
APP_NAME := myapp
CMD_DIR  := cmd
MAIN     := $(CMD_DIR)/main.go
BIN_DIR  := bin
BINARY   := $(BIN_DIR)/$(APP_NAME)

GO := go

# Detect OS
ifeq ($(OS),Windows_NT)
	RM = powershell -Command "Remove-Item -Recurse -Force -ErrorAction SilentlyContinue"
	MKDIR = powershell -Command "New-Item -ItemType Directory -Force"
	EXT = .exe
else
	RM = rm -rf
	MKDIR = mkdir -p
	EXT =
endif

BINARY := $(BINARY)$(EXT)

# ==============================
# Help
# ==============================
.PHONY: help
help:
	@echo "Available commands:"
	@echo "  make run        -> Run application"
	@echo "  make build      -> Build binary"
	@echo "  make test       -> Run tests"
	@echo "  make test-cover -> Run tests with coverage"
	@echo "  make fmt        -> Format code"
	@echo "  make vet        -> Run go vet"
	@echo "  make tidy       -> go mod tidy"
	@echo "  make deps       -> Download dependencies"
	@echo "  make clean      -> Remove build artifacts"

# ==============================
# Run
# ==============================
.PHONY: run
run:
	go build -o bin/myapp.exe cmd/main.go
	./bin/myapp.exe


# ==============================
# Build
# ==============================
.PHONY: build
build:
	@echo Building $(APP_NAME)...
	$(MKDIR) $(BIN_DIR)
	$(GO) build -o $(BINARY) $(MAIN)
	@echo Binary created: $(BINARY)

# ==============================
# Test
# ==============================
.PHONY: test
test:
	@echo Running tests...
	$(GO) test ./... -count=1

.PHONY: test-cover
test-cover:
	@echo Running tests with coverage...
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -func=coverage.out

# ==============================
# Code Quality
# ==============================
.PHONY: fmt
fmt:
	@echo Formatting code...
	$(GO) fmt ./...

.PHONY: vet
vet:
	@echo Running go vet...
	$(GO) vet ./...

# ==============================
# Dependencies
# ==============================
.PHONY: tidy
tidy:
	@echo Tidying modules...
	$(GO) mod tidy

.PHONY: deps
deps:
	@echo Downloading dependencies...
	$(GO) mod download

# ==============================
# Cleanup
# ==============================
.PHONY: clean
clean:
	@echo Cleaning build artifacts...
	$(RM) $(BIN_DIR)
	$(RM) coverage.out
