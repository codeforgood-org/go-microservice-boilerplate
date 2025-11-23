# Contributing to Go Microservice Boilerplate

Thank you for your interest in contributing! This document provides guidelines and instructions for contributing to this project.

## Code of Conduct

- Be respectful and inclusive
- Welcome newcomers and help them learn
- Focus on what is best for the community
- Show empathy towards other community members

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/YOUR_USERNAME/go-microservice-boilerplate.git`
3. Add upstream remote: `git remote add upstream https://github.com/codeforgood-org/go-microservice-boilerplate.git`
4. Create a new branch: `git checkout -b feature/your-feature-name`

## Development Workflow

### 1. Set Up Your Development Environment

```bash
# Install dependencies
make deps

# Install development tools
make install-tools

# Start local services
make docker-up
```

### 2. Make Your Changes

- Write clean, readable code
- Follow Go best practices and idioms
- Add tests for new functionality
- Update documentation as needed

### 3. Test Your Changes

```bash
# Run tests
make test

# Run linter
make lint

# Check code formatting
make fmt

# Run all checks
make all
```

### 4. Commit Your Changes

Follow conventional commit messages:

```
feat: add new feature
fix: bug fix
docs: documentation changes
test: add or update tests
refactor: code refactoring
style: formatting changes
chore: maintenance tasks
```

Example:
```bash
git commit -m "feat: add rate limiting middleware"
```

### 5. Push and Create Pull Request

```bash
git push origin feature/your-feature-name
```

Then create a pull request on GitHub.

## Code Style

### Go Code Style

- Follow the [Effective Go](https://golang.org/doc/effective_go) guidelines
- Use `gofmt` for formatting (automatically done by `make fmt`)
- Use meaningful variable and function names
- Write comments for exported functions and complex logic
- Keep functions small and focused

### Project Structure

- Domain logic goes in `internal/domain/`
- Infrastructure code goes in `internal/infrastructure/`
- HTTP handlers go in `internal/api/handlers/`
- Middleware goes in `internal/middleware/`
- Tests should be alongside the code they test (e.g., `user_service_test.go` next to `user_service.go`)

## Testing Guidelines

### Unit Tests

- Test all business logic in services
- Use mocks for external dependencies
- Aim for >80% code coverage
- Test both success and error cases

Example:
```go
func TestCreateUser(t *testing.T) {
    // Arrange
    repo := NewMockUserRepository()
    service := NewUserService(repo, logger)

    // Act
    user, err := service.CreateUser(ctx, req)

    // Assert
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if user.Email != req.Email {
        t.Errorf("expected %s, got %s", req.Email, user.Email)
    }
}
```

### Integration Tests

- Test API endpoints end-to-end
- Use test databases
- Clean up test data after each test

## Pull Request Guidelines

### Before Submitting

- Ensure all tests pass
- Update documentation
- Add yourself to contributors if it's your first contribution
- Rebase on latest main branch

### PR Description

Include:
- What the PR does
- Why the change is needed
- How to test the changes
- Screenshots (if applicable)
- Related issues

Template:
```markdown
## Description
Brief description of changes

## Motivation
Why this change is needed

## Changes
- Change 1
- Change 2

## Testing
How to test these changes

## Checklist
- [ ] Tests added/updated
- [ ] Documentation updated
- [ ] Code follows style guidelines
- [ ] All tests pass
```

### PR Review Process

1. Automated checks must pass (CI/CD)
2. Code review by maintainers
3. Address review comments
4. Approval required before merge
5. Squash and merge into main

## Adding New Features

### New API Endpoint

1. Create model in `internal/domain/models/`
2. Add repository interface in `internal/domain/repository/`
3. Implement repository in `internal/infrastructure/database/`
4. Create service in `internal/domain/service/`
5. Add handler in `internal/api/handlers/`
6. Register route in `internal/api/router.go`
7. Add tests for all layers
8. Update API documentation

### New Middleware

1. Create middleware in `internal/middleware/`
2. Add to router in `internal/api/router.go`
3. Add tests
4. Document in README

### Database Migration

1. Create migration: `make migrate-create NAME=your_migration_name`
2. Write up migration in `*.up.sql`
3. Write down migration in `*.down.sql`
4. Test both up and down migrations

## Documentation

- Update README.md for user-facing changes
- Add code comments for complex logic
- Update API documentation for endpoint changes
- Add examples for new features

## Reporting Bugs

Use GitHub Issues with:
- Clear, descriptive title
- Steps to reproduce
- Expected vs actual behavior
- Environment details (OS, Go version, etc.)
- Error messages and logs
- Possible solutions

## Suggesting Enhancements

Use GitHub Issues with:
- Clear description of the enhancement
- Use cases and benefits
- Possible implementation approach
- Examples from other projects (if applicable)

## Questions?

- Open a GitHub Discussion
- Check existing issues and PRs
- Review documentation

Thank you for contributing!
