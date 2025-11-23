# Deployment Guide

This guide covers deploying the Go microservice to various environments.

## Table of Contents

- [Docker Deployment](#docker-deployment)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Cloud Platforms](#cloud-platforms)
- [Environment Configuration](#environment-configuration)
- [Monitoring Setup](#monitoring-setup)

---

## Docker Deployment

### Building the Image

```bash
# Build the Docker image
docker build -t go-microservice:latest .

# Tag for registry
docker tag go-microservice:latest registry.example.com/go-microservice:1.0.0
```

### Running with Docker

```bash
# Run the container
docker run -d \
  --name go-microservice \
  -p 8080:8080 \
  -e ENVIRONMENT=production \
  -e DATABASE_HOST=postgres.example.com \
  -e DATABASE_PASSWORD=secure_password \
  go-microservice:latest
```

### Docker Compose (Production)

```yaml
version: '3.8'

services:
  app:
    image: go-microservice:latest
    ports:
      - "8080:8080"
    environment:
      ENVIRONMENT: production
      DATABASE_HOST: postgres
      DATABASE_PASSWORD: ${DB_PASSWORD}
    restart: unless-stopped
    depends_on:
      - postgres

  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    restart: unless-stopped

volumes:
  postgres_data:
```

---

## Kubernetes Deployment

### Prerequisites

- Kubernetes cluster (1.20+)
- kubectl configured
- Docker registry access

### Namespace

```yaml
# namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: microservice
```

### ConfigMap

```yaml
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
  namespace: microservice
data:
  ENVIRONMENT: "production"
  SERVER_PORT: "8080"
  TRACING_ENABLED: "true"
  TRACING_SERVICE_NAME: "go-microservice"
  LOGGING_LEVEL: "info"
  LOGGING_FORMAT: "json"
```

### Secrets

```yaml
# secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: app-secrets
  namespace: microservice
type: Opaque
stringData:
  DATABASE_PASSWORD: "your-secure-password"
  DATABASE_USER: "postgres"
```

### Deployment

```yaml
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: go-microservice
  namespace: microservice
  labels:
    app: go-microservice
spec:
  replicas: 3
  selector:
    matchLabels:
      app: go-microservice
  template:
    metadata:
      labels:
        app: go-microservice
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
        prometheus.io/path: "/metrics"
    spec:
      containers:
      - name: app
        image: go-microservice:latest
        imagePullPolicy: Always
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: DATABASE_HOST
          value: "postgres-service"
        - name: DATABASE_PORT
          value: "5432"
        - name: DATABASE_DBNAME
          value: "microservice"
        envFrom:
        - configMapRef:
            name: app-config
        - secretRef:
            name: app-secrets
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
          timeoutSeconds: 5
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 3
```

### Service

```yaml
# service.yaml
apiVersion: v1
kind: Service
metadata:
  name: go-microservice
  namespace: microservice
  labels:
    app: go-microservice
spec:
  type: ClusterIP
  ports:
  - port: 80
    targetPort: 8080
    protocol: TCP
    name: http
  selector:
    app: go-microservice
```

### Ingress

```yaml
# ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: go-microservice
  namespace: microservice
  annotations:
    kubernetes.io/ingress.class: "nginx"
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
spec:
  tls:
  - hosts:
    - api.example.com
    secretName: api-tls
  rules:
  - host: api.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: go-microservice
            port:
              number: 80
```

### HorizontalPodAutoscaler

```yaml
# hpa.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: go-microservice
  namespace: microservice
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: go-microservice
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

### Deploy to Kubernetes

```bash
# Apply all configurations
kubectl apply -f namespace.yaml
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml
kubectl apply -f ingress.yaml
kubectl apply -f hpa.yaml

# Verify deployment
kubectl get pods -n microservice
kubectl get svc -n microservice
kubectl logs -f deployment/go-microservice -n microservice
```

---

## Cloud Platforms

### AWS ECS/Fargate

```json
{
  "family": "go-microservice",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "256",
  "memory": "512",
  "containerDefinitions": [
    {
      "name": "app",
      "image": "go-microservice:latest",
      "portMappings": [
        {
          "containerPort": 8080,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "ENVIRONMENT",
          "value": "production"
        }
      ],
      "secrets": [
        {
          "name": "DATABASE_PASSWORD",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:db-password"
        }
      ],
      "healthCheck": {
        "command": ["CMD-SHELL", "wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1"],
        "interval": 30,
        "timeout": 5,
        "retries": 3
      },
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/go-microservice",
          "awslogs-region": "us-east-1",
          "awslogs-stream-prefix": "ecs"
        }
      }
    }
  ]
}
```

### Google Cloud Run

```yaml
# cloudrun.yaml
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: go-microservice
spec:
  template:
    spec:
      containers:
      - image: gcr.io/project-id/go-microservice:latest
        ports:
        - containerPort: 8080
        env:
        - name: ENVIRONMENT
          value: "production"
        resources:
          limits:
            memory: "512Mi"
            cpu: "1000m"
```

Deploy:
```bash
gcloud run deploy go-microservice \
  --image gcr.io/project-id/go-microservice:latest \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated
```

### Azure Container Instances

```bash
az container create \
  --resource-group myResourceGroup \
  --name go-microservice \
  --image go-microservice:latest \
  --dns-name-label go-microservice \
  --ports 8080 \
  --environment-variables \
    ENVIRONMENT=production \
    DATABASE_HOST=postgres.azure.com \
  --secure-environment-variables \
    DATABASE_PASSWORD=secure_password
```

---

## Environment Configuration

### Production Environment Variables

```bash
# Application
ENVIRONMENT=production
VERSION=1.0.0

# Server
SERVER_PORT=8080
SERVER_READ_TIMEOUT=15s
SERVER_WRITE_TIMEOUT=15s
SERVER_IDLE_TIMEOUT=60s

# Database
DATABASE_HOST=your-db-host.com
DATABASE_PORT=5432
DATABASE_USER=app_user
DATABASE_PASSWORD=secure_password
DATABASE_DBNAME=microservice_prod
DATABASE_SSLMODE=require
DATABASE_MAX_OPEN_CONNS=25
DATABASE_MAX_IDLE_CONNS=5
DATABASE_CONN_MAX_LIFETIME=5m

# Tracing
TRACING_ENABLED=true
TRACING_SERVICE_NAME=go-microservice
TRACING_JAEGER_URL=http://jaeger-collector:14268/api/traces
TRACING_SAMPLE_RATE=0.1

# Logging
LOGGING_LEVEL=info
LOGGING_FORMAT=json
```

### Security Best Practices

1. **Never commit secrets**: Use secret management systems
2. **Use environment variables**: For all sensitive data
3. **Rotate credentials**: Regularly update passwords and tokens
4. **Least privilege**: Grant minimum required permissions
5. **Enable SSL/TLS**: Always use encrypted connections
6. **Network security**: Use VPCs, security groups, firewalls

---

## Monitoring Setup

### Prometheus

```yaml
# prometheus-config.yaml
scrape_configs:
  - job_name: 'go-microservice'
    kubernetes_sd_configs:
      - role: pod
        namespaces:
          names:
            - microservice
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
        action: keep
        regex: true
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_path]
        action: replace
        target_label: __metrics_path__
        regex: (.+)
      - source_labels: [__address__, __meta_kubernetes_pod_annotation_prometheus_io_port]
        action: replace
        regex: ([^:]+)(?::\d+)?;(\d+)
        replacement: $1:$2
        target_label: __address__
```

### Grafana Dashboard

Import dashboard JSON from `/docs/grafana/dashboard.json`

Key metrics to monitor:
- Request rate and latency
- Error rate
- Database connection pool
- Memory and CPU usage
- Active goroutines

### Jaeger

Deploy Jaeger operator or use managed service:

```bash
kubectl create namespace observability
kubectl create -f https://github.com/jaegertracing/jaeger-operator/releases/download/v1.42.0/jaeger-operator.yaml -n observability
```

---

## Database Migration

### Before Deployment

```bash
# Test migrations on staging
make migrate-up

# Backup production database
pg_dump -h prod-db.example.com -U postgres microservice > backup.sql

# Run migrations
migrate -path migrations \
  -database "postgres://user:pass@prod-db.example.com:5432/microservice?sslmode=require" \
  up
```

### Rollback Plan

```bash
# Rollback last migration
migrate -path migrations \
  -database "postgres://user:pass@prod-db.example.com:5432/microservice?sslmode=require" \
  down 1
```

---

## CI/CD Integration

### GitHub Actions (Deploy to Kubernetes)

```yaml
name: Deploy to Production

on:
  push:
    tags:
      - 'v*'

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Build and push Docker image
        run: |
          docker build -t registry.example.com/go-microservice:${{ github.ref_name }} .
          docker push registry.example.com/go-microservice:${{ github.ref_name }}

      - name: Deploy to Kubernetes
        run: |
          kubectl set image deployment/go-microservice \
            app=registry.example.com/go-microservice:${{ github.ref_name }} \
            -n microservice
```

---

## Health Checks

Configure load balancer health checks:

- **Liveness**: `GET /health` (restart if fails)
- **Readiness**: `GET /ready` (remove from load balancer if fails)
- **Interval**: 10 seconds
- **Timeout**: 5 seconds
- **Threshold**: 3 consecutive failures

---

## Troubleshooting

### Pod not starting

```bash
kubectl describe pod <pod-name> -n microservice
kubectl logs <pod-name> -n microservice
```

### Database connection issues

```bash
# Test database connectivity
kubectl run -it --rm debug --image=postgres:15-alpine --restart=Never -- \
  psql -h postgres-service -U postgres
```

### High memory usage

```bash
# Check memory usage
kubectl top pod -n microservice

# Adjust resource limits
kubectl edit deployment go-microservice -n microservice
```

---

## Backup and Disaster Recovery

### Database Backups

```bash
# Automated daily backups
0 2 * * * pg_dump -h prod-db -U postgres microservice | \
  gzip > /backups/microservice-$(date +\%Y\%m\%d).sql.gz
```

### Application State

- Stateless design allows easy recovery
- Configuration in ConfigMaps/Secrets
- Persistent data only in database

---

## Performance Tuning

### Database Connection Pool

```bash
DATABASE_MAX_OPEN_CONNS=25
DATABASE_MAX_IDLE_CONNS=5
DATABASE_CONN_MAX_LIFETIME=5m
```

### Go Runtime

```bash
GOMAXPROCS=4        # Number of CPU cores
GOGC=100            # GC percentage
```

### Kubernetes Resources

Start with:
- Requests: 100m CPU, 128Mi memory
- Limits: 500m CPU, 512Mi memory

Adjust based on monitoring data.

---

## Checklist Before Production

- [ ] All secrets in secret manager
- [ ] Database backups configured
- [ ] Monitoring and alerting setup
- [ ] Resource limits configured
- [ ] Health checks working
- [ ] SSL/TLS enabled
- [ ] Logging configured
- [ ] Error tracking setup
- [ ] Load testing completed
- [ ] Disaster recovery plan documented
- [ ] On-call rotation established

---

## Support

For deployment issues:
- Check logs: `kubectl logs -f deployment/go-microservice -n microservice`
- Review metrics: Prometheus/Grafana dashboards
- Check traces: Jaeger UI
- Contact: ops@example.com
