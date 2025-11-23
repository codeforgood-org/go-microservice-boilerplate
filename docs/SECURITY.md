# Security Best Practices

Comprehensive security guide for the Go microservice.

## Table of Contents

- [Authentication & Authorization](#authentication--authorization)
- [Input Validation](#input-validation)
- [SQL Injection Prevention](#sql-injection-prevention)
- [XSS Prevention](#xss-prevention)
- [CSRF Protection](#csrf-protection)
- [Secret Management](#secret-management)
- [HTTPS/TLS](#httpstls)
- [Rate Limiting](#rate-limiting)
- [Security Headers](#security-headers)
- [Dependency Security](#dependency-security)
- [Logging Security](#logging-security)
- [Security Checklist](#security-checklist)

---

## Authentication & Authorization

### JWT Best Practices

**1. Use Strong Secrets:**
```go
// Bad
secretKey := "secret"

// Good - use at least 32 bytes
secretKey := GenerateRandomBytes(32)
```

**2. Set Appropriate Expiration:**
```go
// Access token: short-lived (15-60 minutes)
accessTokenDuration := 15 * time.Minute

// Refresh token: longer-lived (7-30 days)
refreshTokenDuration := 7 * 24 * time.Hour
```

**3. Implement Token Rotation:**
```go
// Rotate refresh tokens on each use
func RefreshAccessToken(refreshToken string) (*TokenPair, error) {
    // Validate old refresh token
    claims, err := ValidateToken(refreshToken)
    if err != nil {
        return nil, err
    }

    // Generate new token pair
    return GenerateTokenPair(claims.UserID)
}
```

**4. Blacklist Revoked Tokens:**
```go
// Store revoked tokens in Redis
func RevokeToken(token string, expiration time.Duration) error {
    return redis.Set(ctx, "revoked:"+token, "1", expiration)
}

func IsTokenRevoked(token string) bool {
    _, err := redis.Get(ctx, "revoked:"+token)
    return err == nil
}
```

### Role-Based Access Control (RBAC)

```go
// Define roles
const (
    RoleAdmin     = "admin"
    RoleUser      = "user"
    RoleModerator = "moderator"
)

// Check permissions
func RequireRole(role string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole, _ := c.Get("user_role")
        if userRole != role {
            c.AbortWithStatusJSON(403, gin.H{
                "error": "Insufficient permissions",
            })
            return
        }
        c.Next()
    }
}

// Usage
router.DELETE("/users/:id", RequireRole(RoleAdmin), deleteUser)
```

---

## Input Validation

### Validate All Inputs

```go
type CreateUserRequest struct {
    Email    string `json:"email" binding:"required,email,max=255"`
    Username string `json:"username" binding:"required,min=3,max=50,alphanum"`
    FullName string `json:"full_name" binding:"required,max=255"`
    Age      int    `json:"age" binding:"omitempty,min=13,max=120"`
}
```

### Sanitize Inputs

```go
import "html"

// Sanitize HTML
func sanitizeHTML(input string) string {
    return html.EscapeString(input)
}

// Remove special characters
func sanitizeUsername(username string) string {
    return regexp.MustCompile(`[^a-zA-Z0-9_-]`).ReplaceAllString(username, "")
}
```

### Validate File Uploads

```go
func ValidateFileUpload(file *multipart.FileHeader) error {
    // Check file size (10MB max)
    if file.Size > 10*1024*1024 {
        return errors.New("file too large")
    }

    // Check file type
    allowedTypes := map[string]bool{
        "image/jpeg": true,
        "image/png":  true,
        "image/gif":  true,
    }

    contentType := file.Header.Get("Content-Type")
    if !allowedTypes[contentType] {
        return errors.New("invalid file type")
    }

    return nil
}
```

---

## SQL Injection Prevention

### Always Use Parameterized Queries

```go
// Bad - vulnerable to SQL injection
query := fmt.Sprintf("SELECT * FROM users WHERE email = '%s'", email)
db.Query(query)

// Good - use parameterized queries
query := "SELECT * FROM users WHERE email = $1"
db.Query(query, email)
```

### Use ORM/Query Builders

```go
// Using sqlx with named parameters
query := `SELECT * FROM users WHERE email = :email AND active = :active`
user, err := db.NamedQuery(query, map[string]interface{}{
    "email":  email,
    "active": true,
})
```

---

## XSS Prevention

### Escape Output

```go
import "html/template"

// Escape HTML in templates
tmpl := template.Must(template.New("page").Parse(`
    <div>{{.UserInput}}</div>
`))
```

### Set Content-Type Headers

```go
c.Header("Content-Type", "application/json; charset=utf-8")
c.Header("X-Content-Type-Options", "nosniff")
```

### Content Security Policy

```go
c.Header("Content-Security-Policy",
    "default-src 'self'; script-src 'self'; style-src 'self'")
```

---

## CSRF Protection

### Use CSRF Tokens

```go
import "github.com/gin-contrib/csrf"

router.Use(csrf.Middleware(csrf.Options{
    Secret: "your-secret-key",
    ErrorFunc: func(c *gin.Context) {
        c.String(403, "CSRF token mismatch")
        c.Abort()
    },
}))
```

### SameSite Cookies

```go
c.SetSameSite(http.SameSiteStrictMode)
c.SetCookie(
    "session",
    tokenString,
    3600,
    "/",
    "",
    true,  // Secure
    true,  // HttpOnly
)
```

---

## Secret Management

### Environment Variables

```bash
# Never commit secrets to git
echo ".env" >> .gitignore

# Use environment variables
export DATABASE_PASSWORD="secure-password"
export JWT_SECRET="very-secret-key"
export ENCRYPTION_KEY="32-byte-encryption-key"
```

### Use Secret Management Tools

**AWS Secrets Manager:**
```go
import "github.com/aws/aws-sdk-go/service/secretsmanager"

func GetSecret(secretName string) (string, error) {
    svc := secretsmanager.New(session.New())
    input := &secretsmanager.GetSecretValueInput{
        SecretId: aws.String(secretName),
    }

    result, err := svc.GetSecretValue(input)
    if err != nil {
        return "", err
    }

    return *result.SecretString, nil
}
```

**HashiCorp Vault:**
```go
import "github.com/hashicorp/vault/api"

func GetVaultSecret(path string) (string, error) {
    client, err := api.NewClient(api.DefaultConfig())
    if err != nil {
        return "", err
    }

    secret, err := client.Logical().Read(path)
    if err != nil {
        return "", err
    }

    return secret.Data["value"].(string), nil
}
```

### Encrypt Sensitive Data

```go
// Encrypt data before storing
func EncryptSensitiveData(data string, key []byte) (string, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonce := make([]byte, gcm.NonceSize())
    io.ReadFull(rand.Reader, nonce)

    ciphertext := gcm.Seal(nonce, nonce, []byte(data), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}
```

---

## HTTPS/TLS

### Enforce HTTPS

```go
// Redirect HTTP to HTTPS
func HTTPSRedirect() gin.HandlerFunc {
    return func(c *gin.Context) {
        if c.Request.TLS == nil {
            target := "https://" + c.Request.Host + c.Request.URL.Path
            if len(c.Request.URL.RawQuery) > 0 {
                target += "?" + c.Request.URL.RawQuery
            }
            c.Redirect(http.StatusMovedPermanently, target)
            c.Abort()
            return
        }
        c.Next()
    }
}
```

### TLS Configuration

```go
import "crypto/tls"

tlsConfig := &tls.Config{
    MinVersion:               tls.VersionTLS12,
    CurvePreferences:         []tls.CurveID{tls.CurveP521, tls.CurveP384, tls.CurveP256},
    PreferServerCipherSuites: true,
    CipherSuites: []uint16{
        tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
        tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
        tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
        tls.TLS_RSA_WITH_AES_256_CBC_SHA,
    },
}

server := &http.Server{
    Addr:      ":443",
    TLSConfig: tlsConfig,
}

server.ListenAndServeTLS("cert.pem", "key.pem")
```

---

## Rate Limiting

### Per-IP Rate Limiting

```go
// See internal/middleware/rate_limit.go
router.Use(RateLimit(100, 10)) // 100 req/sec, burst of 10
```

### Per-User Rate Limiting

```go
func UserRateLimit() gin.HandlerFunc {
    limiters := make(map[string]*rate.Limiter)
    mu := &sync.RWMutex{}

    return func(c *gin.Context) {
        userID, _ := c.Get("user_id")
        key := userID.(string)

        mu.Lock()
        limiter, exists := limiters[key]
        if !exists {
            limiter = rate.NewLimiter(rate.Limit(10), 5)
            limiters[key] = limiter
        }
        mu.Unlock()

        if !limiter.Allow() {
            c.AbortWithStatusJSON(429, gin.H{
                "error": "Rate limit exceeded",
            })
            return
        }

        c.Next()
    }
}
```

---

## Security Headers

### Implement All Security Headers

See `internal/middleware/security.go` for implementation:

```go
// X-Frame-Options: DENY
// X-Content-Type-Options: nosniff
// X-XSS-Protection: 1; mode=block
// Strict-Transport-Security: max-age=31536000
// Content-Security-Policy: default-src 'self'
// Referrer-Policy: strict-origin-when-cross-origin
// Permissions-Policy: geolocation=(), microphone=()
```

---

## Dependency Security

### Regular Updates

```bash
# Check for vulnerabilities
go list -json -m all | nancy sleuth

# Update dependencies
go get -u ./...
go mod tidy
```

### Use Dependabot

`.github/dependabot.yml`:
```yaml
version: 2
updates:
  - package-ecosystem: "gomod"
    directory: "/"
    schedule:
      interval: "weekly"
```

### Scan with Trivy

```bash
# Scan dependencies
trivy fs --security-checks vuln .

# Scan Docker image
trivy image go-microservice:latest
```

---

## Logging Security

### Never Log Sensitive Data

```go
// Bad - logs password
logger.Info("User login", zap.String("password", password))

// Good - never log sensitive data
logger.Info("User login", zap.String("email", email))
```

### Sanitize Log Data

```go
func sanitizeEmail(email string) string {
    parts := strings.Split(email, "@")
    if len(parts) != 2 {
        return "invalid"
    }
    return parts[0][:1] + "***@" + parts[1]
}

logger.Info("User login", zap.String("email", sanitizeEmail(email)))
```

### Audit Logs

```go
func AuditLog(action, userID, resource string, success bool) {
    logger.Info("Audit",
        zap.String("action", action),
        zap.String("user_id", userID),
        zap.String("resource", resource),
        zap.Bool("success", success),
        zap.Time("timestamp", time.Now()),
    )
}
```

---

## Security Checklist

### Application Security

- [ ] Use HTTPS/TLS everywhere
- [ ] Implement JWT authentication
- [ ] Use secure password hashing (bcrypt)
- [ ] Validate all inputs
- [ ] Sanitize outputs
- [ ] Use parameterized queries
- [ ] Implement CSRF protection
- [ ] Set security headers
- [ ] Implement rate limiting
- [ ] Use secure session management

### Data Security

- [ ] Encrypt sensitive data at rest
- [ ] Encrypt data in transit
- [ ] Use environment variables for secrets
- [ ] Never commit secrets to git
- [ ] Implement key rotation
- [ ] Use secret management service
- [ ] Regular backups
- [ ] Secure backup storage

### Infrastructure Security

- [ ] Use firewalls
- [ ] Implement network segmentation
- [ ] Use VPC/private networks
- [ ] Enable audit logging
- [ ] Monitor for suspicious activity
- [ ] Keep software updated
- [ ] Use container scanning
- [ ] Implement WAF

### Code Security

- [ ] Code reviews required
- [ ] Use static analysis tools
- [ ] Scan dependencies
- [ ] Run security tests
- [ ] Follow OWASP guidelines
- [ ] Implement error handling
- [ ] Never expose stack traces
- [ ] Use linting tools

### Deployment Security

- [ ] Use least privilege principle
- [ ] Separate environments
- [ ] Rotate credentials regularly
- [ ] Use immutable infrastructure
- [ ] Implement blue/green deployments
- [ ] Have rollback plan
- [ ] Monitor deployments
- [ ] Automate security scans

---

## Reporting Security Issues

**DO NOT** create public GitHub issues for security vulnerabilities.

Instead, email: security@example.com

Include:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

We aim to respond within 48 hours.

---

## Security Resources

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [Go Security Guide](https://github.com/OWASP/Go-SCP)
- [CWE Top 25](https://cwe.mitre.org/top25/)
- [NIST Cybersecurity Framework](https://www.nist.gov/cyberframework)
