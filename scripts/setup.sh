#!/bin/bash

# Setup script for development environment

set -e

echo "🚀 Setting up Go Microservice Development Environment"

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or higher."
    exit 1
fi

echo "✅ Go version: $(go version)"

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "⚠️  Docker is not installed. Docker is required for local development."
    echo "   Please install Docker from https://docs.docker.com/get-docker/"
    exit 1
fi

echo "✅ Docker version: $(docker --version)"

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "⚠️  Docker Compose is not installed."
    exit 1
fi

echo "✅ Docker Compose version: $(docker-compose --version)"

# Create .env file if it doesn't exist
if [ ! -f .env ]; then
    echo "📝 Creating .env file from .env.example"
    cp .env.example .env
    echo "✅ .env file created. Please update it with your configuration."
else
    echo "✅ .env file already exists"
fi

# Install Go dependencies
echo "📦 Installing Go dependencies..."
go mod download
go mod tidy
echo "✅ Dependencies installed"

# Install development tools
echo "🔧 Installing development tools..."

# golangci-lint
if ! command -v golangci-lint &> /dev/null; then
    echo "Installing golangci-lint..."
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
fi

# migrate tool
if ! command -v migrate &> /dev/null; then
    echo "Installing migrate..."
    go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
fi

echo "✅ Development tools installed"

# Start services
echo "🐳 Starting Docker services..."
docker-compose up -d postgres jaeger prometheus grafana

echo "⏳ Waiting for services to be ready..."
sleep 5

# Check if PostgreSQL is ready
echo "🔍 Checking PostgreSQL..."
until docker-compose exec -T postgres pg_isready -U postgres > /dev/null 2>&1; do
    echo "   Waiting for PostgreSQL..."
    sleep 2
done
echo "✅ PostgreSQL is ready"

# Run migrations
echo "🔄 Running database migrations..."
make migrate-up || echo "⚠️  Migrations failed or already applied"

echo ""
echo "✨ Setup complete!"
echo ""
echo "📋 Next steps:"
echo "   1. Review and update .env file with your configuration"
echo "   2. Run 'make run' to start the application"
echo "   3. Visit http://localhost:8080/health to verify"
echo "   4. Visit http://localhost:16686 for Jaeger UI"
echo "   5. Visit http://localhost:9090 for Prometheus"
echo "   6. Visit http://localhost:3000 for Grafana (admin/admin)"
echo ""
echo "📚 Run 'make help' to see all available commands"
