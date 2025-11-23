#!/bin/bash

# Comprehensive test script

set -e

echo "🧪 Running Comprehensive Tests"
echo ""

# Run unit tests
echo "1️⃣  Running unit tests..."
go test -v -race -coverprofile=coverage.out ./...
echo "✅ Unit tests passed"
echo ""

# Generate coverage report
echo "2️⃣  Generating coverage report..."
go tool cover -func=coverage.out
echo ""

# Check coverage percentage
COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//')
THRESHOLD=70

echo "📊 Total coverage: ${COVERAGE}%"

if (( $(echo "$COVERAGE < $THRESHOLD" | bc -l) )); then
    echo "❌ Coverage is below threshold (${THRESHOLD}%)"
    exit 1
else
    echo "✅ Coverage meets threshold"
fi
echo ""

# Run linter
echo "3️⃣  Running linter..."
if command -v golangci-lint &> /dev/null; then
    golangci-lint run --timeout 5m
    echo "✅ Linting passed"
else
    echo "⚠️  golangci-lint not installed. Run 'make install-tools' to install."
fi
echo ""

# Check formatting
echo "4️⃣  Checking code formatting..."
UNFORMATTED=$(gofmt -l .)
if [ -n "$UNFORMATTED" ]; then
    echo "❌ The following files are not formatted:"
    echo "$UNFORMATTED"
    echo "Run 'make fmt' to format them."
    exit 1
else
    echo "✅ All files are properly formatted"
fi
echo ""

# Run go vet
echo "5️⃣  Running go vet..."
go vet ./...
echo "✅ Go vet passed"
echo ""

echo "✨ All tests passed successfully!"
