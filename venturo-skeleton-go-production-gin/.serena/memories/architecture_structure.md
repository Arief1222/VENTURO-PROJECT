# Code Architecture and Structure

## Project Structure
```
venturo-skeleton-go/
├── cmd/                    # Application entry points
│   ├── api/               # Main API server
│   │   └── main.go        # Application entry point
│   └── codegen/           # Code generation tool
│       ├── main.go        # Codegen entry point
│       ├── generator/     # Code generators
│       │   ├── domain.go  # Domain layer generator
│       │   ├── handler.go # Handler layer generator
│       │   ├── service.go # Service layer generator
│       │   ├── feature.go # Feature module generator
│       │   ├── model.go   # Model generator
│       │   ├── schema.go  # Database schema generator
│       │   └── repository.go # Repository layer generator
│       ├── templates/     # Code templates
│       │   ├── handler.tmpl
│       │   ├── model.tmpl
│       │   ├── feature.tmpl
│       │   ├── domain.tmpl
│       │   ├── service.tmpl
│       │   └── repository.tmpl
│       └── scanner/       # Database schema scanner
│           ├── schema.go
│           └── singularizer.go
├── internal/              # Internal packages (non-exportable)
│   ├── config/            # Configuration management
│   │   └── config.go
│   ├── middleware/        # HTTP middleware
│   │   ├── auth.go        # Authentication middleware
│   │   ├── rate_limiter.go # Rate limiting middleware
│   │   ├── rbac.go        # Role-based access control
│   │   └── email_verification.go # Email verification middleware
│   ├── models/            # Database models
│   │   ├── permission.go
│   │   ├── email_verification_token.go
│   │   ├── user.go
│   │   ├── role_permission.go
│   │   └── role.go
│   ├── services/          # Business services
│   │   └── email.go       # Email service
│   └── session/           # Session management
│       └── session.go
├── pkg/                   # Shared packages/utilities (exportable)
│   ├── cache/             # Redis cache management
│   │   └── redis.go
│   ├── database/          # Database connection and setup
│   │   └── database.go
│   ├── http/              # HTTP utilities and responses
│   │   ├── response.go
│   │   └── request.go
│   ├── logger/            # Logging utilities
│   │   └── logger.go
│   ├── utils/             # Common utilities
│   │   ├── jwt.go         # JWT utilities
│   │   ├── password.go    # Password hashing utilities
│   │   ├── pagination.go  # Pagination utilities
│   │   └── errors.go      # Error handling utilities
│   └── validator/         # Custom validation
│       ├── validator.go
│       ├── translation.go
│       └── string.go
├── features/              # Feature modules (Clean Architecture)
│   ├── auth/              # Authentication feature
│   │   ├── repository.auth.go
│   │   ├── main.auth.go
│   │   ├── handler.auth.go
│   │   ├── domain.auth.go
│   │   └── service.auth.go
│   ├── roles/             # Role management feature
│   │   ├── domain.roles.go
│   │   ├── service.roles.go
│   │   ├── repository.roles.go
│   │   ├── handler.roles.go
│   │   └── main.roles.go
│   └── users/             # User management feature
│       ├── domain.users.go
│       ├── service.users.go
│       ├── repository.users.go
│       ├── handler.users.go
│       └── main.users.go
├── routes/                # Route definitions
│   └── routes.go
├── migrations/            # Database migrations
│   ├── 000001_init_auth_rbac_system.down.sql
│   └── 000001_init_auth_rbac_system.up.sql
├── docs/                  # Documentation
│   ├── api/               # API documentation
│   │   ├── openapi-spec.yaml
│   │   ├── postman-environment.json
│   │   └── postman-collection.json
│   └── projects/          # Project documentation
├── templates/             # HTML templates
│   └── email_verification.html
├── bin/                   # Compiled binaries
│   └── app
├── build/                 # Build artifacts
│   ├── app
│   └── main
└── config files           # Configuration files
    ├── go.mod
    ├── go.sum
    ├── Dockerfile
    ├── Makefile
    ├── .golangci.yml
    ├── README.md
    ├── .dockerignore
    ├── .gitignore
    ├── .env/.env.example
    ├── docker-compose.yml
    └── .air.toml
```

## Clean Architecture Pattern
Each feature follows a clean architecture pattern with:
- `domain.*.go` - Request/Response DTOs and domain models
- `repository.*.go` - Data access layer
- `service.*.go` - Business logic layer
- `handler.*.go` - HTTP handlers/controllers
- `main.*.go` - Feature initialization and dependency injection

## Feature Structure Example (auth feature)
- `domain.auth.go` - Authentication DTOs (RegisterRequest, LoginRequest, etc.)
- `repository.auth.go` - Data access for user authentication
- `service.auth.go` - Authentication business logic
- `handler.auth.go` - HTTP handlers for auth endpoints
- `main.auth.go` - AuthFeature struct for dependency injection

## Package Organization
- **internal/**: Non-exportable packages for internal use only
  - Configuration, middleware, models, services, session management
- **pkg/**: Exportable shared packages that can be used by external applications
  - Database, cache, HTTP utilities, logging, validation, utilities
- **features/**: Business logic organized by domain using clean architecture
- **cmd/**: Application entry points and tools

## Middleware Chain (Order Matters)
1. Request ID (for tracing)
2. Logger (gin-contrib/logger)
3. Security headers
4. Gzip compression
5. Performance profiling (dev only)
6. Sessions middleware
7. CORS
8. Recovery (should be last)

## Database Support
- MySQL (primary)
- PostgreSQL (supported)
- SQLite (for testing)
- Migrations using golang-migrate

## Code Generation Structure
The project includes a sophisticated code generation tool in `cmd/codegen/`:
- **Generator**: Handles code generation for different layers
- **Templates**: Template files for generating consistent code structure
- **Scanner**: Database schema scanning and analysis