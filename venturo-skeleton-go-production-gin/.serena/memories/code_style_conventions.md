# Code Style and Conventions

## Go Style Guidelines
- Follow standard Go conventions (gofmt, goimports)
- Use meaningful variable and function names
- Package names should be lowercase, single words
- Use camelCase for exported functions/types, lowercase for unexported

## Project-Specific Conventions

### Naming Conventions
- Feature modules: lowercase folder names (auth, users, roles)
- File naming: `{type}.{feature}.go` (e.g., `handler.auth.go`, `service.users.go`)
- Struct naming: `{Feature}{Type}` (e.g., `AuthHandler`, `UserService`)

### Package Structure
- `internal/` for non-exportable internal packages (config, middleware, models, services, session)
- `pkg/` for exportable shared utilities (cache, database, http, logger, utils, validator)
- `features/` for business logic organized by domain
- Each feature has: domain, repository, service, handler, main files

### Package Organization Guidelines
- **internal/**: Use for packages that should not be imported by external applications
  - Configuration management (`internal/config/`)
  - HTTP middleware (`internal/middleware/`)
  - Database models (`internal/models/`)
  - Business services (`internal/services/`)
  - Session management (`internal/session/`)
  
- **pkg/**: Use for packages that can be imported by external applications
  - Database utilities (`pkg/database/`)
  - Cache utilities (`pkg/cache/`)
  - HTTP utilities and responses (`pkg/http/`)
  - Logging utilities (`pkg/logger/`)
  - Common utilities (`pkg/utils/`)
  - Custom validation (`pkg/validator/`)

- **features/**: Business logic organized by clean architecture
  - Each feature is self-contained with its own domain, repository, service, handler, and main files

### Error Handling
- Use structured error responses via `pkg/http` utilities
- Consistent error format across all endpoints
- Proper HTTP status codes

### Validation
- Use struct tags for validation rules
- Custom validators in `pkg/validator`
- Validate all request DTOs

### Database Conventions
- Use GORM struct tags for database mapping
- Soft delete pattern with `DeletedAt` field
- UUID primary keys where appropriate
- Snake_case for database column names
- Database models in `internal/models/`

### API Design
- RESTful API design
- Consistent response format
- Proper HTTP methods and status codes
- API versioning: `/core/v1/`

### Middleware Organization
Middleware is organized in `internal/middleware/` with specific files:
- `auth.go` - Authentication middleware
- `rate_limiter.go` - Rate limiting middleware
- `rbac.go` - Role-based access control middleware
- `email_verification.go` - Email verification middleware

### Code Generation Conventions
The project includes automated code generation in `cmd/codegen/`:
- Templates in `cmd/codegen/templates/` for consistent code structure
- Generators in `cmd/codegen/generator/` for different architectural layers
- Scanner in `cmd/codegen/scanner/` for database schema analysis

### Import Path Conventions
- Local import prefix: `venturo-go-skeleton`
- Group imports: standard library, third-party, local packages
- Use goimports for automatic import management

## Code Quality Tools
- **golangci-lint**: Configured in `.golangci.yml`
- **gofmt**: Code formatting
- **goimports**: Import formatting with local prefix `venturo-go-skeleton`
- **go vet**: Static analysis

## Testing Conventions
- Use testify for assertions
- Test files end with `_test.go`
- Unit tests for services and repositories
- Integration tests for handlers

## File Organization Rules
- Configuration files at root level (Makefile, docker-compose.yml, .env files)
- Build artifacts in `bin/` and `build/` directories
- Documentation in `docs/` with subdirectories for API and project docs
- HTML templates in `templates/` directory
- Database migrations in `migrations/` directory