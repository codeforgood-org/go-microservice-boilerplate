# Quick Start Guide

Get up and running with the Go Microservice in 5 minutes!

## Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Make (optional)

## 1. Clone and Setup

```bash
# Clone the repository
git clone https://github.com/codeforgood-org/go-microservice-boilerplate.git
cd go-microservice-boilerplate

# Run setup script (recommended)
chmod +x scripts/*.sh
./scripts/setup.sh

# Or manually
cp .env.example .env
go mod download
docker-compose up -d
```

## 2. Start the Application

```bash
# Option 1: Using Make
make run

# Option 2: Using Go directly
go run cmd/server/main.go

# Option 3: Using Docker
make docker-up
```

## 3. Verify It's Working

```bash
# Check health
curl http://localhost:8080/health

# Expected response:
# {"status":"healthy","timestamp":"2024-01-15T10:30:00Z"}
```

## 4. Try the API

```bash
# Create a user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "username": "johndoe",
    "full_name": "John Doe"
  }'

# List users
curl http://localhost:8080/api/v1/users
```

## 5. Access Monitoring Tools

- **Application**: http://localhost:8080
- **Jaeger UI** (Tracing): http://localhost:16686
- **Prometheus** (Metrics): http://localhost:9090
- **Grafana** (Visualization): http://localhost:3000 (admin/admin)

## What's Running?

After `docker-compose up -d`, you'll have:

| Service | Port | Purpose |
|---------|------|---------|
| API Server | 8080 | Main application |
| PostgreSQL | 5432 | Database |
| Jaeger | 16686 | Distributed tracing UI |
| Prometheus | 9090 | Metrics collection |
| Grafana | 3000 | Metrics visualization |

## Next Steps

### Development Workflow

```bash
# Run tests
make test

# Run linter
make lint

# Format code
make fmt

# Build binary
make build

# Clean up
make clean
```

### Common Tasks

```bash
# View logs
docker-compose logs -f app

# Access database
docker-compose exec postgres psql -U postgres microservice

# Create migration
make migrate-create NAME=add_users_table

# Run specific test
go test -v ./internal/domain/service/...

# Check coverage
make coverage
```

### API Examples

```bash
# Create user and save ID
USER_ID=$(curl -s -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","username":"testuser","full_name":"Test User"}' \
  | jq -r '.id')

# Get user
curl http://localhost:8080/api/v1/users/$USER_ID

# Update user
curl -X PUT http://localhost:8080/api/v1/users/$USER_ID \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Updated Name"}'

# Delete user
curl -X DELETE http://localhost:8080/api/v1/users/$USER_ID
```

## Troubleshooting

### Port Already in Use

```bash
# Check what's using port 8080
lsof -i :8080

# Stop the service or change port in .env
# SERVER_PORT=8081
```

### Database Connection Failed

```bash
# Check if PostgreSQL is running
docker-compose ps

# Restart PostgreSQL
docker-compose restart postgres

# View PostgreSQL logs
docker-compose logs postgres
```

### Tests Failing

```bash
# Ensure test database is running
docker-compose up -d postgres

# Run tests with verbose output
go test -v ./...
```

## Project Structure Overview

```
.
├── cmd/server/           # Application entry point
├── internal/
│   ├── api/             # HTTP handlers and routes
│   ├── domain/          # Business logic
│   ├── infrastructure/  # Database, logging, tracing
│   └── middleware/      # HTTP middleware
├── pkg/                 # Reusable packages
├── migrations/          # Database migrations
├── docs/               # Documentation
├── examples/           # Usage examples
└── scripts/            # Utility scripts
```

## Learning Path

1. ✅ **Quick Start** - You are here!
2. 📖 **[README.md](README.md)** - Full documentation
3. 🏗️ **[ARCHITECTURE.md](docs/ARCHITECTURE.md)** - Architecture overview
4. 🔌 **[API.md](docs/API.md)** - Complete API reference
5. 🚀 **[DEPLOYMENT.md](docs/DEPLOYMENT.md)** - Deployment guide
6. 🤝 **[CONTRIBUTING.md](CONTRIBUTING.md)** - Contributing guide
7. 💡 **[examples/](examples/)** - Code examples

## Development Tips

### Hot Reload (Optional)

```bash
# Install air for hot reload
go install github.com/cosmtrek/air@latest

# Create .air.toml
air init

# Run with hot reload
air
```

### VS Code Setup

Create `.vscode/launch.json`:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Launch Server",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/server",
      "env": {
        "ENVIRONMENT": "development"
      }
    }
  ]
}
```

### Useful Commands

```bash
# Find TODO comments
grep -r "TODO" internal/

# Count lines of code
find . -name "*.go" | xargs wc -l

# List all dependencies
go list -m all

# Update dependencies
go get -u ./...
go mod tidy
```

## Getting Help

- 📚 Check [documentation](docs/)
- 💬 Open an [issue](https://github.com/codeforgood-org/go-microservice-boilerplate/issues)
- 📖 Read [examples](examples/)
- 🔍 Search existing [issues](https://github.com/codeforgood-org/go-microservice-boilerplate/issues?q=is%3Aissue)

## What to Build Next?

This boilerplate provides the foundation. Here are some ideas:

- 🔐 Add authentication (JWT, OAuth2)
- 💾 Add Redis caching
- 📨 Add message queue (RabbitMQ, Kafka)
- 📝 Add API documentation (Swagger)
- 🎯 Add feature flags
- 🔔 Add webhooks
- 📊 Add analytics
- 🌍 Add internationalization

Happy coding! 🚀
