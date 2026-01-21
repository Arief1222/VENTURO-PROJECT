# Venturo Go Skeleton

A production-ready Go backend skeleton built with the Gin framework, featuring authentication, RBAC, and automated CRUD generation.

## 🚀 Features

- **Authentication & Authorization**: JWT tokens with session management and RBAC
- **Clean Architecture**: Feature-based organization with separation of concerns
- **Code Generation**: Automated CRUD generation from database tables
- **Rate Limiting**: Configurable protection against abuse
- **Email Verification**: Complete email verification workflow
- **Database Support**: MySQL (primary), PostgreSQL, SQLite (testing)
- **Development Tools**: Hot reload, migrations, linting, testing
- **Docker Support**: Complete containerization with docker-compose

## 🛠 Tech Stack

- **Framework**: Gin v1.11.0
- **Database**: GORM v1.30.0 with MySQL/PostgreSQL
- **Cache**: Redis v9.14.0
- **Authentication**: JWT v5.2.2 with sessions
- **Validation**: go-playground/validator v10.27.0
- **Logging**: zerolog v1.34.0
- **Testing**: testify v1.11.1

## 📁 Project Structure

```
venturo-skeleton-go/
├── cmd/                      # Application entry points
│   ├── api/main.go           # Application entry point
│   └── codegen/              # Code generation tool
│       ├── main.go           # Codegen entry point
│       ├── generator/        # Code generators
│       ├── templates/        # Code templates
│       └── scanner/          # Database schema scanner
├── internal/                 # Internal packages (non-exportable)
│   ├── config/               # Configuration management
│   ├── middleware/           # HTTP middleware
│   ├── models/               # Database models
│   ├── services/             # Business services
│   └── session/              # Session management
├── pkg/                      # Shared utilities (exportable packages)
│   ├── cache/                # Redis cache
│   ├── database/             # Database connection
│   ├── http/                 # HTTP utilities and responses
│   ├── logger/               # Logging utilities
│   ├── utils/                # Common utilities
│   └── validator/            # Custom validation
├── features/                 # Business features
│   ├── auth/                 # Authentication
│   ├── users/                # User management
│   └── roles/                # Role management
├── routes/                   # Route definitions
├── migrations/               # Database migrations
├── docs/                     # Documentation
│   ├── api/                  # API documentation
│   └── projects/             # Project documentation
├── templates/                # HTML templates
├── bin/                      # Compiled binaries
├── build/                    # Build artifacts
└── docker-compose.yml        # Docker services
```

## 🏗 Architecture

Each feature follows clean architecture principles with pragmatic approach:

- **Domain Layer**: DTOs and business models (`domain.{feature}.go`)
- **Repository Layer**: Data access (`repository.{feature}.go`)
- **Service Layer**: Business logic (`service.{feature}.go`)
- **Handler Layer**: HTTP controllers (`handler.{feature}.go`)
- **Feature Module**: Dependency injection (`main.{feature}.go`)

### Architecture Philosophy

**Pragmatic Clean Architecture**: This project favors simplicity and maintainability over strict architectural purity.

- ✅ **Direct Dependencies**: Use concrete structs instead of interfaces for simplicity
- ✅ **Pragmatic Database Access**: Direct GORM usage where appropriate
- ✅ **Feature-Based Organization**: Clear separation by business domain
- ✅ **Minimal Abstraction**: Avoid over-engineering for current scope

**Decision**: No repository interfaces or excessive dependency injection patterns. Focus on readable, maintainable code that delivers business value efficiently.

## 🚀 Quick Start

### Prerequisites

- Go 1.25.1+
- MySQL or PostgreSQL
- Redis (optional, for sessions and caching)

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd venturo-skeleton-go
   ```

2. **Install development tools**
   ```bash
   make setup-tools
   ```

3. **Configure environment**
   ```bash
   cp .env.example .env
   # Edit .env with your database and Redis configuration
   ```

4. **Start services with Docker (recommended)**
   ```bash
   docker-compose up -d
   ```

   Or setup manually:
   - Start MySQL/PostgreSQL
   - Start Redis (optional)

5. **Run database migrations**
   ```bash
   make migrate-up
   ```

6. **Start development server**
   ```bash
   make dev
   ```

The API will be available at `http://localhost:3000`

## 📋 Available Commands

### Development
```bash
make dev          # Start development server with hot reload
make run          # Run application directly
make build        # Build application binary
```

### Code Quality
```bash
make check        # Run all quality checks (fmt, lint, vet, test)
make fmt          # Format code
make lint         # Run linter
make test         # Run tests
make test-coverage # Generate coverage report
```

### Database
```bash
make migrate-up      # Apply pending migrations
make migrate-down    # Rollback last migration
make migrate-create  # Create new migration
```

### Code Generation
```bash
# Generate complete CRUD feature
make gen-crud TABLES=products FEATURE=products

# Generate specific layers
make gen-models TABLES=products
make gen-api TABLES=products FEATURE=products
make gen-data TABLES=products FEATURE=products
```

## 🔧 API Endpoints

### Authentication
- `POST /core/v1/register` - User registration
- `POST /core/v1/login` - User login
- `GET /core/v1/verify-email` - Email verification
- `POST /core/v1/resend-verification` - Resend verification email

### Protected Routes (JWT Required)
- `GET /core/v1/profile` - Get user profile
- `PUT /core/v1/account` - Update account

### User Management (Permissions Required)
- `GET /core/v1/users` - List users
- `POST /core/v1/users` - Create user
- `GET /core/v1/users/:id` - Get user
- `PUT /core/v1/users/:id` - Update user
- `DELETE /core/v1/users/:id` - Delete user

### Role Management (Permissions Required)
- `GET /core/v1/roles` - List roles
- `POST /core/v1/roles` - Create role
- `GET /core/v1/roles/:id` - Get role
- `PUT /core/v1/roles/:id` - Update role
- `DELETE /core/v1/roles/:id` - Delete role

## 🔒 Authentication & Authorization

### JWT Authentication
- JWT tokens with configurable expiration
- Secure session management with Redis
- Email verification workflow

### RBAC (Role-Based Access Control)
- Permission-based access control
- Hierarchical role system
- Middleware for permission checking

### Rate Limiting
- Login attempts: 5 per 15 minutes
- Registration: 10 per hour
- Email operations: 5 per hour

## 🧪 Testing

Run tests with coverage:
```bash
make test-coverage
```

The project uses:
- Unit tests for services and repositories
- Integration tests for handlers
- testify for assertions

## 🐳 Docker Support

Start all services:
```bash
docker-compose up -d
```

Services included:
- Application server (port 3000)
- MySQL database (port 3306)
- phpMyAdmin (port 8080)

## 📝 Code Generation

Generate CRUD operations automatically:

```bash
# Generate complete feature with all layers
make gen-crud TABLES=orders,order_items FEATURE=orders

# Generate specific components
make gen-models TABLES=products
make gen-handler TABLES=products FEATURE=products
make gen-service TABLES=products FEATURE=products
make gen-repository TABLES=products FEATURE=products
```

## 🔧 Configuration

Key environment variables:

```env
# Database
DB_DRIVER=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=password
DB_NAME=your_database

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRE_HOURS=24

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379

# Email
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=your-app-password

# Rate Limiting
RATE_LIMIT_LOGIN_MAX=5
RATE_LIMIT_LOGIN_WINDOW=15
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run `make check` to ensure code quality
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🆘 Support

For questions and support, please open an issue in the repository.