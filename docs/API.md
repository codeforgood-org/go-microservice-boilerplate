# API Documentation

## Base URL

```
http://localhost:8080
```

## Authentication

Currently, the API does not require authentication. This can be added using JWT or OAuth2.

## Response Format

All API responses follow a standard format:

### Success Response

```json
{
  "success": true,
  "data": { ... }
}
```

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "error_code",
    "message": "Error message"
  }
}
```

### Paginated Response

```json
{
  "success": true,
  "data": [ ... ],
  "meta": {
    "total": 100,
    "limit": 10,
    "offset": 0,
    "page": 1
  }
}
```

## Common Headers

### Request Headers

- `Content-Type: application/json`
- `X-Request-ID: <optional-request-id>` - If not provided, one will be generated

### Response Headers

- `Content-Type: application/json`
- `X-Request-ID: <request-id>` - Request correlation ID

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `bad_request` | 400 | Invalid request parameters |
| `unauthorized` | 401 | Authentication required |
| `forbidden` | 403 | Insufficient permissions |
| `not_found` | 404 | Resource not found |
| `conflict` | 409 | Resource already exists |
| `validation_error` | 422 | Validation failed |
| `rate_limit_exceeded` | 429 | Too many requests |
| `internal_error` | 500 | Internal server error |
| `request_timeout` | 504 | Request processing timeout |

---

## Health & Monitoring Endpoints

### Liveness Probe

Check if the application is running.

**Endpoint**: `GET /health`

**Response**:

```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

**Status Codes**:
- `200 OK` - Application is running

---

### Readiness Probe

Check if the application is ready to serve traffic.

**Endpoint**: `GET /ready`

**Response**:

```json
{
  "status": "ready",
  "timestamp": "2024-01-15T10:30:00Z",
  "checks": {
    "database": "healthy"
  }
}
```

**Status Codes**:
- `200 OK` - Application is ready
- `503 Service Unavailable` - Application is not ready (e.g., database is down)

---

### Metrics

Prometheus metrics endpoint.

**Endpoint**: `GET /metrics`

**Response**: Prometheus text format

```
# HELP http_requests_total Total number of HTTP requests
# TYPE http_requests_total counter
http_requests_total{method="GET",endpoint="/api/v1/users",status="200"} 42
```

---

## User Management API

### Create User

Create a new user in the system.

**Endpoint**: `POST /api/v1/users`

**Request Body**:

```json
{
  "email": "john.doe@example.com",
  "username": "johndoe",
  "full_name": "John Doe"
}
```

**Validation Rules**:
- `email`: Required, valid email format
- `username`: Required, 3-100 characters, alphanumeric with underscore/dash
- `full_name`: Required

**Success Response** (201 Created):

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "john.doe@example.com",
  "username": "johndoe",
  "full_name": "John Doe",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**Error Responses**:

- `400 Bad Request` - Invalid input
```json
{
  "error": "validation_error",
  "message": "Invalid email format"
}
```

- `500 Internal Server Error` - Server error
```json
{
  "error": "internal_error",
  "message": "user with email john.doe@example.com already exists"
}
```

**cURL Example**:

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "username": "johndoe",
    "full_name": "John Doe"
  }'
```

---

### List Users

Retrieve a paginated list of users.

**Endpoint**: `GET /api/v1/users`

**Query Parameters**:

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `limit` | integer | 10 | Number of users per page (max 100) |
| `offset` | integer | 0 | Number of users to skip |

**Success Response** (200 OK):

```json
{
  "users": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "john.doe@example.com",
      "username": "johndoe",
      "full_name": "John Doe",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "limit": 10,
  "offset": 0
}
```

**cURL Example**:

```bash
curl "http://localhost:8080/api/v1/users?limit=20&offset=0"
```

---

### Get User by ID

Retrieve a specific user by their ID.

**Endpoint**: `GET /api/v1/users/:id`

**Path Parameters**:

| Parameter | Type | Description |
|-----------|------|-------------|
| `id` | UUID | User ID |

**Success Response** (200 OK):

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "john.doe@example.com",
  "username": "johndoe",
  "full_name": "John Doe",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**Error Responses**:

- `400 Bad Request` - Invalid UUID format
```json
{
  "error": "validation_error",
  "message": "invalid user ID format"
}
```

- `404 Not Found` - User not found
```json
{
  "error": "not_found",
  "message": "user not found"
}
```

**cURL Example**:

```bash
curl http://localhost:8080/api/v1/users/550e8400-e29b-41d4-a716-446655440000
```

---

### Update User

Update an existing user's information.

**Endpoint**: `PUT /api/v1/users/:id`

**Path Parameters**:

| Parameter | Type | Description |
|-----------|------|-------------|
| `id` | UUID | User ID |

**Request Body**:

```json
{
  "email": "john.newemail@example.com",
  "full_name": "John Updated Doe"
}
```

**Validation Rules**:
- `email`: Optional, valid email format
- `full_name`: Optional

**Success Response** (200 OK):

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "john.newemail@example.com",
  "username": "johndoe",
  "full_name": "John Updated Doe",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

**Error Responses**:

- `400 Bad Request` - Invalid input
- `404 Not Found` - User not found
- `500 Internal Server Error` - Server error

**cURL Example**:

```bash
curl -X PUT http://localhost:8080/api/v1/users/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.newemail@example.com",
    "full_name": "John Updated Doe"
  }'
```

---

### Delete User

Delete a user from the system.

**Endpoint**: `DELETE /api/v1/users/:id`

**Path Parameters**:

| Parameter | Type | Description |
|-----------|------|-------------|
| `id` | UUID | User ID |

**Success Response** (204 No Content):

No response body.

**Error Responses**:

- `400 Bad Request` - Invalid UUID format
- `500 Internal Server Error` - Server error or user not found

**cURL Example**:

```bash
curl -X DELETE http://localhost:8080/api/v1/users/550e8400-e29b-41d4-a716-446655440000
```

---

## Rate Limiting

The API implements rate limiting to prevent abuse:

- **Default**: 100 requests per second per IP
- **Burst**: 10 requests

When rate limit is exceeded:

**Response** (429 Too Many Requests):

```json
{
  "error": "rate_limit_exceeded",
  "message": "Too many requests, please try again later"
}
```

---

## Request ID Tracking

Every request receives a unique request ID for tracking and debugging:

1. Client can provide: `X-Request-ID` header
2. Server generates if not provided
3. Response includes: `X-Request-ID` header
4. Logs include the request ID

This enables request correlation across distributed systems.

---

## CORS Policy

Cross-Origin Resource Sharing (CORS) is enabled with:

- **Allowed Origins**: `*` (configure for production)
- **Allowed Methods**: GET, POST, PUT, DELETE, PATCH, OPTIONS
- **Allowed Headers**: Content-Type, Authorization, X-Request-ID, etc.

---

## Best Practices

### 1. Always Include Request ID

```bash
curl -H "X-Request-ID: my-unique-id" http://localhost:8080/api/v1/users
```

### 2. Handle Errors Gracefully

Check response status codes and handle errors appropriately.

### 3. Respect Rate Limits

Implement exponential backoff when receiving 429 responses.

### 4. Use Pagination

Always use `limit` and `offset` for list endpoints to avoid large responses.

### 5. Validate Input

Validate data on the client side before sending to reduce errors.

---

## Examples

### Complete User Lifecycle

```bash
# 1. Create user
USER_ID=$(curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","username":"testuser","full_name":"Test User"}' \
  | jq -r '.id')

# 2. Get user
curl http://localhost:8080/api/v1/users/$USER_ID

# 3. Update user
curl -X PUT http://localhost:8080/api/v1/users/$USER_ID \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Updated Name"}'

# 4. List users
curl "http://localhost:8080/api/v1/users?limit=10&offset=0"

# 5. Delete user
curl -X DELETE http://localhost:8080/api/v1/users/$USER_ID
```

---

## Postman Collection

A Postman collection is available in `/docs/postman/` for easy testing.

---

## Future API Endpoints

Planned additions:
- Authentication (`POST /api/v1/auth/login`)
- User search (`GET /api/v1/users/search`)
- Bulk operations (`POST /api/v1/users/bulk`)
- User preferences (`GET/PUT /api/v1/users/:id/preferences`)
