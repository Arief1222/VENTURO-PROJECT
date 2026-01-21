# Task Completion Checklist

## After Making Code Changes

### 1. Code Quality Checks (Required)
Run these commands after any code changes:
```bash
make fmt     # Format code with gofmt and goimports
make lint    # Run golangci-lint
make vet     # Run go vet
make test    # Run all tests
```

Or run all at once:
```bash
make check   # Runs fmt, lint, vet, and test
```

### 2. Database-Related Changes
If you modified database models or schemas:
```bash
make migrate-create   # Create new migration if needed
make migrate-up       # Apply migrations
```

### 3. Code Generation
If you added new database tables and want CRUD operations:
```bash
# For complete feature generation
make gen-crud TABLES=your_table FEATURE=your_feature

# For specific layers only
make gen-models TABLES=your_table
make gen-api TABLES=your_table FEATURE=your_feature
```

### 4. Testing
- Run `make test-coverage` for coverage reports
- Ensure all new code has appropriate tests
- Test both happy path and error scenarios

### 5. Development Server
- Use `make dev` for development with hot reload
- Test endpoints using the provided Postman environment
- Check logs for any warnings or errors

## Before Committing
1. All tests pass (`make test`)
2. Code is properly formatted (`make fmt`)
3. No linting errors (`make lint`)
4. No static analysis issues (`make vet`)
5. Documentation is updated if needed
6. Environment variables added to `.env.example` if new ones introduced

## Environment Setup
- Copy `.env.example` to `.env` and configure
- Run `make setup-tools` to install development dependencies
- Ensure MySQL/PostgreSQL is running or use docker-compose
- Run `make migrate-up` for initial database setup