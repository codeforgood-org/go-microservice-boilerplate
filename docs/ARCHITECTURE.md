# Architecture Documentation

## Overview

This microservice follows Clean Architecture principles, ensuring separation of concerns, testability, and maintainability.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         API Layer (HTTP)                         │
│                  ┌──────────────────────────┐                   │
│                  │   Gin HTTP Server        │                   │
│                  └──────────────────────────┘                   │
│                             │                                    │
│                  ┌──────────▼──────────────┐                   │
│                  │   Middleware             │                   │
│                  │  - CORS                  │                   │
│                  │  - Request ID            │                   │
│                  │  - Logging               │                   │
│                  │  - Metrics               │                   │
│                  │  - Tracing               │                   │
│                  │  - Rate Limiting         │                   │
│                  └──────────┬──────────────┘                   │
│                             │                                    │
│                  ┌──────────▼──────────────┐                   │
│                  │   HTTP Handlers          │                   │
│                  │  - User Handler          │                   │
│                  │  - Health Handler        │                   │
│                  └──────────┬──────────────┘                   │
└──────────────────────────────┼──────────────────────────────────┘
                               │
┌──────────────────────────────▼──────────────────────────────────┐
│                      Domain Layer (Business Logic)              │
│                  ┌──────────────────────────┐                   │
│                  │   Service Layer          │                   │
│                  │  - User Service          │                   │
│                  │  - Business Rules        │                   │
│                  │  - Validation            │                   │
│                  └──────────┬──────────────┘                   │
│                             │                                    │
│                  ┌──────────▼──────────────┐                   │
│                  │   Domain Models          │                   │
│                  │  - User                  │                   │
│                  │  - Business Entities     │                   │
│                  └──────────┬──────────────┘                   │
│                             │                                    │
│                  ┌──────────▼──────────────┐                   │
│                  │  Repository Interfaces   │                   │
│                  │  - User Repository       │                   │
│                  └──────────┬──────────────┘                   │
└──────────────────────────────┼──────────────────────────────────┘
                               │
┌──────────────────────────────▼──────────────────────────────────┐
│                   Infrastructure Layer                           │
│                  ┌──────────────────────────┐                   │
│                  │  Repository Impl         │                   │
│                  │  - PostgreSQL            │                   │
│                  └──────────┬──────────────┘                   │
│                             │                                    │
│    ┌───────────┬────────────┴────────────┬──────────────┐     │
│    │           │                         │              │     │
│ ┌──▼───┐  ┌───▼────┐  ┌─────────┐  ┌───▼──────┐  ┌───▼───┐ │
│ │Logger│  │Tracing │  │ Metrics │  │ Database │  │ Cache │ │
│ │ Zap  │  │Jaeger  │  │Prometheus│ │PostgreSQL│  │ Redis │ │
│ └──────┘  └────────┘  └─────────┘  └──────────┘  └───────┘ │
└─────────────────────────────────────────────────────────────────┘
```

## Layer Descriptions

### 1. API Layer (`internal/api/`)

**Responsibility**: HTTP request/response handling

**Components**:
- **Router**: Route definitions and middleware setup
- **Handlers**: HTTP request handlers that parse requests and call services
- **Middleware**: Cross-cutting concerns (logging, metrics, CORS, etc.)

**Dependencies**: Can depend on Domain and Infrastructure layers

**Key Files**:
- `router.go` - Route configuration
- `handlers/user.go` - User endpoints
- `handlers/health.go` - Health check endpoints

### 2. Domain Layer (`internal/domain/`)

**Responsibility**: Business logic and rules

**Components**:
- **Models**: Core business entities
- **Services**: Business logic implementation
- **Repository Interfaces**: Data access contracts

**Dependencies**: No dependencies on other layers (pure business logic)

**Key Files**:
- `models/user.go` - User entity
- `service/user_service.go` - User business logic
- `repository/user_repository.go` - Repository interface

### 3. Infrastructure Layer (`internal/infrastructure/`)

**Responsibility**: External integrations and technical implementations

**Components**:
- **Database**: Database connections and implementations
- **Logging**: Structured logging setup
- **Tracing**: Distributed tracing configuration
- **Metrics**: Metrics collection

**Dependencies**: Implements interfaces from Domain layer

**Key Files**:
- `database/postgres.go` - Database connection
- `database/user_repository_impl.go` - Repository implementation
- `logging/logger.go` - Logger setup
- `tracing/tracing.go` - Tracing setup
- `metrics/metrics.go` - Prometheus metrics

## Design Patterns

### 1. Repository Pattern

Abstracts data access logic from business logic.

```go
// Interface in domain layer
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    GetByID(ctx context.Context, id uuid.UUID) (*User, error)
}

// Implementation in infrastructure layer
type userRepository struct {
    db *sqlx.DB
}

func (r *userRepository) Create(ctx context.Context, user *User) error {
    // Database-specific implementation
}
```

### 2. Dependency Injection

Dependencies are injected through constructors.

```go
func NewUserService(repo repository.UserRepository, logger *zap.Logger) *UserService {
    return &UserService{
        repo:   repo,
        logger: logger,
    }
}
```

### 3. Middleware Pattern

Cross-cutting concerns are implemented as middleware.

```go
router.Use(middleware.RequestID())
router.Use(middleware.Logger(logger))
router.Use(middleware.Metrics())
```

## Data Flow

### Request Flow

1. **HTTP Request** → Gin Router
2. **Middleware Chain** → Request ID, Logging, Metrics, Tracing
3. **Handler** → Parse and validate request
4. **Service** → Execute business logic
5. **Repository** → Data access
6. **Database** → Persist/retrieve data
7. **Response** ← Return through same chain

### Example: Create User Flow

```
Client Request (POST /api/v1/users)
    │
    ▼
Middleware (Request ID, Logging, Metrics)
    │
    ▼
UserHandler.CreateUser()
    │
    ├─> Validate request
    │
    ▼
UserService.CreateUser()
    │
    ├─> Check business rules
    ├─> Check for duplicates
    │
    ▼
UserRepository.Create()
    │
    ▼
PostgreSQL Database
    │
    ▼
Response with created user
```

## Database Design

### Users Table

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) UNIQUE NOT NULL,
    full_name VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_username ON users(username);
```

## Observability

### 1. Logging

- **Library**: Zap (structured logging)
- **Format**: JSON in production, console in development
- **Fields**: request_id, method, path, status, latency, error

### 2. Metrics

- **Library**: Prometheus
- **Endpoint**: `/metrics`
- **Metrics**:
  - `http_requests_total` - Counter
  - `http_request_duration_seconds` - Histogram
  - `database_queries_total` - Counter
  - `database_query_duration_seconds` - Histogram
  - `database_active_connections` - Gauge

### 3. Tracing

- **Library**: OpenTelemetry
- **Backend**: Jaeger
- **Traces**: All HTTP requests and database queries

### 4. Health Checks

- `/health` - Liveness probe (app is running)
- `/ready` - Readiness probe (app is ready to serve traffic)

## Configuration

Configuration follows the 12-factor app methodology:

1. **Config File** (`config.yaml`) - Defaults
2. **Environment Variables** - Override config file
3. **Viper** - Unified configuration management

## Security Considerations

### 1. Input Validation

- All inputs validated at handler level
- Custom validators in `pkg/validator/`

### 2. SQL Injection Prevention

- Parameterized queries using sqlx
- No string concatenation for SQL

### 3. Error Handling

- Custom error types in `pkg/errors/`
- No sensitive information in error responses
- Detailed logging for debugging

### 4. Rate Limiting

- Per-IP rate limiting middleware
- Configurable limits

## Testing Strategy

### 1. Unit Tests

- Test business logic in isolation
- Mock external dependencies
- Target: >80% coverage

### 2. Integration Tests

- Test API endpoints end-to-end
- Use test database
- Test database transactions

### 3. Test Structure

```
service/
├── user_service.go
└── user_service_test.go  # Unit tests with mocks
```

## Scalability Considerations

### 1. Horizontal Scaling

- Stateless design
- Can run multiple instances behind load balancer
- Database connection pooling

### 2. Database Optimization

- Connection pooling
- Indexed queries
- Prepared statements

### 3. Caching (Future)

- Redis integration ready
- Cache warming strategies
- TTL management

## Deployment

### Container Orchestration

- Kubernetes ready
- Health check endpoints for probes
- Graceful shutdown handling

### Environment Variables

- All configuration via environment variables
- No hardcoded credentials
- Separate configs for dev/staging/prod

## Future Enhancements

1. **Authentication/Authorization**
   - JWT token support
   - OAuth2 integration
   - Role-based access control (RBAC)

2. **Caching**
   - Redis integration
   - Cache invalidation strategies
   - Distributed caching

3. **Message Queue**
   - RabbitMQ/Kafka integration
   - Async processing
   - Event-driven architecture

4. **API Documentation**
   - OpenAPI/Swagger
   - Auto-generated docs
   - Interactive API explorer

## Conclusion

This architecture provides:
- **Maintainability** through separation of concerns
- **Testability** through dependency injection
- **Scalability** through stateless design
- **Observability** through comprehensive monitoring
- **Production-readiness** through best practices
