# Code Generation Documentation

## Overview

The Venturo Skeleton Go codegen tool automates CRUD generation by introspecting your database schema and generating clean architecture code. It connects directly to your database, reads table structures, detects relationships, and generates type-safe Go code with proper validation and error handling.

## Table of Contents

- [Quick Start](#quick-start)
- [Prerequisites](#prerequisites)
- [Available Commands](#available-commands)
- [Generation Types](#generation-types)
- [How It Works](#how-it-works)
- [Generated File Structure](#generated-file-structure)
- [Database Schema Introspection](#database-schema-introspection)
- [Templates](#templates)
- [Examples](#examples)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

## Quick Start

```bash
# Generate complete CRUD feature from a database table
make gen-feature TABLES=orders FEATURE=orders

# Generate models only
make gen-model TABLES=users,roles

# Generate specific layers
make gen-service TABLES=products FEATURE=products
make gen-handler TABLES=products FEATURE=products
make gen-repository TABLES=products FEATURE=products
```

## Prerequisites

1. **Database Connection**: Ensure your `.env` file has correct database credentials
2. **Existing Tables**: Tables must exist in your database before generation
3. **Database Access**: The application must be able to connect and read table schemas

## Available Commands

All commands are defined in the `Makefile` and invoke `cmd/codegen/main.go`:

### 1. Generate Full Feature (Recommended)

```bash
make gen-feature TABLES=table_name FEATURE=feature_name
```

Generates all layers for a complete CRUD feature:
- Model (`internal/models/`)
- Domain DTOs (`features/{feature}/domain.{entity}.go`)
- Repository (`features/{feature}/repository.{feature}.go`)
- Service (`features/{feature}/service.{feature}.go`)
- Handler (`features/{feature}/handler.{feature}.go`)
- Feature Factory (`features/{feature}/main.{feature}.go`)

**Examples:**
```bash
# Single table
make gen-feature TABLES=products FEATURE=products

# Multiple related tables
make gen-feature TABLES=orders,order_items FEATURE=orders
```

### 2. Generate Models Only

```bash
make gen-model TABLES=table_name[,table_name2,...]
```

Generates GORM model structs with proper tags and BeforeCreate hooks.

**Output:** `internal/models/{entity}.go`

**Examples:**
```bash
# Single model
make gen-model TABLES=users

# Multiple models
make gen-model TABLES=users,roles,permissions
```

### 3. Generate Service Layer Only

```bash
make gen-service TABLES=table_name FEATURE=feature_name
```

Generates business logic layer with CRUD operations.

**Output:** `features/{feature}/service.{feature}.go`

### 4. Generate Handler Layer Only

```bash
make gen-handler TABLES=table_name FEATURE=feature_name
```

Generates HTTP handlers with Gin framework integration.

**Output:** `features/{feature}/handler.{feature}.go`

### 5. Generate Repository Layer Only

```bash
make gen-repository TABLES=table_name FEATURE=feature_name
```

Generates data access layer with GORM queries.

**Output:** `features/{feature}/repository.{feature}.go`

## Generation Types

### Type: `models`

**Command:** `go run cmd/codegen/main.go --type=models --table=users`

**Generates:**
- GORM model struct
- JSON tags for API serialization
- GORM tags (primaryKey, not null, timestamps)
- BeforeCreate hook for UUID generation (if applicable)

**Example Output:**
```go
package models

import (
    "github.com/google/uuid"
    "gorm.io/gorm"
    "time"
)

type User struct {
    ID        uuid.UUID  `json:"id" gorm:"type:char(36);primaryKey"`
    Name      string     `json:"name" gorm:"not null"`
    Email     string     `json:"email" gorm:"not null"`
    Password  string     `json:"password" gorm:"not null"`
    CreatedAt time.Time  `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
    DeletedAt *time.Time `json:"deleted_at" gorm:"index"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
    if u.ID == uuid.Nil {
        u.ID = uuid.New()
    }
    return nil
}
```

### Type: `feature`

**Command:** `go run cmd/codegen/main.go --type=feature --table=orders --feature=orders`

**Generates:**
1. **Domain DTOs** (`domain.{entity}.go`):
   - `Create{Entity}Request` - Fields for creation (excludes: id, timestamps)
   - `Update{Entity}Request` - Fields for updates (pointer types for optionality)
   - `List{Entity}Query` - Pagination and search parameters
   - `{Entity}Response` - Response DTO (excludes: password, deleted_at)
   - Helper methods: `ToModel()`, `UpdateModel()`, `FromModel()`

2. **Repository** (`repository.{feature}.go`):
   - Interface: `{Entity}RepositoryInterface`
   - Implementation: `{Entity}Repository`
   - Methods: `Create`, `GetByID`, `GetAll`, `Update`, `Delete`

3. **Service** (`service.{feature}.go`):
   - Interface: `{Entity}ServiceInterface`
   - Implementation: `{Entity}Service`
   - Business logic layer with validation
   - Methods: `Create`, `GetByID`, `GetAll`, `Update`, `Delete`

4. **Handler** (`handler.{feature}.go`):
   - HTTP handlers using Gin
   - Request validation
   - Response formatting
   - Methods: `Create`, `GetByID`, `GetAll`, `Update`, `Delete`

5. **Feature Factory** (`main.{feature}.go`):
   - Initializes all layers
   - Dependency injection setup

## How It Works

### 1. Database Connection

The codegen tool connects to your database using the configuration in `.env`:

```go
cfg := config.GetConfig()
database.InitDatabase(cfg)
```

### 2. Schema Introspection

The scanner reads table metadata using GORM's migrator:

```go
func ScanTable(tableName string) (*TableSchema, error) {
    columnTypes, err := db.Migrator().ColumnTypes(tableName)
    // Process column information
}
```

**Captured Information:**
- Column names and types
- Nullability constraints
- Primary keys
- Default values
- Column lengths (for validation)
- Foreign key relationships

### 3. Type Mapping

Database types are automatically mapped to Go types:

**MySQL Type Mapping:**
- `CHAR(36)` → `uuid.UUID`
- `VARCHAR/TEXT` → `string`
- `INT/BIGINT` → `int/int64`
- `TIMESTAMP/DATETIME` → `time.Time`
- `TINYINT(1)/BOOLEAN` → `bool`
- `DECIMAL/FLOAT` → `float64`

**PostgreSQL Type Mapping:**
- `UUID` → `uuid.UUID`
- `VARCHAR/TEXT/CHARACTER` → `string`
- `INTEGER/BIGINT/SMALLINT` → `int/int64/int16`
- `TIMESTAMP/TIMESTAMPTZ/DATE` → `time.Time`
- `BOOLEAN` → `bool`
- `NUMERIC/DECIMAL/REAL/DOUBLE` → `float64/float32`
- `JSON/JSONB` → `string`

### 4. Relationship Detection

The scanner automatically detects:

**Many-to-One (Belongs To):**
- Columns ending with `_id` (e.g., `user_id`, `category_id`)
- References found table in database

**One-to-Many (Has Many):**
- Reverse lookup in other tables
- Example: `orders` table has `user_id` → User has many Orders

### 5. Validation Generation

Validation rules are inferred from schema:

```go
func generateValidationRules(col scanner.ColumnInfo) string {
    var rules []string

    if !col.Nullable && !isTimestampField(col.Name) {
        rules = append(rules, "required")
    }

    if col.Length != nil && (col.Type == "varchar" || col.Type == "char") {
        rules = append(rules, fmt.Sprintf("max=%d", *col.Length))
    }

    if col.Name == "email" {
        rules = append(rules, "email")
    }

    return strings.Join(rules, ",")
}
```

**Generated Validations:**
- `required` - Non-nullable columns (except timestamps)
- `max={n}` - Based on VARCHAR/TEXT length
- `email` - Email columns
- `uuid` - UUID fields

### 6. Template Rendering

Enhanced template data combines schema introspection with static boilerplate:

```go
type EnhancedTemplateData struct {
    // Static
    EntityName        string
    FeatureName       string

    // Dynamic from schema
    Fields            []SchemaField
    Relationships     []Relationship
    SearchableFields  []SchemaField

    // Metadata
    HasUUIDPrimaryKey bool
    HasSoftDelete     bool
    HasTimestamps     bool
}
```

## Generated File Structure

After running `make gen-feature TABLES=products FEATURE=products`:

```
├── internal/models/
│   └── product.go                    # GORM model
├── features/products/
│   ├── domain.product.go             # DTOs (Create, Update, Response, Query)
│   ├── repository.products.go        # Data access layer
│   ├── service.products.go           # Business logic
│   ├── handler.products.go           # HTTP handlers
│   └── main.products.go              # Feature initialization
```

### Flat Structure Convention

Files follow the pattern: `{type}.{feature}.go`

**Rationale:**
- Easy to locate files by type
- Clear separation of concerns
- Consistent with existing auth/users features

## Database Schema Introspection

### Field Classification

The generator automatically determines field inclusion:

**Create Request Fields:**
- ✅ Include: Regular business fields
- ❌ Exclude: `id`, `created_at`, `updated_at`, `deleted_at`

**Update Request Fields:**
- ✅ Include: Business fields + `updated_at`
- ❌ Exclude: `id`, `created_at`, `deleted_at`
- 🔄 Pointer Types: Optional updates (nil = not changed)

**Response Fields:**
- ✅ Include: All fields except sensitive/internal
- ❌ Exclude: `password`, `deleted_at`

### Searchable Fields

Text-based fields are marked as searchable:
- `VARCHAR`, `CHAR`, `TEXT` types
- Excludes: `password`, `token`, `secret`

Used in `List{Entity}Query` for filtering.

## Templates

Templates are located in `cmd/codegen/templates/`:

### Available Templates

1. **domain.tmpl** - DTO generation
2. **model.tmpl** - GORM model generation
3. **service.tmpl** - Service layer
4. **handler.tmpl** - HTTP handlers
5. **repository.tmpl** - Data access
6. **feature.tmpl** - Feature factory

### Template Data Structure

```go
type EnhancedTemplateData struct {
    EntityName        string        // "Product"
    EntityLower       string        // "product"
    EntityPlural      string        // "Products"
    EntityLowerPlural string        // "products"
    FeatureName       string        // "products"

    Fields            []SchemaField // All table columns
    SearchableFields  []SchemaField // Text columns for search
    Relationships     []Relationship // FK relationships

    HasUUIDPrimaryKey bool
    HasSoftDelete     bool
    HasTimestamps     bool
}
```

### Customizing Templates

**Location:** `cmd/codegen/templates/{name}.tmpl`

**Edit templates to:**
- Add custom methods
- Change naming conventions
- Add additional imports
- Modify validation logic

**After editing, re-run generation:**
```bash
make gen-feature TABLES=products FEATURE=products
```

## Examples

### Example 1: Simple CRUD Feature

**Database Table:**
```sql
CREATE TABLE products (
    id CHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL,
    stock INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

**Command:**
```bash
make gen-feature TABLES=products FEATURE=products
```

**Generated Domain DTO:**
```go
type CreateProductRequest struct {
    Name        string  `json:"name" validate:"required,max=100"`
    Description string  `json:"description"`
    Price       float64 `json:"price" validate:"required"`
    Stock       int     `json:"stock"`
}

type UpdateProductRequest struct {
    ID          uuid.UUID `uri:"id" validate:"required,uuid"`
    Name        *string   `json:"name" validate:"max=100"`
    Description *string   `json:"description"`
    Price       *float64  `json:"price"`
    Stock       *int      `json:"stock"`
}

type ProductResponse struct {
    ID          uuid.UUID `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    Price       float64   `json:"price"`
    Stock       int       `json:"stock"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

### Example 2: Multi-Table Feature (Relationships)

**Database Tables:**
```sql
CREATE TABLE orders (
    id CHAR(36) PRIMARY KEY,
    user_id CHAR(36) NOT NULL,
    order_number VARCHAR(50) NOT NULL,
    total_amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE order_items (
    id CHAR(36) PRIMARY KEY,
    order_id CHAR(36) NOT NULL,
    product_id CHAR(36) NOT NULL,
    quantity INT NOT NULL,
    unit_price DECIMAL(10,2) NOT NULL,
    subtotal DECIMAL(10,2) NOT NULL,
    FOREIGN KEY (order_id) REFERENCES orders(id),
    FOREIGN KEY (product_id) REFERENCES products(id)
);
```

**Command:**
```bash
make gen-feature TABLES=orders,order_items FEATURE=orders
```

**Result:**
- Generates models for both `Order` and `OrderItem`
- Detects relationships:
  - Order belongs to User
  - Order has many OrderItems
  - OrderItem belongs to Order
  - OrderItem belongs to Product
- Creates separate domain files:
  - `domain.order.go`
  - `domain.orderitem.go`
- Single service/handler/repository handling both entities

### Example 3: Generate Models for Multiple Tables

**Command:**
```bash
make gen-model TABLES=categories,tags,product_tags
```

**Result:**
```
internal/models/
├── category.go
├── tag.go
└── producttag.go
```

Useful when you only need model definitions without full CRUD operations.

### Example 4: Layer-by-Layer Generation

Useful when you want to generate layers incrementally or regenerate specific layers:

```bash
# Step 1: Generate models
make gen-model TABLES=customers

# Step 2: Generate repository
make gen-repository TABLES=customers FEATURE=customers

# Step 3: Generate service
make gen-service TABLES=customers FEATURE=customers

# Step 4: Generate handler
make gen-handler TABLES=customers FEATURE=customers
```

## Best Practices

### 1. Database Design

**Follow conventions for better generation:**

- Use `id` as primary key (UUID recommended)
- Name foreign keys as `{table_singular}_id` (e.g., `user_id`, `category_id`)
- Include standard timestamps: `created_at`, `updated_at`, `deleted_at`
- Use meaningful column names matching Go conventions

**Good Example:**
```sql
CREATE TABLE products (
    id CHAR(36) PRIMARY KEY,
    category_id CHAR(36) NOT NULL,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### 2. Feature Naming

- Use plural names for features: `products`, `orders`, `users`
- Match feature name to primary table (singular → plural)
- Use lowercase for feature directories

### 3. Table Selection

**Single Table:**
```bash
make gen-feature TABLES=products FEATURE=products
```

**Related Tables:**
```bash
# Primary table first, related tables after
make gen-feature TABLES=orders,order_items FEATURE=orders
```

### 4. Iterative Development

1. **Design schema first** - Create migrations
2. **Run migrations** - `make migrate-up`
3. **Generate code** - `make gen-feature`
4. **Customize** - Edit generated code as needed
5. **Test** - Add tests for business logic

### 5. Version Control

**Commit generated code:**
- ✅ Models (foundational)
- ✅ Initial feature structure
- ✅ Domain DTOs (base)

**Review before committing:**
- Handler business logic
- Service validations
- Repository query optimizations

### 6. Post-Generation Tasks

After generation, you typically need to:

1. **Register routes** in `routes/` directory
2. **Add validation rules** specific to business logic
3. **Implement search/filter** in repository
4. **Add authorization** checks in handlers
5. **Write tests** for services and handlers
6. **Update API documentation**

## Troubleshooting

### Issue: "Table not found"

**Cause:** Table doesn't exist in database

**Solution:**
```bash
# Check if table exists
make migrate-version

# Run migrations if needed
make migrate-up

# Verify table in database
# MySQL: SHOW TABLES;
# PostgreSQL: \dt
```

### Issue: "Failed to connect to database"

**Cause:** Database credentials incorrect or database not running

**Solution:**
```bash
# Check .env file
cat .env | grep DB_

# Test database connection
# MySQL: mysql -u $DB_USER -p$DB_PASSWORD -h $DB_HOST -P $DB_PORT $DB_NAME
# PostgreSQL: psql -U $DB_USER -h $DB_HOST -p $DB_PORT -d $DB_NAME
```

### Issue: "Model file already exists"

**Behavior:** Generator skips existing models to prevent overwriting

**Solution:**
- Delete or rename existing model file if you want to regenerate
- Or edit the model manually

### Issue: Generated code has import errors

**Cause:** Missing dependencies or wrong import paths

**Solution:**
```bash
# Format imports
make fmt

# Install missing packages
go mod tidy
```

### Issue: Validation rules not generating

**Cause:** Column metadata not available or type mapping failed

**Solution:**
- Check database column types are supported
- Review `scanner/schema.go` type mappings
- Add custom validation in domain DTOs after generation

### Issue: Relationships not detected

**Cause:** Foreign key naming doesn't match convention

**Expected Convention:**
- Column name: `{table_singular}_id`
- Referenced table: `{table_plural}` or `{table_singular}`

**Example:**
```sql
-- ✅ Good - Will detect relationship
user_id -> users table

-- ❌ Bad - Won't detect
userId -> users table
uid -> users table
```

### Issue: Generated code doesn't compile

**Common causes:**

1. **Missing imports** - Run `make fmt`
2. **Type mismatches** - Check database type mappings
3. **Syntax errors in templates** - Review template files

**Solution:**
```bash
# Check errors
go build ./...

# Format code
make fmt

# Run linter
make lint

# Fix issues and rebuild
make check
```

## Advanced Usage

### Direct CLI Usage

You can bypass Make commands for more control:

```bash
# Generate with direct CLI
go run cmd/codegen/main.go \
  --type=feature \
  --table=products,product_variants \
  --feature=products

# Multiple tables with comma separation
go run cmd/codegen/main.go \
  --type=models \
  --table=users,roles,permissions
```

### Extending the Generator

**Add custom template functions:**

Edit `cmd/codegen/generator/schema.go`:

```go
// Add custom helper function
func customTransform(s string) string {
    // Your logic
    return transformed
}

// Use in buildEnhancedTemplateData
```

**Add new generation types:**

Edit `cmd/codegen/main.go`:

```go
case "custom":
    return generator.GenerateCustom(tables, featureName)
```

### Template Variables Reference

**Available in all templates:**

- `{{.EntityName}}` - Capitalized entity (e.g., "Product")
- `{{.EntityLower}}` - Lowercase entity (e.g., "product")
- `{{.EntityPlural}}` - Plural entity (e.g., "Products")
- `{{.EntityLowerPlural}}` - Lowercase plural (e.g., "products")
- `{{.FeatureName}}` - Feature name (e.g., "products")

**Schema-specific (domain templates):**

- `{{.Fields}}` - All table columns
- `{{.SearchableFields}}` - Text fields for search
- `{{.Relationships}}` - FK relationships
- `{{.HasUUIDPrimaryKey}}` - Boolean
- `{{.HasSoftDelete}}` - Boolean
- `{{.HasTimestamps}}` - Boolean

**Field properties:**

- `{{.Name}}` - Go field name (e.g., "UserID")
- `{{.Type}}` - Go type (e.g., "uuid.UUID")
- `{{.JSONName}}` - JSON tag (e.g., "user_id")
- `{{.Validation}}` - Validation rules
- `{{.IsCreateField}}` - Include in create request
- `{{.IsUpdateField}}` - Include in update request
- `{{.IsResponseField}}` - Include in response

## Summary

The Venturo Skeleton Go codegen tool provides:

✅ **Schema-driven generation** - Reads actual database structure
✅ **Type-safe code** - Proper Go types from database types
✅ **Validation rules** - Inferred from column constraints
✅ **Relationship detection** - Automatic FK detection
✅ **Clean architecture** - Follows project conventions
✅ **Customizable templates** - Modify to fit your needs

**Quick Reference:**

```bash
# Full CRUD feature (most common)
make gen-feature TABLES=products FEATURE=products

# Models only
make gen-model TABLES=users,roles

# Individual layers
make gen-service TABLES=orders FEATURE=orders
make gen-handler TABLES=orders FEATURE=orders
make gen-repository TABLES=orders FEATURE=orders
```

For more information, see:
- `cmd/codegen/` - Source code
- `CLAUDE.md` - Project conventions
- `Makefile` - Available commands