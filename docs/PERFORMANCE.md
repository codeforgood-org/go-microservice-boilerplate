# Performance Tuning Guide

This guide covers performance optimization strategies for the Go microservice.

## Table of Contents

- [Profiling](#profiling)
- [Database Optimization](#database-optimization)
- [Caching Strategies](#caching-strategies)
- [Connection Pooling](#connection-pooling)
- [Go Runtime Tuning](#go-runtime-tuning)
- [Load Testing](#load-testing)
- [Monitoring Performance](#monitoring-performance)

---

## Profiling

### CPU Profiling

```go
import (
    "runtime/pprof"
    "os"
)

// Add to main.go
f, err := os.Create("cpu.prof")
if err != nil {
    log.Fatal(err)
}
defer f.Close()

pprof.StartCPUProfile(f)
defer pprof.StopCPUProfile()
```

### Memory Profiling

```go
import (
    "runtime"
    "runtime/pprof"
)

// Add profiling endpoint
router.GET("/debug/pprof/heap", gin.WrapF(pprof.Index))
```

### Using pprof

```bash
# Collect CPU profile
curl http://localhost:8080/debug/pprof/profile > cpu.prof

# Collect memory profile
curl http://localhost:8080/debug/pprof/heap > mem.prof

# Analyze with pprof
go tool pprof cpu.prof
go tool pprof mem.prof

# Web interface
go tool pprof -http=:8081 cpu.prof
```

---

## Database Optimization

### Connection Pool Settings

Optimal settings based on workload:

**Low Traffic (< 100 req/s):**
```env
DATABASE_MAX_OPEN_CONNS=10
DATABASE_MAX_IDLE_CONNS=5
DATABASE_CONN_MAX_LIFETIME=5m
```

**Medium Traffic (100-1000 req/s):**
```env
DATABASE_MAX_OPEN_CONNS=25
DATABASE_MAX_IDLE_CONNS=10
DATABASE_CONN_MAX_LIFETIME=5m
```

**High Traffic (> 1000 req/s):**
```env
DATABASE_MAX_OPEN_CONNS=50
DATABASE_MAX_IDLE_CONNS=25
DATABASE_CONN_MAX_LIFETIME=3m
```

### Query Optimization

**Use Prepared Statements:**
```go
stmt, err := db.PrepareContext(ctx, "SELECT * FROM users WHERE id = $1")
defer stmt.Close()
```

**Index Your Queries:**
```sql
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_created_at ON users(created_at);
```

**Use EXPLAIN ANALYZE:**
```sql
EXPLAIN ANALYZE
SELECT * FROM users WHERE email = 'test@example.com';
```

### Batch Operations

```go
// Instead of individual inserts
for _, user := range users {
    db.Exec("INSERT INTO users ...")
}

// Use batch insert
db.Exec("INSERT INTO users (...) VALUES ($1, $2), ($3, $4), ...")
```

---

## Caching Strategies

### Redis Configuration

**Memory Management:**
```conf
maxmemory 256mb
maxmemory-policy allkeys-lru
```

**Persistence (if needed):**
```conf
save 900 1
save 300 10
save 60 10000
```

### Cache Patterns

**1. Cache-Aside (Lazy Loading):**
```go
func GetUser(ctx context.Context, id string) (*User, error) {
    // Try cache first
    cached, err := cache.Get(ctx, "user:"+id)
    if err == nil {
        var user User
        json.Unmarshal([]byte(cached), &user)
        return &user, nil
    }

    // Cache miss - get from database
    user, err := db.GetUser(ctx, id)
    if err != nil {
        return nil, err
    }

    // Store in cache
    data, _ := json.Marshal(user)
    cache.Set(ctx, "user:"+id, data, 1*time.Hour)

    return user, nil
}
```

**2. Write-Through:**
```go
func UpdateUser(ctx context.Context, user *User) error {
    // Update database
    if err := db.UpdateUser(ctx, user); err != nil {
        return err
    }

    // Update cache
    data, _ := json.Marshal(user)
    cache.Set(ctx, "user:"+user.ID, data, 1*time.Hour)

    return nil
}
```

**3. Cache Warming:**
```go
func WarmCache(ctx context.Context) error {
    users, err := db.GetPopularUsers(ctx, 100)
    if err != nil {
        return err
    }

    for _, user := range users {
        data, _ := json.Marshal(user)
        cache.Set(ctx, "user:"+user.ID, data, 1*time.Hour)
    }

    return nil
}
```

### Cache TTL Guidelines

| Data Type | TTL | Reason |
|-----------|-----|--------|
| User Profile | 1 hour | Frequently accessed, rarely changed |
| User Session | 24 hours | Long-lived, security consideration |
| API Response | 5 minutes | Balance freshness and performance |
| Static Content | 1 week | Rarely changes |
| Real-time Data | 30 seconds | Needs to be fresh |

---

## Connection Pooling

### HTTP Client Pooling

```go
var httpClient = &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}
```

### Database Monitoring

```go
func MonitorConnectionPool(db *sql.DB) {
    stats := db.Stats()
    log.Printf("Open connections: %d", stats.OpenConnections)
    log.Printf("In use: %d", stats.InUse)
    log.Printf("Idle: %d", stats.Idle)
    log.Printf("Wait count: %d", stats.WaitCount)
    log.Printf("Wait duration: %v", stats.WaitDuration)
}
```

---

## Go Runtime Tuning

### GOMAXPROCS

```bash
# Set number of CPU cores to use
export GOMAXPROCS=4

# Or let Go decide (default)
unset GOMAXPROCS
```

### Garbage Collection

**Tune GC with GOGC:**
```bash
# Default is 100 (GC when heap grows 100%)
export GOGC=100

# More frequent GC (lower memory, more CPU)
export GOGC=50

# Less frequent GC (higher memory, less CPU)
export GOGC=200
```

**Monitor GC:**
```go
import "runtime/debug"

// Print GC stats
debug.SetGCPercent(100)
debug.ReadGCStats(&stats)
```

### Memory Optimization

**Object Pooling:**
```go
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

// Get buffer from pool
buf := bufferPool.Get().(*bytes.Buffer)
defer bufferPool.Put(buf)
buf.Reset()
```

**Reduce Allocations:**
```go
// Bad - creates new slice each time
func process(data []string) []string {
    result := make([]string, 0)
    // ...
}

// Good - preallocate with capacity
func process(data []string) []string {
    result := make([]string, 0, len(data))
    // ...
}
```

---

## Load Testing

### Using Apache Bench

```bash
# 1000 requests, 10 concurrent
ab -n 1000 -c 10 http://localhost:8080/api/v1/users

# With POST data
ab -n 1000 -c 10 -p data.json -T application/json \
   http://localhost:8080/api/v1/users
```

### Using wrk

```bash
# Install wrk
brew install wrk  # macOS
apt-get install wrk  # Linux

# Basic test
wrk -t12 -c400 -d30s http://localhost:8080/api/v1/users

# With Lua script
wrk -t12 -c400 -d30s -s script.lua http://localhost:8080
```

**script.lua:**
```lua
wrk.method = "POST"
wrk.body   = '{"email":"test@example.com","username":"test","full_name":"Test User"}'
wrk.headers["Content-Type"] = "application/json"
```

### Using k6

```bash
# Install k6
brew install k6  # macOS

# Run test
k6 run loadtest.js
```

**loadtest.js:**
```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 20 },
    { duration: '1m', target: 50 },
    { duration: '30s', target: 0 },
  ],
};

export default function () {
  const res = http.get('http://localhost:8080/api/v1/users');
  check(res, { 'status was 200': (r) => r.status == 200 });
  sleep(1);
}
```

### Load Testing Best Practices

1. **Gradual Ramp-Up**: Start with low load and gradually increase
2. **Realistic Scenarios**: Mix different endpoints and operations
3. **Sustained Load**: Test for extended periods (30 minutes+)
4. **Monitor Resources**: Watch CPU, memory, database connections
5. **Test Failure Scenarios**: How does system behave under failure?

---

## Monitoring Performance

### Prometheus Queries

**Request Rate:**
```promql
rate(http_requests_total[5m])
```

**Average Response Time:**
```promql
rate(http_request_duration_seconds_sum[5m])
/
rate(http_request_duration_seconds_count[5m])
```

**95th Percentile Latency:**
```promql
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
```

**Error Rate:**
```promql
rate(http_requests_total{status=~"5.."}[5m])
/
rate(http_requests_total[5m])
```

### Grafana Dashboards

**Key Metrics to Monitor:**
- Request rate (requests/second)
- Response time (p50, p95, p99)
- Error rate (%)
- Database query time
- Cache hit rate
- Active connections
- Memory usage
- CPU usage

---

## Performance Checklist

### Application Level

- [ ] Use connection pooling
- [ ] Implement caching
- [ ] Optimize database queries
- [ ] Use prepared statements
- [ ] Batch operations where possible
- [ ] Minimize allocations
- [ ] Use object pooling
- [ ] Profile CPU and memory
- [ ] Optimize hot paths

### Database Level

- [ ] Create appropriate indexes
- [ ] Analyze query plans
- [ ] Optimize connection pool
- [ ] Use read replicas
- [ ] Implement query caching
- [ ] Archive old data
- [ ] Monitor slow queries

### Infrastructure Level

- [ ] Use CDN for static content
- [ ] Enable compression
- [ ] Use load balancer
- [ ] Scale horizontally
- [ ] Optimize network latency
- [ ] Use appropriate instance sizes
- [ ] Monitor resource usage

### Code Level

- [ ] Avoid N+1 queries
- [ ] Use bulk operations
- [ ] Minimize reflection
- [ ] Avoid unnecessary conversions
- [ ] Use buffered I/O
- [ ] Close resources properly
- [ ] Handle errors efficiently

---

## Benchmarking Results

Run benchmarks:
```bash
go test -bench=. -benchmem ./...
```

Example output:
```
BenchmarkCreateUser-8        10000    115000 ns/op    2048 B/op    10 allocs/op
BenchmarkGetUserByID-8       50000     28000 ns/op     512 B/op     5 allocs/op
BenchmarkListUsers-8          5000    250000 ns/op    8192 B/op    50 allocs/op
```

---

## Common Performance Issues

### 1. Database Connection Exhaustion

**Symptom:** Requests timeout, "too many connections" errors

**Solution:**
- Increase connection pool size
- Reduce connection lifetime
- Fix connection leaks

### 2. Memory Leaks

**Symptom:** Memory usage grows over time

**Solution:**
- Profile with pprof
- Check for goroutine leaks
- Ensure resources are closed

### 3. High CPU Usage

**Symptom:** CPU at 100%, slow response times

**Solution:**
- Profile with pprof
- Optimize hot paths
- Use caching
- Scale horizontally

### 4. Slow Queries

**Symptom:** Database queries taking too long

**Solution:**
- Add indexes
- Optimize query logic
- Use EXPLAIN ANALYZE
- Consider denormalization

---

## Additional Resources

- [Go Performance Tips](https://github.com/golang/go/wiki/Performance)
- [Database Performance Tuning](https://www.postgresql.org/docs/current/performance-tips.html)
- [Redis Best Practices](https://redis.io/docs/manual/patterns/)
- [Prometheus Queries](https://prometheus.io/docs/prometheus/latest/querying/basics/)
