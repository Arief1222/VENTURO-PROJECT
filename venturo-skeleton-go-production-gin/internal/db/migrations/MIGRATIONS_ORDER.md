# Migration Execution Order

This document defines the order in which feature migrations are executed when running `make migrate-up` or `./scripts/migrate.sh up`.

## Purpose

When transitioning to microservices, each feature will have its own database and migrations will run independently. However, in the monolith architecture, some features may depend on tables created by other features, so execution order matters.

## Migration Tracking

Each feature maintains its own migration version in a **separate schema_migrations table**:
- `schema_migrations_user_management` - Tracks user_management migrations
- `schema_migrations_<feature>` - Pattern for other features

This allows independent version tracking per feature, making it easy to:
- See which version each feature is at
- Rollback specific features without affecting others
- Transition to microservices (copy the table with the feature)

## Current Order

The migration script executes features in **alphabetical order** by default:

1. `user_management` - User authentication, RBAC, roles, permissions

## Adding New Features

When adding a new feature with migrations:

1. Create the feature directory: `internal/db/migrations/<feature_name>/`
2. Add SQL migration files using: `make migrate-create FEATURE=<feature_name> NAME=<migration_name>`
3. If your feature depends on tables from another feature, document it below
4. Consider the alphabetical execution order (or modify `scripts/migrate.sh` to use a custom order)

## Feature Dependencies

### user_management
- **Dependencies**: None (foundational feature)
- **Provides**: users, roles, permissions, role_permissions, email_verification_tokens
- **Notes**: Must run first as other features may reference the users table

## Custom Execution Order

If you need a specific execution order (not alphabetical), modify the `get_features()` function in `scripts/migrate.sh`:

```bash
get_features() {
    # Custom order instead of alphabetical sort
    echo "user_management"
    echo "orders"
    echo "payments"
    # Add more features in dependency order
}
```

## Microservices Transition

When splitting into microservices:

1. Each feature becomes its own service with its own database
2. Remove cross-feature dependencies (use API calls or events instead)
3. Copy the feature's migration folder to the microservice repository
4. Run migrations independently per service
5. Update foreign key references to use distributed IDs or remove them

## Migration Versioning

- Each feature maintains its own migration version in the `schema_migrations` table
- Migration files are named: `{timestamp}_{description}.up.sql` and `{timestamp}_{description}.down.sql`
- The script tracks which version each feature is at
- Run `make migrate-list` to see all features and their migration counts
