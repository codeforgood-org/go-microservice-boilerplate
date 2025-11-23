# API Usage Examples

This document provides comprehensive examples of using the microservice API.

## Prerequisites

```bash
# Start the services
make docker-up

# Or run locally
make run
```

## Table of Contents

- [Health Checks](#health-checks)
- [User Management](#user-management)
- [Error Handling](#error-handling)
- [Request Tracing](#request-tracing)
- [Pagination](#pagination)

---

## Health Checks

### Check Service Health

```bash
# Liveness probe - check if service is running
curl http://localhost:8080/health

# Response
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Check Service Readiness

```bash
# Readiness probe - check if service is ready
curl http://localhost:8080/ready

# Response when ready
{
  "status": "ready",
  "timestamp": "2024-01-15T10:30:00Z",
  "checks": {
    "database": "healthy"
  }
}

# Response when not ready (e.g., database down)
{
  "status": "not ready",
  "timestamp": "2024-01-15T10:30:00Z",
  "checks": {
    "database": "unhealthy: connection refused"
  }
}
```

---

## User Management

### 1. Create a New User

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -H "X-Request-ID: create-user-001" \
  -d '{
    "email": "alice@example.com",
    "username": "alice",
    "full_name": "Alice Johnson"
  }'

# Success Response (201 Created)
{
  "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "email": "alice@example.com",
  "username": "alice",
  "full_name": "Alice Johnson",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### 2. Get User by ID

```bash
USER_ID="f47ac10b-58cc-4372-a567-0e02b2c3d479"

curl http://localhost:8080/api/v1/users/$USER_ID \
  -H "X-Request-ID: get-user-001"

# Success Response (200 OK)
{
  "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "email": "alice@example.com",
  "username": "alice",
  "full_name": "Alice Johnson",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### 3. List All Users

```bash
# List with default pagination
curl "http://localhost:8080/api/v1/users" \
  -H "X-Request-ID: list-users-001"

# List with custom pagination
curl "http://localhost:8080/api/v1/users?limit=20&offset=0" \
  -H "X-Request-ID: list-users-002"

# Success Response (200 OK)
{
  "users": [
    {
      "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
      "email": "alice@example.com",
      "username": "alice",
      "full_name": "Alice Johnson",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    },
    {
      "id": "a1b2c3d4-e5f6-4a5b-8c7d-9e8f7a6b5c4d",
      "email": "bob@example.com",
      "username": "bob",
      "full_name": "Bob Smith",
      "created_at": "2024-01-15T11:00:00Z",
      "updated_at": "2024-01-15T11:00:00Z"
    }
  ],
  "limit": 20,
  "offset": 0
}
```

### 4. Update User

```bash
USER_ID="f47ac10b-58cc-4372-a567-0e02b2c3d479"

curl -X PUT http://localhost:8080/api/v1/users/$USER_ID \
  -H "Content-Type: application/json" \
  -H "X-Request-ID: update-user-001" \
  -d '{
    "email": "alice.johnson@example.com",
    "full_name": "Alice M. Johnson"
  }'

# Success Response (200 OK)
{
  "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "email": "alice.johnson@example.com",
  "username": "alice",
  "full_name": "Alice M. Johnson",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T12:00:00Z"
}
```

### 5. Delete User

```bash
USER_ID="f47ac10b-58cc-4372-a567-0e02b2c3d479"

curl -X DELETE http://localhost:8080/api/v1/users/$USER_ID \
  -H "X-Request-ID: delete-user-001"

# Success Response (204 No Content)
# No response body
```

---

## Error Handling

### Validation Error

```bash
# Invalid email format
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "invalid-email",
    "username": "alice",
    "full_name": "Alice Johnson"
  }'

# Error Response (400 Bad Request)
{
  "error": "validation_error",
  "message": "Key: 'CreateUserRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag"
}
```

### User Not Found

```bash
# Non-existent user ID
curl http://localhost:8080/api/v1/users/00000000-0000-0000-0000-000000000000

# Error Response (404 Not Found)
{
  "error": "not_found",
  "message": "user not found"
}
```

### Rate Limit Exceeded

```bash
# Send too many requests
for i in {1..200}; do
  curl http://localhost:8080/api/v1/users
done

# Error Response (429 Too Many Requests)
{
  "error": "rate_limit_exceeded",
  "message": "Too many requests, please try again later"
}
```

---

## Request Tracing

### Using Request ID for Correlation

```bash
# Provide your own request ID
curl http://localhost:8080/api/v1/users \
  -H "X-Request-ID: my-custom-request-123"

# The response will include the same request ID
# Header: X-Request-ID: my-custom-request-123

# You can use this ID to search logs and traces
```

### Viewing Traces in Jaeger

1. Open Jaeger UI: http://localhost:16686
2. Select service: `go-microservice`
3. Search by operation or tags
4. Click on a trace to see detailed spans

---

## Pagination

### Page-based Pagination

```bash
# First page
curl "http://localhost:8080/api/v1/users?limit=10&offset=0"

# Second page
curl "http://localhost:8080/api/v1/users?limit=10&offset=10"

# Third page
curl "http://localhost:8080/api/v1/users?limit=10&offset=20"
```

### Handling Large Result Sets

```bash
# Request with large limit (will be capped at 100)
curl "http://localhost:8080/api/v1/users?limit=1000&offset=0"

# Response will use limit=100
{
  "users": [...],
  "limit": 100,
  "offset": 0
}
```

---

## Complete Workflow Example

```bash
#!/bin/bash

# 1. Check service health
echo "1. Checking service health..."
curl -s http://localhost:8080/health | jq

# 2. Create users
echo -e "\n2. Creating users..."
ALICE_ID=$(curl -s -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "alice@example.com",
    "username": "alice",
    "full_name": "Alice Johnson"
  }' | jq -r '.id')
echo "Created Alice: $ALICE_ID"

BOB_ID=$(curl -s -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "bob@example.com",
    "username": "bob",
    "full_name": "Bob Smith"
  }' | jq -r '.id')
echo "Created Bob: $BOB_ID"

# 3. List all users
echo -e "\n3. Listing all users..."
curl -s "http://localhost:8080/api/v1/users?limit=10&offset=0" | jq

# 4. Get specific user
echo -e "\n4. Getting Alice's details..."
curl -s http://localhost:8080/api/v1/users/$ALICE_ID | jq

# 5. Update user
echo -e "\n5. Updating Alice's information..."
curl -s -X PUT http://localhost:8080/api/v1/users/$ALICE_ID \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Alice M. Johnson"
  }' | jq

# 6. Verify update
echo -e "\n6. Verifying update..."
curl -s http://localhost:8080/api/v1/users/$ALICE_ID | jq

# 7. Delete user
echo -e "\n7. Deleting Bob..."
curl -s -X DELETE http://localhost:8080/api/v1/users/$BOB_ID

# 8. Verify deletion
echo -e "\n8. Verifying deletion..."
curl -s http://localhost:8080/api/v1/users/$BOB_ID | jq

# 9. Final user list
echo -e "\n9. Final user list..."
curl -s "http://localhost:8080/api/v1/users" | jq

echo -e "\n✅ Workflow complete!"
```

---

## Testing with Different Tools

### Using httpie

```bash
# Install httpie: pip install httpie

# Create user
http POST localhost:8080/api/v1/users \
  email=alice@example.com \
  username=alice \
  full_name="Alice Johnson"

# Get user
http GET localhost:8080/api/v1/users/f47ac10b-58cc-4372-a567-0e02b2c3d479

# Update user
http PUT localhost:8080/api/v1/users/f47ac10b-58cc-4372-a567-0e02b2c3d479 \
  full_name="Alice M. Johnson"
```

### Using Postman

1. Import the Postman collection from `/docs/postman/collection.json`
2. Set environment variable: `base_url = http://localhost:8080`
3. Run the collection

---

## Monitoring

### Check Metrics

```bash
# Get Prometheus metrics
curl http://localhost:8080/metrics

# Filter specific metrics
curl -s http://localhost:8080/metrics | grep http_requests_total
```

### View in Prometheus

1. Open Prometheus: http://localhost:9090
2. Query examples:
   - `http_requests_total{endpoint="/api/v1/users"}`
   - `rate(http_requests_total[5m])`
   - `http_request_duration_seconds_bucket`

### View in Grafana

1. Open Grafana: http://localhost:3000 (admin/admin)
2. Add Prometheus datasource
3. Create dashboard with metrics

---

## Best Practices

1. **Always include Request-ID** for tracing
2. **Handle errors gracefully** on client side
3. **Implement retry logic** with exponential backoff
4. **Use pagination** for list endpoints
5. **Validate input** before sending requests
6. **Monitor rate limits** and implement backoff
7. **Check health endpoints** before making requests
8. **Use appropriate HTTP methods** (GET, POST, PUT, DELETE)
9. **Set proper timeouts** on client side
10. **Log request/response** for debugging
