# Venturo Go Skeleton Project Overview

## Project Purpose
This is a Go-based backend skeleton/boilerplate built with the Gin framework for building REST APIs. It provides a complete authentication and authorization system with RBAC (Role-Based Access Control), user management, and session handling.

## Tech Stack
- **Framework**: Gin (v1.11.0) - Web framework
- **Database**: MySQL/PostgreSQL with GORM (v1.30.0) ORM
- **Caching**: Redis (v9.14.0) for sessions and rate limiting
- **Authentication**: JWT tokens (v5.2.2) with sessions support
- **Validation**: go-playground/validator (v10.27.0)
- **Logging**: zerolog (v1.34.0) with gin-contrib/logger
- **Email**: gomail.v2 for email verification
- **Rate Limiting**: ulule/limiter (v3.11.2)
- **Testing**: testify (v1.11.1)

## Key Features
- Clean Architecture with feature-based organization
- JWT authentication with session management
- Role-Based Access Control (RBAC) system
- Email verification system
- Rate limiting for security
- Code generation tools for CRUD operations
- Database migrations support
- Docker support with docker-compose
- Development tools (Air for hot reload)

## Application Entry Point
- Main application: `cmd/api/main.go`
- Code generator: `cmd/codegen/main.go`