# Frequently Asked Questions (FAQ)

Common questions and troubleshooting tips for the Go microservice boilerplate.

## Table of Contents

- [General Questions](#general-questions)
- [Setup & Installation](#setup--installation)
- [Development](#development)
- [Database](#database)
- [Docker & Deployment](#docker--deployment)
- [Performance](#performance)
- [Security](#security)
- [Monitoring](#monitoring)
- [Troubleshooting](#troubleshooting)

---

## General Questions

### Q: What is this project?

**A:** This is a production-ready Go microservice boilerplate that includes:
- Clean architecture with domain-driven design
- RESTful API with Gin framework
- Distributed tracing with Jaeger
- Metrics with Prometheus
- Structured logging with Zap
- PostgreSQL database with migrations
- Docker and Kubernetes support
- Comprehensive testing and CI/CD

### Q: What Go version is required?

**A:** Go 1.21 or higher is required. Check your version with `go version`.

### Q: Is this suitable for production?

**A:** Yes! This boilerplate follows production best practices including:
- Proper error handling
- Security headers
- Graceful shutdown
- Connection pooling
- Caching strategies
- Comprehensive monitoring
- CI/CD pipelines

### Q: Can I use this for commercial projects?

**A:** Yes, this project is licensed under MIT License, which allows commercial use.

---

## Setup & Installation

### Q: How do I get started quickly?

**A:** Run the setup script:
```bash
./scripts/setup.sh
```

Or manually:
```bash
cp .env.example .env
go mod download
docker-compose up -d
make run
```

### Q: What dependencies do I need?

**A:** Required:
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL (if running without Docker)

Optional:
- Make (for Makefile commands)
- golangci-lint (for linting)
- migrate tool (for migrations)

### Q: Can I run without Docker?

**A:** Yes, but you need to:
1. Install PostgreSQL locally
2. Create database manually
3. Update .env with database credentials
4. Run `go run cmd/server/main.go`

### Q: How do I install development tools?

**A:** Run:
```bash
make install-tools
```

This installs:
- golangci-lint
- migrate
- Other development tools

---

## Development

### Q: How do I add a new API endpoint?

**A:** Follow these steps:

1. **Create model** in `internal/domain/models/`:
```go
type Product struct {
    ID   uuid.UUID `json:"id"`
    Name string    `json:"name"`
}
```

2. **Create repository interface** in `internal/domain/repository/`:
```go
type ProductRepository interface {
    Create(ctx context.Context, product *Product) error
    GetByID(ctx context.Context, id uuid.UUID) (*Product, error)
}
```

3. **Implement repository** in `internal/infrastructure/database/`:
```go
type productRepository struct {
    db *sqlx.DB
}
```

4. **Create service** in `internal/domain/service/`:
```go
type ProductService struct {
    repo ProductRepository
}
```

5. **Create handler** in `internal/api/handlers/`:
```go
func (h *ProductHandler) CreateProduct(c *gin.Context) {
    // Implementation
}
```

6. **Register routes** in `internal/api/router.go`:
```go
products := v1.Group("/products")
{
    products.POST("", productHandler.CreateProduct)
}
```

### Q: How do I add authentication to an endpoint?

**A:** Use the auth middleware:
```go
router.Use(AuthMiddleware(jwtManager))
router.GET("/protected", RequireRole("admin"), handler)
```

### Q: How do I run tests?

**A:**
```bash
# All tests
make test

# Specific package
go test ./internal/domain/service/...

# With coverage
make coverage

# Benchmarks
go test -bench=. ./...
```

### Q: How do I add a database migration?

**A:**
```bash
# Create migration
make migrate-create NAME=add_products_table

# Edit the generated files
# migrations/TIMESTAMP_add_products_table.up.sql
# migrations/TIMESTAMP_add_products_table.down.sql

# Migrations run automatically on startup
# Or manually: migrate -path migrations -database "postgres://..." up
```

---

## Database

### Q: How do I connect to the database?

**A:**
```bash
# Using Docker Compose
docker-compose exec postgres psql -U postgres microservice

# Locally
psql -h localhost -U postgres -d microservice
```

### Q: How do I reset the database?

**A:**
```bash
# Drop and recreate
docker-compose down -v
docker-compose up -d postgres

# Or manually
psql -U postgres -c "DROP DATABASE microservice;"
psql -U postgres -c "CREATE DATABASE microservice;"
```

### Q: How do I backup the database?

**A:**
```bash
# Backup
pg_dump -h localhost -U postgres microservice > backup.sql

# Restore
psql -h localhost -U postgres microservice < backup.sql
```

### Q: Database connection pool keeps exhausting?

**A:** Increase pool size in `.env`:
```env
DATABASE_MAX_OPEN_CONNS=50
DATABASE_MAX_IDLE_CONNS=25
```

Also check for connection leaks - ensure all queries close properly.

---

## Docker & Deployment

### Q: How do I build the Docker image?

**A:**
```bash
make docker-build
# Or
docker build -t go-microservice:latest .
```

### Q: How do I run in production?

**A:** See [DEPLOYMENT.md](DEPLOYMENT.md) for comprehensive guide.

Quick start:
```bash
# Set environment variables
export ENVIRONMENT=production
export DATABASE_PASSWORD=secure-password

# Run with docker-compose
docker-compose up -d app
```

### Q: How do I scale the application?

**A:** The application is stateless and can be scaled horizontally:

**Docker Compose:**
```bash
docker-compose up -d --scale app=3
```

**Kubernetes:**
```bash
kubectl scale deployment go-microservice --replicas=5
```

### Q: Can I deploy to Kubernetes?

**A:** Yes! See deployment manifests in [DEPLOYMENT.md](DEPLOYMENT.md).

### Q: How do I update environment variables?

**A:**
1. Update `.env` file
2. Restart application: `docker-compose restart app`

For Kubernetes, update ConfigMap/Secret and roll out deployment.

---

## Performance

### Q: How can I improve performance?

**A:** Several strategies:

1. **Enable caching** (Redis):
```go
cache := cache.NewRedisCache("localhost:6379", "", 0)
```

2. **Optimize database**:
   - Add indexes
   - Use connection pooling
   - Use prepared statements

3. **Use compression**:
```go
router.Use(middleware.Compression())
```

4. **Profile your code**:
```bash
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof
```

### Q: What's the expected performance?

**A:** On typical hardware (4 CPU, 8GB RAM):
- **Throughput**: 10,000+ requests/second
- **Latency (p50)**: < 5ms
- **Latency (p99)**: < 20ms

See [PERFORMANCE.md](PERFORMANCE.md) for tuning guide.

### Q: How do I profile the application?

**A:**
```bash
# CPU profiling
curl http://localhost:8080/debug/pprof/profile?seconds=30 > cpu.prof
go tool pprof -http=:8081 cpu.prof

# Memory profiling
curl http://localhost:8080/debug/pprof/heap > mem.prof
go tool pprof -http=:8081 mem.prof
```

---

## Security

### Q: How do I secure the API?

**A:** Security is built-in:
- JWT authentication
- Rate limiting
- Security headers
- Input validation
- SQL injection prevention

See [SECURITY.md](SECURITY.md) for comprehensive guide.

### Q: How do I add JWT authentication?

**A:** Already implemented! See:
- `pkg/jwt/` - JWT utilities
- `internal/middleware/auth.go` - Auth middleware
- `internal/api/handlers/auth.go` - Auth endpoints

### Q: How do I rotate secrets?

**A:**
1. Generate new secret
2. Update environment variable
3. Roll out deployment
4. Old tokens expire naturally

### Q: Is the application secure by default?

**A:** Yes, includes:
- Security headers (X-Frame-Options, CSP, etc.)
- HTTPS enforcement
- Rate limiting
- Input validation
- Prepared SQL statements

---

## Monitoring

### Q: How do I access monitoring tools?

**A:** After running `docker-compose up -d`:
- **Jaeger**: http://localhost:16686
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)

### Q: How do I view application logs?

**A:**
```bash
# All logs
docker-compose logs -f app

# Last 100 lines
docker-compose logs --tail=100 app

# Follow logs
kubectl logs -f deployment/go-microservice
```

### Q: How do I trace a specific request?

**A:**
1. Make request with custom request ID:
```bash
curl -H "X-Request-ID: my-trace-123" http://localhost:8080/api/v1/users
```

2. Search in Jaeger UI for "my-trace-123"

### Q: What metrics are available?

**A:** See `/metrics` endpoint:
- `http_requests_total` - Total requests
- `http_request_duration_seconds` - Request latency
- `database_queries_total` - Database queries
- `database_active_connections` - DB connections

---

## Troubleshooting

### Q: Port 8080 already in use

**A:**
```bash
# Find process using port
lsof -i :8080

# Kill process
kill -9 <PID>

# Or change port in .env
SERVER_PORT=8081
```

### Q: Database connection refused

**A:**
```bash
# Check if PostgreSQL is running
docker-compose ps

# Check logs
docker-compose logs postgres

# Restart PostgreSQL
docker-compose restart postgres

# Verify connection
psql -h localhost -U postgres -d microservice
```

### Q: Migrations fail

**A:**
```bash
# Check migration files
ls -la migrations/

# Run migrations manually
migrate -path migrations \
  -database "postgres://postgres:postgres@localhost:5432/microservice?sslmode=disable" \
  up

# Force version if stuck
migrate -path migrations -database "..." force <version>
```

### Q: Tests failing

**A:**
```bash
# Run with verbose output
go test -v ./...

# Run specific test
go test -v -run TestCreateUser ./internal/domain/service/

# Clear test cache
go clean -testcache
```

### Q: Docker build fails

**A:**
```bash
# Clean Docker cache
docker system prune -a

# Build with no cache
docker build --no-cache -t go-microservice:latest .

# Check Docker logs
docker-compose logs
```

### Q: High memory usage

**A:**
1. Check for goroutine leaks:
```bash
curl http://localhost:8080/debug/pprof/goroutine > goroutine.prof
go tool pprof goroutine.prof
```

2. Check for memory leaks:
```bash
curl http://localhost:8080/debug/pprof/heap > heap.prof
go tool pprof heap.prof
```

3. Tune GC:
```bash
export GOGC=50  # More aggressive GC
```

### Q: Application crashes on startup

**A:**
```bash
# Check logs
docker-compose logs app

# Common issues:
# 1. Database not ready - wait and retry
# 2. Invalid configuration - check .env
# 3. Port already in use - change port
# 4. Missing dependencies - run go mod download
```

### Q: Cannot access Jaeger/Prometheus

**A:**
```bash
# Verify services are running
docker-compose ps

# Check if ports are exposed
docker-compose port jaeger 16686
docker-compose port prometheus 9090

# Restart services
docker-compose restart jaeger prometheus
```

---

## Common Errors

### Error: "dial tcp: lookup postgres: no such host"

**Solution**: PostgreSQL container not running or not in same network.
```bash
docker-compose up -d postgres
```

### Error: "pq: password authentication failed"

**Solution**: Incorrect database credentials in `.env`.
```env
DATABASE_PASSWORD=postgres  # Check this matches docker-compose
```

### Error: "listen tcp :8080: bind: address already in use"

**Solution**: Port 8080 is in use.
```bash
# Change port
SERVER_PORT=8081

# Or kill process using port 8080
lsof -i :8080
kill -9 <PID>
```

### Error: "go.mod file not found"

**Solution**: Initialize Go module.
```bash
go mod init github.com/yourusername/your-project
go mod tidy
```

### Error: "cannot find package"

**Solution**: Download dependencies.
```bash
go mod download
```

---

## Getting More Help

### Documentation

- [README.md](../README.md) - Project overview
- [QUICKSTART.md](../QUICKSTART.md) - Quick start guide
- [ARCHITECTURE.md](ARCHITECTURE.md) - Architecture details
- [API.md](API.md) - API documentation
- [DEPLOYMENT.md](DEPLOYMENT.md) - Deployment guide
- [SECURITY.md](SECURITY.md) - Security guide
- [PERFORMANCE.md](PERFORMANCE.md) - Performance tuning

### Community

- GitHub Issues: Report bugs and request features
- GitHub Discussions: Ask questions and share ideas
- Pull Requests: Contribute improvements

### Commercial Support

For commercial support and consulting:
- Email: support@example.com
- Website: https://example.com/support

---

## Didn't find your answer?

Open an issue on GitHub with:
- Clear description of the problem
- Steps to reproduce
- Expected vs actual behavior
- Environment details (OS, Go version, Docker version)
- Relevant logs and error messages

We'll respond as quickly as possible!
