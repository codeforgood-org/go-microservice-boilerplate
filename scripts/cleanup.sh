#!/bin/bash

# Cleanup script to remove generated files and containers

set -e

echo "🧹 Cleaning up development environment"

# Stop and remove Docker containers
echo "🐳 Stopping Docker containers..."
docker-compose down -v
echo "✅ Docker containers stopped and removed"

# Remove binary
if [ -f ./bin/server ]; then
    echo "🗑️  Removing binary..."
    rm -rf ./bin
    echo "✅ Binary removed"
fi

# Remove coverage files
if [ -f coverage.out ] || [ -f coverage.html ]; then
    echo "🗑️  Removing coverage files..."
    rm -f coverage.out coverage.html
    echo "✅ Coverage files removed"
fi

# Remove temporary files
echo "🗑️  Removing temporary files..."
find . -type f -name "*.log" -delete
find . -type f -name "*.tmp" -delete
echo "✅ Temporary files removed"

# Clean Go cache
echo "🗑️  Cleaning Go cache..."
go clean -cache -testcache -modcache
echo "✅ Go cache cleaned"

echo ""
echo "✨ Cleanup complete!"
echo ""
echo "To start fresh, run: ./scripts/setup.sh"
