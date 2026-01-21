# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go-based backend skeleton built with the Gin framework for REST APIs. It provides authentication, RBAC (Role-Based Access Control), user management, and session handling using clean architecture principles.

**Tech Stack:** Go 1.25.1, Gin v1.11.0, GORM v1.30.0, Redis v9.14.0, RabbitMQ (optional), MySQL/PostgreSQL, JWT v5.2.2

## Common Development Commands

### Build and Run
- `make run` - Run application directly
- `make dev` - Start development server with hot reload (Air)
- `make build` - Build application binary

### Code Quality (Run after changes)
- `make check` - Run all quality checks (fmt, lint, vet, test)
- `make fmt` - Format code with gofmt and goimports
- `make lint` - Run golangci-lint
- `make test` - Run all tests
- `make test-coverage` - Generate coverage report

### Database Migrations (Feature-based)
Migrations are organized per feature for microservices readiness. Each feature has its own migration folder in `internal/db/migrations/<feature>/`.

**All Features:**
- `make migrate-up` - Apply migrations for all features
- `make migrate-down` - Rollback migrations for all features
- `make migrate-list` - List all features with migration counts
- `make migrate-version` - Check migration versions for all features

**Specific Feature:**
- `make migrate-feature-up FEATURE=user_management` - Run specific feature migrations
- `make migrate-feature-down FEATURE=user_management` - Rollback specific feature
- `make migrate-create FEATURE=user_management NAME=add_profile_fields` - Create new migration
- `make migrate-force FEATURE=user_management VERSION=1` - Force specific version

See `internal/db/migrations/MIGRATIONS_ORDER.md` for execution order and microservices migration strategy.

### Code Generation (CRUD)
- `make gen-crud TABLES=table_name FEATURE=feature_name` - Generate complete CRUD feature
- `make gen-models TABLES=table_name` - Generate models only
- `make gen-api TABLES=table_name FEATURE=feature_name` - Generate handler + service layers

### Setup
- `make setup-tools` - Install development tools (air, migrate, golangci-lint)

## Architecture

### Project Structure
```
cmd/
├── api/main.go           # Application entry point
└── codegen/              # Code generation tool
    ├── main.go           # Codegen entry point
    ├── generator/        # Code generators
    ├── templates/        # Code templates
    └── scanner/          # Database schema scanner
internal/                 # Internal packages (non-exportable)
├── config/               # Configuration management
├── db/                   # Database layer
│   ├── models/           # Database models (GORM entities)
│   └── migrations/       # Feature-based migrations (microservices ready)
│       ├── MIGRATIONS_ORDER.md  # Migration execution order
│       └── user_management/     # User management migrations
│           └── *.up.sql / *.down.sql
├── domains/              # Shared domain layer
│   ├── dtos/             # Shared data transfer objects
│   └── ports/            # Port interfaces (email, messaging, etc.)
├── handler/              # Protocol handlers
│   ├── amqp/             # AMQP/RabbitMQ handlers
│   ├── cron/             # Scheduled job handlers
│   └── http/             # HTTP routes and utilities
├── middleware/           # HTTP middleware (auth, RBAC, rate limiting)
├── repositories/         # Shared repositories
├── services/             # Shared business services
└── session/              # Session management
pkg/                      # Shared utilities (exportable packages)
├── cache/                # Redis cache utilities
├── database/             # Database connection and management
├── email/                # Email service initialization and adapters
│   ├── main.email.go     # Email service initialization functions
│   ├── async/            # Async email adapter (RabbitMQ)
│   └── gomail/           # Gomail SMTP adapter implementation
├── logger/               # Logging utilities (zerolog)
├── queue/                # Message queue utilities (RabbitMQ)
├── utils/                # Common utilities (JWT, password, errors, pagination)
└── validator/            # Custom validation and translation
features/                 # Business features (modular clean architecture)
├── user_management/      # User management feature (auth, users, roles)
│   ├── domain/           # Domain layer
│   │   ├── dto/          # Data transfer objects
│   │   │   ├── request.user.go
│   │   │   ├── response.user.go
│   │   │   ├── request.role.go
│   │   │   ├── response.role.go
│   │   │   ├── request.auth.go
│   │   │   └── response.auth.go
│   │   └── entity/       # Domain entities
│   │       ├── entity.user.go
│   │       └── entity.role.go
│   ├── email/            # Email handling
│   │   ├── email.auth.go
│   │   └── templates/    # HTML email templates
│   ├── errs/             # Feature-specific errors
│   │   └── errors.user_management.go
│   ├── http/             # HTTP handlers (per entity)
│   │   ├── http.user.go
│   │   ├── http.role.go
│   │   └── http.auth.go
│   ├── repository/       # Data access layer (per entity)
│   │   ├── repo.user.go
│   │   └── repo.role.go
│   ├── service/          # Business logic layer (per entity)
│   │   ├── service.user.go
│   │   ├── service.role.go
│   │   └── service.auth.go
│   └── main.user_management.go  # Feature initialization & route setup
└── email_sender/         # Email sender feature (async worker)
    ├── amqp/             # AMQP consumer
    │   └── consumer.email.go
    └── main.email_sender.go  # Feature initialization
docs/                     # Documentation
├── api/                  # API documentation (OpenAPI, Postman)
└── *.md                  # Project documentation files
scripts/                  # Utility scripts
└── migrate.sh            # Feature-based migration runner
templates/                # HTML templates (emails, etc.)
bin/                      # Compiled binaries (gitignored)
build/                    # Build artifacts (gitignored)
```

### Feature Organization (Clean Architecture)
Each feature in `features/` follows a **modular clean architecture** with subdirectories. Features can contain **multiple entities/sub-features**, each with its own service, repository, and handler.

```
features/{feature}/
├── domain/               # Domain layer
│   ├── dto/              # Data transfer objects (requests, responses, events)
│   │   ├── request.{entity}.go   # Per entity
│   │   ├── response.{entity}.go  # Per entity
│   │   └── event.{entity}.go     # Per entity
│   └── entity/           # Domain entities (business models)
│       └── entity.{entity}.go    # Per entity
├── email/                # Email-specific functionality (if needed)
│   ├── email.{entity}.go         # Per entity email logic
│   └── templates/        # HTML email templates
├── errs/                 # Feature-specific error definitions
│   └── errors.{feature}.go       # Shared across all entities in feature
├── http/                 # HTTP presentation layer (per entity)
│   ├── http.{entity}.go
│   ├── http.{entity2}.go
│   └── ...
├── repository/           # Data access layer (per entity)
│   ├── repo.{entity}.go
│   ├── repo.{entity2}.go
│   └── ...
├── service/              # Business logic layer (per entity)
│   ├── service.{entity}.go
│   ├── service.{entity2}.go
│   └── ...
└── main.{feature}.go     # Feature initialization and DI
```

**Example: `features/user_management/`**
```
features/user_management/
├── domain/
│   ├── dto/
│   │   ├── request.user.go       # User request DTOs
│   │   ├── response.user.go      # User response DTOs
│   │   ├── request.role.go       # Role request DTOs
│   │   ├── response.role.go      # Role response DTOs
│   │   ├── request.auth.go       # Auth request DTOs
│   │   └── response.auth.go      # Auth response DTOs
│   └── entity/
│       ├── entity.user.go        # User entity
│       └── entity.role.go        # Role entity
├── errs/
│   └── errors.user_management.go # Shared errors
├── http/
│   ├── http.user.go              # User HTTP handlers
│   ├── http.role.go              # Role HTTP handlers
│   └── http.auth.go              # Auth HTTP handlers
├── repository/
│   ├── repo.user.go              # User data access
│   └── repo.role.go              # Role data access
├── service/
│   ├── service.user.go           # User business logic
│   ├── service.role.go           # Role business logic
│   └── service.auth.go           # Auth business logic
├── email/
│   └── email.auth.go             # Auth email logic
└── main.user_management.go       # Feature initialization
```

**File Naming Conventions (Entity-Based):**
- DTOs: `request.{entity}.go`, `response.{entity}.go`, `event.{entity}.go`
  - Example: `request.user.go`, `response.role.go`, `event.user.go`
  - Note: Use **singular entity name** (user, role, auth)
- Entities: `entity.{entity}.go`
  - Example: `entity.user.go`, `entity.role.go`
- Errors: `errors.{feature}.go` (shared across all entities in feature)
  - Example: `errors.user_management.go`
- Handlers: `http.{entity}.go` (per entity)
  - Example: `http.user.go`, `http.role.go`, `http.auth.go`
- Repository: `repo.{entity}.go` (per entity)
  - Example: `repo.user.go`, `repo.role.go`
- Service: `service.{entity}.go` (per entity)
  - Example: `service.user.go`, `service.role.go`, `service.auth.go`
- Feature Module: `main.{feature}.go`
  - Example: `main.user_management.go`
- Email: `email.{entity}.go` (per entity if needed)
  - Example: `email.auth.go`

### Shared Domain Layer (`internal/domains/`)

For cross-cutting concerns shared across features:

**`internal/domains/dtos/`** - Shared DTOs used by multiple features
- `responses.user.go` - User response DTOs used across features
- `responses.role.go` - Role response DTOs used across features

**`internal/domains/ports/`** - Port interfaces for adapters
- `email.go` - Email service port interface
- Additional ports for messaging, notifications, etc.

**Purpose:**
- Avoid circular dependencies between features
- Define contracts for external adapters
- Share common response structures

### Handler Protocols (`pkg/handler/`)

The project supports multiple protocol handlers:

**`pkg/handler/http/`** - HTTP/REST handlers using Gin
- `routes.go` - Central route registration
- HTTP-specific utilities and middleware

**`pkg/handler/amqp/`** - AMQP/RabbitMQ message handlers
- For event-driven architecture and messaging

**`pkg/handler/cron/`** - Scheduled job handlers
- For periodic tasks and background jobs

**Architecture Pattern:**
- Features define business logic in services
- Protocol handlers are thin adapters to services
- Keeps business logic independent of delivery mechanism

### Middleware Chain Order
1. Request ID → 2. Logger → 3. Security headers → 4. Gzip → 5. Sessions → 6. CORS → 7. Recovery

## Code Conventions

### Naming

**Files (Entity-Based):**
All layer files are named by **entity** (singular), not by feature:

- **DTOs**: `request.{entity}.go`, `response.{entity}.go`, `event.{entity}.go`
  - Examples: `request.user.go`, `response.role.go`, `event.user.go`
  - Entity name is **singular** (user, role, auth, product, order)

- **Entities**: `entity.{entity}.go`
  - Examples: `entity.user.go`, `entity.role.go`, `entity.product.go`

- **Handlers**: `http.{entity}.go`
  - Examples: `http.user.go`, `http.role.go`, `http.auth.go`

- **Repositories**: `repo.{entity}.go`
  - Examples: `repo.user.go`, `repo.role.go`, `repo.product.go`

- **Services**: `service.{entity}.go`
  - Examples: `service.user.go`, `service.role.go`, `service.auth.go`

- **Email**: `email.{entity}.go`
  - Examples: `email.auth.go`, `email.order.go`

- **Errors**: `errors.{feature}.go` (shared across all entities in a feature)
  - Examples: `errors.user_management.go`, `errors.orders.go`

- **Feature Module**: `main.{feature}.go`
  - Examples: `main.user_management.go`, `main.orders.go`

**Structs:**
- **DTOs**: `{Action}{Entity}Request/Response` (PascalCase entity)
  - Examples: `CreateUserRequest`, `UpdateRoleRequest`, `UserResponse`
- **Services**: `{Entity}Service` (PascalCase entity)
  - Examples: `UserService`, `RoleService`, `AuthService`
- **Repositories**: `{Entity}Repository` (PascalCase entity)
  - Examples: `UserRepository`, `RoleRepository`, `ProductRepository`
- **Handlers**: `{Entity}Handler` (PascalCase entity)
  - Examples: `UserHandler`, `RoleHandler`, `AuthHandler`

**Imports:**
- Module name: `venturo-go-skeleton`
- Feature imports: `venturo-go-skeleton/features/{feature}/{layer}`
  - Examples:
    - `venturo-go-skeleton/features/user_management/service`
    - `venturo-go-skeleton/features/user_management/domain/dto`

### Database
- Use GORM with struct tags
- Snake_case column names
- UUID primary keys where appropriate
- Soft delete with `DeletedAt`

### API Design
- RESTful endpoints under `/core/v1/`
- Consistent JSON responses via `pkg/utils/response.go`
- Proper HTTP status codes
- JWT authentication with sessions
- Request validation with detailed error messages

### Email Adapter Pattern
The project uses a **port-adapter pattern** for email:

**Port Interface:** `internal/domains/ports/email.go`
```go
type EmailService interface {
    SendEmail(to, subject, body string) error
    SendHTMLEmail(to, subject, htmlBody string) error
}
```

**Adapters:** `pkg/email/`
- `gomail/` - Gomail SMTP implementation (synchronous)
- `async/` - RabbitMQ async implementation (background processing)
- Easy to add: SendGrid, AWS SES, Mailgun, etc.

**Feature Usage:** `features/user_management/email/`
- Feature-specific email templates and logic
- Uses port interface, agnostic to adapter implementation

**Benefits:**
- Swap email providers without changing feature code
- Easy testing with mock adapters
- Multiple adapters for different environments
- Async processing via RabbitMQ for better performance

### RabbitMQ Async Processing

The project supports optional **asynchronous background processing** via RabbitMQ:

**Architecture Flow:**
```
API Request → Feature → Email Service (Publisher)
                             ↓
                        Async Adapter → RabbitMQ Queue
                                             ↓
                        Email Sender Feature (Consumer) → Gomail Adapter → SMTP
```

**Configuration:** `.env`
```env
RABBITMQ_ENABLED=false          # Set to true to enable async
RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASSWORD=guest
RABBITMQ_EMAIL_QUEUE=email_queue
```

**Modes:**
- `RABBITMQ_ENABLED=false` (default): Direct SMTP sending (synchronous)
- `RABBITMQ_ENABLED=true`: Queue-based sending (asynchronous)

**Components:**
- `pkg/email/async/` - Publisher adapter (publishes to queue)
- `features/email_sender/` - Consumer feature (processes queue)
- `internal/handler/amqp/` - AMQP consumer startup

**Benefits:**
- Non-blocking API responses
- Reliable delivery with retry logic
- Scalable (multiple consumers)
- Easy to disable for simple deployments

**Initialization Pattern:**
```go
// HTTP handler initializes publisher email service
http.SetupRoutes(r, cfg)  // Internally calls email.InitPublisherEmailService()

// AMQP handler initializes consumer email service
amqp.StartConsumers(ctx, cfg)  // Internally calls email.InitConsumerEmailService()
```

Each handler initializes its own email service internally, keeping main.go clean.

## Architecture Decisions

### Interface Policy
**Decision:** Do NOT implement repository interfaces or dependency injection interfaces.

**Rationale:**
- Keep codebase simple and pragmatic
- Direct concrete dependencies are acceptable for this project scope
- Avoid over-engineering for current requirements
- Focus on feature delivery rather than abstract architecture

**Implementation:**
- Use concrete struct dependencies directly
- Direct database access where needed
- Favor simplicity over strict clean architecture patterns
- Repository pattern with concrete implementations only

## Development Workflow

### After Making Changes
1. `make check` - Verify code quality and tests pass
2. For DB changes:
   - Create migration: `make migrate-create FEATURE=user_management NAME=description`
   - Apply migration: `make migrate-up` (all features) or `make migrate-feature-up FEATURE=user_management`
3. For new tables: Use code generation commands
4. For new features: Create migration folder in `internal/db/migrations/<feature>/` and update `MIGRATIONS_ORDER.md`

### Environment Setup
1. Copy `.env.example` to `.env`
2. `make setup-tools` - Install dependencies
3. Start MySQL/PostgreSQL or use `docker-compose up`
4. `make migrate-up` - Initialize database

### Testing
- Use `testify` for assertions
- Test files end with `_test.go`
- Integration tests for handlers, unit tests for services

## Key Features

- **Authentication**: JWT with session management, email verification, password reset
- **Authorization**: RBAC with permissions and roles, permission-based middleware
- **Rate Limiting**: Configurable per endpoint (login, register, email operations)
- **Code Generation**: Automated CRUD generation from database schema introspection
- **Email System**: Pluggable email adapters with async support (Gomail SMTP, RabbitMQ async)
- **Async Processing**: RabbitMQ integration for background jobs (email sending, etc.)
- **Hot Reload**: Air for development with automatic restart
- **Database Support**: MySQL (primary), PostgreSQL, SQLite (testing)
- **Validation**: go-playground/validator with custom rules and i18n
- **Error Handling**: Centralized error definitions per feature
- **Caching**: Redis for sessions and application cache
- **Logging**: Structured logging with zerolog
- **Microservices Ready**: Feature-based migrations and async workers enable seamless monolith-to-microservices transition

## Microservices Migration Strategy

### Feature-based Database Migrations

The project uses per-feature migration folders (`internal/db/migrations/<feature>/`) to enable seamless transition from monolith to microservices:

**Current Monolith Architecture:**
- All features share a single database
- Migrations run in alphabetical order (see `MIGRATIONS_ORDER.md`)
- Each feature maintains its own migration version in separate tracking tables:
  - `schema_migrations_user_management` for user_management feature
  - `schema_migrations_<feature>` for other features
  - Uses golang-migrate's `x-migrations-table` parameter

**Future Microservices Architecture:**
- Each feature becomes a separate service with its own database
- Copy feature's migration folder AND its `schema_migrations_<feature>` table to microservice repository
- Rename tracking table to standard `schema_migrations` in microservice
- Run migrations independently per service
- No cross-feature database dependencies

**Migration Commands:**
```bash
# Monolith: Run all feature migrations
make migrate-up

# Microservices: Run specific feature only
make migrate-feature-up FEATURE=user_management

# Create new migration for a feature
make migrate-create FEATURE=orders NAME=add_payment_status
```

**Migration Folder Structure:**
```
internal/db/migrations/
├── MIGRATIONS_ORDER.md       # Execution order and dependencies
├── user_management/           # Auth, users, roles migrations
│   └── 000001_init_auth_rbac_system.up.sql
└── orders/                    # Future: Orders feature migrations
    └── 000001_create_orders_table.up.sql
```

**Best Practices:**
- Avoid foreign keys across features (use distributed IDs)
- Document feature dependencies in `MIGRATIONS_ORDER.md`
- Test migrations in isolation using `migrate-feature-up`
- When creating a new feature, create its migration folder first

See `scripts/migrate.sh` for implementation details.

## Creating New Adapters

The project uses the **Port-Adapter Pattern** (Hexagonal Architecture) for external service integrations. When you need to add a new adapter:

### Quick Reference

**Common Adapter Types:**
- **Email**: `pkg/email/{adapter_name}/` - SendGrid, SES, Mailgun, etc.
- **Storage**: `pkg/storage/{adapter_name}/` - S3, GCS, Azure Blob, MinIO
- **Queue**: `pkg/queue/{adapter_name}/` - RabbitMQ, SQS, Redis, Kafka
- **Cache**: `pkg/cache/{adapter_name}/` - Redis, Memcached, in-memory
- **Search**: `pkg/search/{adapter_name}/` - Elasticsearch, Algolia, Meilisearch
- **Payment**: `pkg/payment/{adapter_name}/` - Stripe, PayPal, Square
- **Notification**: `pkg/notification/{adapter_name}/` - Twilio, FCM, SNS

### Adapter Creation Steps

1. **Define Port Interface** in `internal/domains/ports/{service}.go`
2. **Create Adapter Directory** at `pkg/{service}/{adapter_name}/`
3. **Implement Adapter** following the interface contract
4. **Add Configuration** to `internal/config/config.go` and `.env.example`
5. **Integrate in Main** at `cmd/api/main.go` with provider selection
6. **Write Tests** with >80% coverage
7. **Document** in adapter's README.md

### Example: Adding a New Email Adapter

```bash
# 1. Create adapter directory
mkdir -p pkg/email/sendgrid

# 2. Implement adapter
# pkg/email/sendgrid/adapter.go implements ports.EmailAdapter

# 3. Add config to internal/config/config.go
EMAIL_SENDGRID_API_KEY=xxx

# 4. Update cmd/api/main.go provider selection
case "sendgrid":
    emailAdapter = sendgrid.NewAdapter(...)
```

### Detailed Guides

For comprehensive adapter creation instructions:
- **.venturo/rules/adapter-creation-guidelines.md** - General adapter pattern guide
- **.venturo/rules/email-adapter-creation.md** - Specific email adapter guide

These guides include:
- Complete implementation templates
- Configuration integration patterns
- Testing requirements and examples
- Best practices for error handling, security, and performance
- Integration checklists

## Additional Documentation

For more detailed information, refer to:
- **CODEGEN_DOCUMENTATION.md** - Comprehensive code generation guide
- **GIN_ECOSYSTEM_OPTIMIZATION.md** - Gin framework optimizations
- **README.md** - Quick start and general overview
- **docs/CLAUDE_REVIEW.md** - Architecture review and recommendations
- **.venturo/rules/adapter-creation-guidelines.md** - General adapter creation guide
- **.venturo/rules/email-adapter-creation.md** - Email adapter specific guide
- **pkg/email/gomail/README.md** - Gomail adapter implementation example