# Development Commands

## Build and Run Commands
- `make run` - Run the application directly
- `make dev` - Start development server with auto-reload (Air)
- `make build` - Build the application binary
- `make clean` - Remove build artifacts

## Testing Commands
- `make test` - Run all tests
- `make test-coverage` - Run tests with coverage report

## Code Quality Commands
- `make fmt` - Format code with gofmt and goimports
- `make lint` - Run golangci-lint
- `make vet` - Run go vet
- `make check` - Run all quality checks (fmt, lint, vet, test)

## Database Migration Commands
- `make migrate-up` - Run all pending migrations
- `make migrate-down` - Rollback last migration
- `make migrate-create` - Create new migration file
- `make migrate-version` - Check current migration version
- `make migrate-force` - Force migration to specific version

## Code Generation Commands (CRUD Generation)
- `make gen-models TABLES=users,orders` - Generate models for specified tables
- `make gen-feature TABLES=orders FEATURE=orders` - Generate complete feature (all layers)
- `make gen-service TABLES=orders FEATURE=orders` - Generate service layer
- `make gen-handler TABLES=orders FEATURE=orders` - Generate handler layer
- `make gen-repository TABLES=orders FEATURE=orders` - Generate repository layer

## Code Generation Workflows
- `make gen-crud TABLES=orders,order_items FEATURE=orders` - Generate models + complete feature
- `make gen-api TABLES=orders FEATURE=orders` - Generate handler + service layers
- `make gen-data TABLES=orders FEATURE=orders` - Generate models + repository layer

## Setup Commands
- `make setup-tools` - Install required development tools (air, migrate, golangci-lint, goimports)
- `make help` - Show all available commands

## Development Tools
- **Air**: Hot reload for development (`air` command)
- **golang-migrate**: Database migrations
- **golangci-lint**: Code linting
- **goimports**: Import formatting

## Docker Commands
- `docker-compose up` - Start the application with MySQL and phpMyAdmin
- `docker-compose down` - Stop all services