# Adapter Creation Guidelines

This document outlines the standard process for creating adapters in the Venturo Go Skeleton project. Adapters provide abstraction layers for external services and infrastructure components.

## Architecture Overview

The adapter pattern provides clean separation between business logic and infrastructure concerns:
- **Domain Interfaces**: `internal/domains/ports/{service}.go`
- **Adapters**: `pkg/{service}/{adapter_name}/`
- **Core Services**: `internal/services/{service}.go`
- **Feature Integration**: `features/{feature_name}/{service}/`

## Supported Adapter Types

### 1. Email Adapters
**Purpose**: Email sending and templating
**Location**: `pkg/email/{adapter_name}/`
**Examples**: `gomail`, `sendgrid`, `ses`, `mailgun`

### 2. Storage Adapters
**Purpose**: File storage and retrieval
**Location**: `pkg/storage/{adapter_name}/`
**Examples**: `local`, `s3`, `gcs`, `azure`, `minio`

### 3. Message Queue Adapters
**Purpose**: Asynchronous message processing
**Location**: `pkg/queue/{adapter_name}/`
**Examples**: `rabbitmq`, `redis`, `sqs`, `pubsub`, `kafka`

### 4. Cache Adapters
**Purpose**: Caching and session storage
**Location**: `pkg/cache/{adapter_name}/`
**Examples**: `redis`, `memcached`, `inmemory`, `dynamodb`

### 5. Database Adapters
**Purpose**: Database connections and operations
**Location**: `pkg/database/{adapter_name}/`
**Examples**: `postgres`, `mysql`, `mongodb`, `sqlite`

### 6. Search Adapters
**Purpose**: Full-text search and indexing
**Location**: `pkg/search/{adapter_name}/`
**Examples**: `elasticsearch`, `opensearch`, `algolia`, `meilisearch`

### 7. Payment Adapters
**Purpose**: Payment processing
**Location**: `pkg/payment/{adapter_name}/`
**Examples**: `stripe`, `paypal`, `square`, `razorpay`

### 8. SMS/Notification Adapters
**Purpose**: SMS and push notifications
**Location**: `pkg/notification/{adapter_name}/`
**Examples**: `twilio`, `fcm`, `apns`, `sns`

## General Adapter Creation Process

### 1. Define Domain Interface

Create or update the port interface in `internal/domains/ports/{service}.go`:

```go
package ports

// {Service}Adapter defines the interface for {service} operations
type {Service}Adapter interface {
    // Core operations
    Connect() error
    Disconnect() error
    HealthCheck() error
    
    // Service-specific methods
    {Operation}(params {OperationParams}) (*{OperationResult}, error)
}

// Common data structures
type {Service}Config struct {
    // Common configuration fields
}

type {Service}Result struct {
    // Common result fields
    Success   bool
    Message   string
    Timestamp time.Time
    Error     error
}
```

### 2. Create Adapter Directory Structure

```
pkg/{service}/{adapter_name}/
├── adapter.go          # Main adapter implementation
├── config.go          # Configuration struct (if complex)
├── client.go          # Client wrapper (if needed)
├── types.go           # Adapter-specific types
├── errors.go          # Adapter-specific errors
├── README.md          # Documentation
└── examples/          # Usage examples
    └── basic.go
```

### 3. Implement Adapter

#### Basic Template Structure

```go
package {adapter_name}

import (
    "context"
    "fmt"
    "time"
    
    "venturo-go-skeleton/internal/domains/ports"
    // Add adapter-specific imports
)

// Config holds configuration for {AdapterName}
type Config struct {
    // Connection settings
    Host     string `json:"host"`
    Port     int    `json:"port"`
    Username string `json:"username"`
    Password string `json:"password"`
    
    // Adapter-specific settings
    Database string `json:"database,omitempty"`
    Region   string `json:"region,omitempty"`
    APIKey   string `json:"api_key,omitempty"`
    
    // Performance settings
    MaxConnections int           `json:"max_connections"`
    Timeout        time.Duration `json:"timeout"`
    RetryAttempts  int           `json:"retry_attempts"`
}

// Adapter implements {Service}Adapter interface
type Adapter struct {
    config Config
    client interface{} // Replace with actual client type
    logger interface{} // Logger interface
}

// NewAdapter creates a new {AdapterName} adapter
func NewAdapter(config Config) (*Adapter, error) {
    if err := validateConfig(config); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }
    
    adapter := &Adapter{
        config: config,
    }
    
    if err := adapter.initializeClient(); err != nil {
        return nil, fmt.Errorf("failed to initialize client: %w", err)
    }
    
    return adapter, nil
}

// Connect establishes connection to the service
func (a *Adapter) Connect() error {
    // Implement connection logic
    return nil
}

// Disconnect closes connection to the service
func (a *Adapter) Disconnect() error {
    // Implement disconnection logic
    return nil
}

// HealthCheck verifies service availability
func (a *Adapter) HealthCheck() error {
    // Implement health check logic
    return nil
}

// Service-specific methods implementation
func (a *Adapter) {Operation}(ctx context.Context, params *{OperationParams}) (*{OperationResult}, error) {
    // Implement operation logic
    return &{OperationResult}{
        Success:   true,
        Message:   "Operation completed successfully",
        Timestamp: time.Now(),
    }, nil
}

// Helper methods
func validateConfig(config Config) error {
    // Validate required configuration fields
    return nil
}

func (a *Adapter) initializeClient() error {
    // Initialize adapter-specific client
    return nil
}
```

### 4. Configuration Integration

#### Add to Main Config

In `internal/config/config.go`:

```go
type Config struct {
    // Existing configs...
    
    {Service} {Service}Config `mapstructure:"{service}"`
}

type {Service}Config struct {
    Provider string `mapstructure:"{SERVICE}_PROVIDER"`
    
    // Common settings
    Host     string `mapstructure:"{SERVICE}_HOST"`
    Port     int    `mapstructure:"{SERVICE}_PORT"`
    Username string `mapstructure:"{SERVICE}_USERNAME"`
    Password string `mapstructure:"{SERVICE}_PASSWORD"`
    
    // Adapter-specific settings
    {AdapterName}APIKey    string `mapstructure:"{SERVICE}_{ADAPTER_NAME}_API_KEY"`
    {AdapterName}Region    string `mapstructure:"{SERVICE}_{ADAPTER_NAME}_REGION"`
    // ... other adapter-specific fields
}
```

#### Environment Variables

Add to `.env.example`:

```bash
# {Service} Configuration
{SERVICE}_PROVIDER={adapter_name}

# Common {Service} Settings
{SERVICE}_HOST=localhost
{SERVICE}_PORT=5432
{SERVICE}_USERNAME=user
{SERVICE}_PASSWORD=password

# {AdapterName} Specific Settings
{SERVICE}_{ADAPTER_NAME}_API_KEY=your-api-key
{SERVICE}_{ADAPTER_NAME}_REGION=us-east-1
```

### 5. Service Layer Integration

Create or update `internal/services/{service}.go`:

```go
package services

import (
    "venturo-go-skeleton/internal/domains/ports"
)

type {Service}Service struct {
    adapter ports.{Service}Adapter
    config  {Service}Config
}

func New{Service}Service(adapter ports.{Service}Adapter, config {Service}Config) *{Service}Service {
    return &{Service}Service{
        adapter: adapter,
        config:  config,
    }
}

func (s *{Service}Service) {Operation}(params *{OperationParams}) (*{OperationResult}, error) {
    return s.adapter.{Operation}(params)
}

func (s *{Service}Service) HealthCheck() error {
    return s.adapter.HealthCheck()
}
```

### 6. Main Application Integration

Update `cmd/api/main.go`:

```go
func init{Service}Service(cfg *config.Config) *services.{Service}Service {
    var adapter ports.{Service}Adapter
    var err error
    
    switch cfg.{Service}.Provider {
    case "{adapter_name}":
        adapter, err = {adapter_name}.NewAdapter({adapter_name}.Config{
            Host:     cfg.{Service}.Host,
            Port:     cfg.{Service}.Port,
            Username: cfg.{Service}.Username,
            Password: cfg.{Service}.Password,
            APIKey:   cfg.{Service}.{AdapterName}APIKey,
            Region:   cfg.{Service}.{AdapterName}Region,
        })
    default:
        log.Fatalf("Unsupported {service} provider: %s", cfg.{Service}.Provider)
    }
    
    if err != nil {
        log.Fatalf("Failed to initialize {service} adapter: %v", err)
    }
    
    if err := adapter.Connect(); err != nil {
        log.Fatalf("Failed to connect to {service}: %v", err)
    }
    
    return services.New{Service}Service(adapter, cfg.{Service})
}
```

## Adapter-Specific Guidelines

### Storage Adapters

**Interface Definition**:
```go
type StorageAdapter interface {
    Upload(ctx context.Context, key string, data io.Reader, metadata map[string]string) error
    Download(ctx context.Context, key string) (io.ReadCloser, error)
    Delete(ctx context.Context, key string) error
    Exists(ctx context.Context, key string) (bool, error)
    List(ctx context.Context, prefix string) ([]StorageObject, error)
    GetURL(ctx context.Context, key string, expiry time.Duration) (string, error)
}
```

**Common Operations**:
- File upload/download
- Metadata management
- Pre-signed URLs
- Bucket/container management

### Queue Adapters

**Interface Definition**:
```go
type QueueAdapter interface {
    Publish(ctx context.Context, topic string, message []byte, headers map[string]string) error
    Subscribe(ctx context.Context, topic string, handler MessageHandler) error
    CreateTopic(ctx context.Context, topic string, config TopicConfig) error
    DeleteTopic(ctx context.Context, topic string) error
    GetQueueInfo(ctx context.Context, topic string) (*QueueInfo, error)
}
```

**Common Operations**:
- Message publishing/consuming
- Topic/queue management
- Dead letter queues
- Message acknowledgment

### Cache Adapters

**Interface Definition**:
```go
type CacheAdapter interface {
    Set(ctx context.Context, key string, value interface{}, expiry time.Duration) error
    Get(ctx context.Context, key string) (interface{}, error)
    Delete(ctx context.Context, key string) error
    Exists(ctx context.Context, key string) (bool, error)
    Clear(ctx context.Context) error
    Keys(ctx context.Context, pattern string) ([]string, error)
}
```

**Common Operations**:
- Key-value operations
- Expiration management
- Pattern matching
- Atomic operations

### Search Adapters

**Interface Definition**:
```go
type SearchAdapter interface {
    Index(ctx context.Context, index string, id string, document interface{}) error
    Search(ctx context.Context, index string, query SearchQuery) (*SearchResult, error)
    Delete(ctx context.Context, index string, id string) error
    CreateIndex(ctx context.Context, index string, mapping IndexMapping) error
    DeleteIndex(ctx context.Context, index string) error
}
```

**Common Operations**:
- Document indexing
- Full-text search
- Aggregations
- Index management

## Testing Requirements

### Unit Tests

Create comprehensive tests for each adapter:

```go
// pkg/{service}/{adapter_name}/adapter_test.go
package {adapter_name}_test

import (
    "context"
    "testing"
    "time"
    
    "venturo-go-skeleton/pkg/{service}/{adapter_name}"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestAdapter_Connect(t *testing.T) {
    config := {adapter_name}.Config{
        Host:     "localhost",
        Port:     5432,
        Username: "test",
        Password: "test",
    }
    
    adapter, err := {adapter_name}.NewAdapter(config)
    require.NoError(t, err)
    
    err = adapter.Connect()
    assert.NoError(t, err)
    
    // Cleanup
    defer adapter.Disconnect()
}

func TestAdapter_{Operation}(t *testing.T) {
    // Test specific operations
}

func TestAdapter_HealthCheck(t *testing.T) {
    // Test health check functionality
}
```

### Integration Tests

```go
// tests/integration/{service}_test.go
package integration_test

import (
    "testing"
    // Test with real service instances
)

func TestIntegration_{Service}(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }
    
    // Integration test with real service
}
```

## Documentation Requirements

### Adapter README

Create `pkg/{service}/{adapter_name}/README.md`:

```markdown
# {AdapterName} {Service} Adapter

Brief description of the adapter and the service it integrates with.

## Configuration

### Required Environment Variables
- `{SERVICE}_HOST`: Service host address
- `{SERVICE}_PORT`: Service port number
- `{SERVICE}_USERNAME`: Authentication username
- `{SERVICE}_PASSWORD`: Authentication password

### Optional Environment Variables
- `{SERVICE}_{ADAPTER_NAME}_API_KEY`: API key for enhanced features
- `{SERVICE}_{ADAPTER_NAME}_REGION`: Service region

## Features

- [ ] Core operations (connect, disconnect, health check)
- [ ] {Service}-specific operations
- [ ] Connection pooling
- [ ] Retry logic
- [ ] Metrics and monitoring
- [ ] Authentication support

## Usage Example

```go
config := {adapter_name}.Config{
    Host:     "localhost",
    Port:     5432,
    Username: "user",
    Password: "password",
}

adapter, err := {adapter_name}.NewAdapter(config)
if err != nil {
    log.Fatal(err)
}

if err := adapter.Connect(); err != nil {
    log.Fatal(err)
}
defer adapter.Disconnect()

// Use adapter operations...
```

## Limitations

List any known limitations or considerations.

## Performance Characteristics

- Connection pooling: Yes/No
- Concurrent operations: Supported/Limited
- Batch operations: Supported/Not supported
- Memory usage: Low/Medium/High
```

## Best Practices

### 1. Error Handling
- Use typed errors for different failure modes
- Wrap external errors with context
- Implement exponential backoff for retries
- Log errors with appropriate levels

### 2. Configuration Management
- Validate all required configuration fields
- Provide sensible defaults where possible
- Support both environment variables and config files
- Document all configuration options

### 3. Connection Management
- Implement proper connection pooling
- Handle connection timeouts gracefully
- Provide connection health monitoring
- Support graceful shutdown

### 4. Performance Optimization
- Use connection pooling for HTTP clients
- Implement request batching where possible
- Add metrics and monitoring
- Consider async operations for high throughput

### 5. Security
- Never log sensitive credentials
- Use secure connection protocols (TLS/SSL)
- Implement proper authentication
- Validate all input parameters

### 6. Monitoring and Observability
- Add structured logging
- Implement health checks
- Expose metrics (if monitoring system exists)
- Support distributed tracing

## Integration Checklist

When creating any new adapter:

### Interface Compliance
- [ ] Implements required adapter interface completely
- [ ] All methods handle context cancellation
- [ ] Proper error handling and propagation
- [ ] Supports graceful shutdown

### Configuration
- [ ] Validates required configuration fields
- [ ] Provides meaningful error messages for invalid config
- [ ] Supports environment variable configuration
- [ ] Documents all configuration options

### Testing
- [ ] Unit tests with >80% coverage
- [ ] Integration tests with real service
- [ ] Error scenario testing
- [ ] Performance/load testing (if applicable)

### Documentation
- [ ] Comprehensive README with examples
- [ ] API documentation for public methods
- [ ] Configuration documentation
- [ ] Troubleshooting guide

### Code Quality
- [ ] Follows Go best practices and idioms
- [ ] Uses consistent naming conventions
- [ ] Proper package structure and organization
- [ ] No hardcoded values or magic numbers

### Security
- [ ] Secure credential handling
- [ ] Input validation and sanitization
- [ ] Secure communication protocols
- [ ] No sensitive data in logs

### Performance
- [ ] Efficient resource usage
- [ ] Proper connection management
- [ ] Timeout configuration
- [ ] Memory leak prevention

## Future Considerations

### Advanced Features
Consider implementing these features for production-ready adapters:

1. **Circuit Breaker Pattern**: Prevent cascading failures
2. **Metrics Collection**: Performance and health metrics
3. **Distributed Tracing**: Request tracing across services
4. **Configuration Hot Reloading**: Dynamic configuration updates
5. **Multi-tenancy Support**: Namespace isolation
6. **Backup/Failover**: High availability configurations

### Monitoring Integration
- Health check endpoints
- Prometheus metrics
- Custom dashboards
- Alert configurations

### Advanced Error Handling
- Retry with exponential backoff
- Circuit breaker implementation
- Graceful degradation
- Error rate limiting