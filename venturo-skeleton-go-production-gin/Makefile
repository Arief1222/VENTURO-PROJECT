# WizHub Backend Core - Makefile

# Include .env if exists (for database migration)
-include .env
export

# Migration commands - Feature-based migrations for microservices readiness
.PHONY: migrate-up migrate-down migrate-create migrate-force migrate-version migrate-list migrate-feature-up migrate-feature-down migrate-feature-create

migrate-up:
	@echo "Running migrations for all features..."
	@./scripts/migrate.sh up

migrate-down:
	@echo "Rolling back migrations for all features..."
	@./scripts/migrate.sh down

migrate-create:
	@if [ -z "$(FEATURE)" ] || [ -z "$(NAME)" ]; then \
		echo "Usage: make migrate-create FEATURE=user_management NAME=add_profile_fields"; \
		exit 1; \
	fi
	@./scripts/migrate.sh create $(FEATURE) $(NAME)

migrate-force:
	@if [ -z "$(FEATURE)" ] || [ -z "$(VERSION)" ]; then \
		echo "Usage: make migrate-force FEATURE=user_management VERSION=1"; \
		exit 1; \
	fi
	@./scripts/migrate.sh force $(FEATURE) $(VERSION)

migrate-version:
	@echo "Checking migration versions for all features..."
	@./scripts/migrate.sh version

migrate-list:
	@./scripts/migrate.sh list

# Feature-specific migration commands
migrate-feature-up:
	@if [ -z "$(FEATURE)" ]; then \
		echo "Usage: make migrate-feature-up FEATURE=user_management"; \
		exit 1; \
	fi
	@./scripts/migrate.sh up $(FEATURE)

migrate-feature-down:
	@if [ -z "$(FEATURE)" ]; then \
		echo "Usage: make migrate-feature-down FEATURE=user_management"; \
		exit 1; \
	fi
	@./scripts/migrate.sh down $(FEATURE)

migrate-feature-create:
	@if [ -z "$(FEATURE)" ] || [ -z "$(NAME)" ]; then \
		echo "Usage: make migrate-feature-create FEATURE=user_management NAME=add_profile_fields"; \
		exit 1; \
	fi
	@./scripts/migrate.sh create $(FEATURE) $(NAME)

# Build commands
.PHONY: build run clean dev test fmt lint vet check test-coverage

run:
	@echo "Running application..."
	@go run cmd/api/main.go

dev:
	@echo "Starting development server with auto-reload..."
	@air

build:
	@echo "Building application..."
	@go build -o bin/app cmd/api/main.go

test:
	@echo "Running tests..."
	@go test -v ./...

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/ coverage.out coverage.html

# Code quality commands
fmt:
	@echo "Formatting code..."
	@gofmt -s -w .
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w -local venturo-go-skeleton .; \
	else \
		echo "goimports not found. Install with: go install golang.org/x/tools/cmd/goimports@latest"; \
	fi
	@echo "Code formatting complete"

lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

vet:
	@echo "Running go vet..."
	@go vet ./...

check: fmt lint vet test
	@echo "All code quality checks passed!"

test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Code Generation Commands
.PHONY: gen-feature gen-model gen-service gen-handler gen-repository

gen-feature:
	@if [ -z "$(TABLES)" ] || [ -z "$(FEATURE)" ]; then \
		echo "Usage: make gen-feature TABLES=orders,order_items FEATURE=orders"; \
		exit 1; \
	fi
	@echo "Generating full feature [ALL] for '$(FEATURE)' from tables: $(TABLES)"
	@go run cmd/codegen/main.go --type=feature --table=$(TABLES) --feature=$(FEATURE)

gen-model:
	@if [ -z "$(TABLES)" ]; then \
		echo "Usage: make gen-model TABLES=users,orders"; \
		exit 1; \
	fi
	@echo "Generating [MODEL] for tables: $(TABLES)"
	@go run cmd/codegen/main.go --type=model --table=$(TABLES)

gen-service:
	@if [ -z "$(TABLES)" ] || [ -z "$(FEATURE)" ]; then \
		echo "Usage: make gen-service TABLES=orders FEATURE=orders"; \
		exit 1; \
	fi
	@echo "Generating [SERVICE] layer for '$(FEATURE)'"
	@go run cmd/codegen/main.go --type=service --table=$(TABLES) --feature=$(FEATURE)

gen-handler:
	@if [ -z "$(TABLES)" ] || [ -z "$(FEATURE)" ]; then \
		echo "Usage: make gen-handler TABLES=orders FEATURE=orders"; \
		exit 1; \
	fi
	@echo "Generating [HANDLER] layer for '$(FEATURE)'"
	@go run cmd/codegen/main.go --type=handler --table=$(TABLES) --feature=$(FEATURE)

gen-repository:
	@if [ -z "$(TABLES)" ] || [ -z "$(FEATURE)" ]; then \
		echo "Usage: make gen-repository TABLES=orders FEATURE=orders"; \
		exit 1; \
	fi
	@echo "Generating [REPOSITORY] layer for '$(FEATURE)'"
	@go run cmd/codegen/main.go --type=repository --table=$(TABLES) --feature=$(FEATURE)

# Development tools setup
.PHONY: setup-tools help

setup-tools:
	@echo "Installing development tools..."
	@go install github.com/air-verse/air@latest
	@go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "Development tools installed successfully!"

# Help command
help:
	@echo "WizHub Backend Core - Available Commands"
	@echo ""
	@echo "Build Commands:"
	@echo "  build         - Build the application binary"
	@echo "  run           - Run the application directly"
	@echo "  dev           - Start development server with auto-reload (requires air)"
	@echo "  clean         - Remove build artifacts"
	@echo "  test          - Run all tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo ""
	@echo "Code Quality Commands:"
	@echo "  fmt           - Format code with gofmt and goimports"
	@echo "  lint          - Run golangci-lint"
	@echo "  vet           - Run go vet"
	@echo "  check         - Run all quality checks (fmt, lint, vet, test)"
	@echo ""
	@echo "Database Migration Commands (Feature-based):"
	@echo "  migrate-up              - Run migrations for all features"
	@echo "  migrate-down            - Rollback migrations for all features"
	@echo "  migrate-create          - Create migration: make migrate-create FEATURE=user_management NAME=add_profile"
	@echo "  migrate-version         - Check migration versions for all features"
	@echo "  migrate-force           - Force migration version: make migrate-force FEATURE=user_management VERSION=1"
	@echo "  migrate-list            - List all features with migration counts"
	@echo "  migrate-feature-up      - Run migrations for specific feature: make migrate-feature-up FEATURE=user_management"
	@echo "  migrate-feature-down    - Rollback specific feature: make migrate-feature-down FEATURE=user_management"
	@echo "  migrate-feature-create  - Create feature migration: make migrate-feature-create FEATURE=user_management NAME=add_profile"
	@echo ""
	@echo "Code Generation Commands:"
	@echo "  gen-feature      - Generate full feature [ALL]: make gen-feature TABLES=orders FEATURE=orders"
	@echo "  gen-model        - Generate [MODEL] only: make gen-model TABLES=users,orders"
	@echo "  gen-service      - Generate [SERVICE] layer only: make gen-service TABLES=orders FEATURE=orders"
	@echo "  gen-handler      - Generate [HANDLER] layer only: make gen-handler TABLES=orders FEATURE=orders"
	@echo "  gen-repository   - Generate [REPOSITORY] layer only: make gen-repository TABLES=orders FEATURE=orders"
	@echo ""
	@echo "Setup Commands:"
	@echo "  setup-tools   - Install required development tools"
	@echo "  help          - Show this help message"
