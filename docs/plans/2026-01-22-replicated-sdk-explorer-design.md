# Replicated SDK Explorer - Design Document

**Date:** 2026-01-22
**Purpose:** Pedagogical tool for exploring Replicated SDK APIs in development environments

## Overview

The Replicated SDK Explorer is a Go application that periodically queries the Replicated SDK APIs and logs their responses in a machine-parseable format. It runs as a Kubernetes pod alongside the Replicated SDK, providing developers with real-time visibility into SDK behavior during chart development.

## Goals

- **Educational:** Help developers understand what data the Replicated SDK provides
- **Safe:** Read-only operations with no state modifications
- **Observable:** Machine-parseable logs suitable for analysis and monitoring
- **Cloud-Native:** 12-factor app design, CIS benchmark compliant, Kubernetes-optimized

## Architecture

### Overall Design

The application runs as a long-lived process with three independent polling goroutines:

1. **App APIs Goroutine** - Queries application-related endpoints
2. **License APIs Goroutine** - Queries license-related endpoints
3. **Integration APIs Goroutine** - Queries development mode endpoints

Each goroutine operates on its own configurable interval. The application has no external dependencies beyond the Go standard library and uses fail-fast error handling: any API failure causes the process to exit, triggering a Kubernetes restart.

### API Coverage

The application queries these read-only SDK endpoints:

**App APIs:**
- `GET /api/v1/app/info` - Application instance details
- `GET /api/v1/app/status` - Resource states and overall status
- `GET /api/v1/app/updates` - Available upgrades
- `GET /api/v1/app/history` - Deployment history

**License APIs:**
- `GET /api/v1/license/info` - License metadata and entitlements
- `GET /api/v1/license/fields` - All license fields with signatures

**Integration APIs:**
- `GET /api/v1/integration/status` - Development mode status
- `GET /api/v1/integration/mock-data` - Mock data configuration

## Configuration

All configuration options are available as both command-line flags and environment variables. Flags take precedence over environment variables.

### SDK Connection

| Flag | Environment Variable | Default | Description |
|------|---------------------|---------|-------------|
| `--sdk-host` | `REPLICATED_SDK_HOST` | (required) | SDK service hostname:port |
| `--sdk-scheme` | `REPLICATED_SDK_SCHEME` | `http` | Protocol (`http` or `https`) |
| `--insecure` | `INSECURE` | `false` | Skip TLS certificate verification |
| `--ca-cert` | `CA_CERT` | `""` | Path to custom CA certificate |

### Polling Intervals

| Flag | Environment Variable | Default | Description |
|------|---------------------|---------|-------------|
| `--app-interval` | `APP_INTERVAL` | `30s` | App API polling frequency |
| `--license-interval` | `LICENSE_INTERVAL` | `5m` | License API polling frequency |
| `--integration-interval` | `INTEGRATION_INTERVAL` | `1m` | Integration API polling frequency |

### API Selection

| Flag | Environment Variable | Default | Description |
|------|---------------------|---------|-------------|
| `--enable-app-apis` | `ENABLE_APP_APIS` | `true` | Enable app API group |
| `--enable-license-apis` | `ENABLE_LICENSE_APIS` | `true` | Enable license API group |
| `--enable-integration-apis` | `ENABLE_INTEGRATION_APIS` | `true` | Enable integration API group |

### HTTP Client

| Flag | Environment Variable | Default | Description |
|------|---------------------|---------|-------------|
| `--timeout` | `HTTP_TIMEOUT` | `10s` | HTTP request timeout |
| `--user-agent` | `USER_AGENT` | `replicated-sdk-explorer/1.0` | User-Agent header |

All duration values use Go's `time.ParseDuration` format (e.g., `30s`, `5m`, `1h`).

## Polling Mechanism

### Goroutine Structure

Three independent goroutines run concurrently:

**App APIs Goroutine** (if enabled):
- Queries all four app endpoints sequentially
- Uses `time.NewTicker` with `--app-interval`
- Default: every 30 seconds

**License APIs Goroutine** (if enabled):
- Queries both license endpoints sequentially
- Uses `time.NewTicker` with `--license-interval`
- Default: every 5 minutes (license data changes rarely)

**Integration APIs Goroutine** (if enabled):
- Queries both integration endpoints sequentially
- Uses `time.NewTicker` with `--integration-interval`
- Default: every 1 minute

### Error Handling

The application uses fail-fast error handling:

1. Any HTTP request failure (network error, non-2xx status, timeout) is logged
2. The goroutine calls `os.Exit(1)` immediately
3. Kubernetes restarts the pod via the restart policy
4. No retries, exponential backoff, or circuit breakers

This approach relies on Kubernetes orchestration for resilience and keeps the implementation simple.

## Log Output Format

All logs are written to stdout in JSON Lines (JSONL) format - one JSON object per line.

### Success Log Entry

```json
{
  "timestamp": "2026-01-22T10:30:45.123Z",
  "api": "app/info",
  "api_group": "app",
  "method": "GET",
  "url": "http://replicated:3000/api/v1/app/info",
  "status_code": 200,
  "duration_ms": 45,
  "success": true,
  "response": {
    "appSlug": "myapp",
    "channelID": "stable",
    ...
  }
}
```

### Error Log Entry

```json
{
  "timestamp": "2026-01-22T10:30:45.123Z",
  "api": "app/info",
  "api_group": "app",
  "method": "GET",
  "url": "http://replicated:3000/api/v1/app/info",
  "success": false,
  "error": "connection refused",
  "duration_ms": 5002
}
```

### Field Definitions

- `timestamp`: RFC3339 format with milliseconds
- `api`: Short API identifier (e.g., `app/info`, `license/fields`)
- `api_group`: Category (`app`, `license`, or `integration`)
- `method`: HTTP method (always `GET`)
- `url`: Full URL queried
- `status_code`: HTTP response status code (omitted on network errors)
- `duration_ms`: Request duration in milliseconds
- `success`: Boolean indicating 2xx status
- `response`: Full JSON response body from SDK (nested object)
- `error`: Error message (only present when `success: false`)

## Docker Image

### Multi-Stage Build

**Builder Stage:**
```dockerfile
FROM golang:1.25-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o replicated-sdk-explorer ./cmd/replicated-sdk-explorer
```

**Runtime Stage:**
```dockerfile
FROM alpine:3.19
RUN apk --no-cache add ca-certificates && \
    addgroup -g 65532 nonroot && \
    adduser -u 65532 -G nonroot -s /bin/false -D nonroot
WORKDIR /app
COPY --from=builder /build/replicated-sdk-explorer .
USER 65532:65532
ENTRYPOINT ["/app/replicated-sdk-explorer"]
```

### Security Features

- **Static binary:** CGO disabled for portability and security
- **Minimal base:** Alpine Linux (~5MB) with only ca-certificates
- **Non-root user:** UID/GID 65532 (standard nonroot user)
- **No shell:** User has `/bin/false` shell, reducing attack surface
- **Stripped binary:** `-ldflags="-w -s"` removes debug symbols

## CIS Benchmark Compliance

### Kubernetes Pod Security

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: replicated-sdk-explorer
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 65532
    runAsGroup: 65532
    fsGroup: 65532
    seccompProfile:
      type: RuntimeDefault
  containers:
  - name: explorer
    image: replicated-sdk-explorer:latest
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      runAsNonRoot: true
      runAsUser: 65532
      capabilities:
        drop:
        - ALL
    resources:
      requests:
        memory: "64Mi"
        cpu: "100m"
      limits:
        memory: "128Mi"
        cpu: "200m"
```

### CIS Controls Implemented

- ✓ 5.2.1: Minimize container access to host resources (read-only filesystem)
- ✓ 5.2.2: Minimize privilege escalation (allowPrivilegeEscalation: false)
- ✓ 5.2.3: Minimize container capabilities (drop ALL)
- ✓ 5.2.4: Containers run as non-root user (UID 65532)
- ✓ 5.2.5: Immutable container filesystems (readOnlyRootFilesystem: true)
- ✓ 5.2.6: Seccomp profile applied (RuntimeDefault)
- ✓ 5.2.7: Resource limits defined (CPU and memory)

## Project Structure

```
replicated-sdk-explorer/
├── cmd/
│   └── replicated-sdk-explorer/
│       └── main.go              # Entry point, flag parsing, goroutine orchestration
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration struct and parsing logic
│   ├── client/
│   │   └── client.go            # HTTP client creation, TLS setup
│   ├── poller/
│   │   ├── poller.go            # Base polling logic
│   │   ├── app.go               # App API poller
│   │   ├── license.go           # License API poller
│   │   └── integration.go       # Integration API poller
│   └── logger/
│       └── logger.go            # JSON Lines logging utilities
├── docs/
│   └── plans/
│       └── 2026-01-22-replicated-sdk-explorer-design.md
├── Dockerfile
├── go.mod
└── go.sum
```

## Testing Strategy

### Local Development

```bash
# Run against local SDK instance
go run cmd/replicated-sdk-explorer/main.go \
  --sdk-host=localhost:3000 \
  --app-interval=10s \
  --license-interval=30s \
  --integration-interval=15s

# Test with selective APIs
go run cmd/replicated-sdk-explorer/main.go \
  --sdk-host=localhost:3000 \
  --enable-app-apis=false \
  --enable-license-apis=false \
  --enable-integration-apis=true
```

### Docker Testing

```bash
# Build image
docker build -t replicated-sdk-explorer:latest .

# Run with environment variables
docker run --rm \
  -e REPLICATED_SDK_HOST=replicated:3000 \
  -e APP_INTERVAL=30s \
  replicated-sdk-explorer:latest

# Run with flags (override entrypoint)
docker run --rm replicated-sdk-explorer:latest \
  --sdk-host=replicated:3000 \
  --app-interval=10s
```

### Log Analysis

```bash
# Filter logs by API
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.api=="app/status")'

# Extract only successful responses
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.success==true) | .response'

# Calculate average request duration
kubectl logs deployment/replicated-sdk-explorer | jq -s 'map(.duration_ms) | add/length'
```

## Kubernetes Deployment

### Example Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: replicated-sdk-explorer
  namespace: default
spec:
  replicas: 1
  selector:
    matchLabels:
      app: replicated-sdk-explorer
  template:
    metadata:
      labels:
        app: replicated-sdk-explorer
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
        fsGroup: 65532
        seccompProfile:
          type: RuntimeDefault
      containers:
      - name: explorer
        image: replicated-sdk-explorer:latest
        imagePullPolicy: Always
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          runAsNonRoot: true
          runAsUser: 65532
          capabilities:
            drop:
            - ALL
        env:
        - name: REPLICATED_SDK_HOST
          value: "replicated:3000"
        - name: REPLICATED_SDK_SCHEME
          value: "http"
        - name: APP_INTERVAL
          value: "30s"
        - name: LICENSE_INTERVAL
          value: "5m"
        - name: INTEGRATION_INTERVAL
          value: "1m"
        resources:
          requests:
            memory: "64Mi"
            cpu: "100m"
          limits:
            memory: "128Mi"
            cpu: "200m"
      restartPolicy: Always
```

### HTTPS with Custom CA

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: sdk-ca-cert
data:
  ca.crt: |
    -----BEGIN CERTIFICATE-----
    ...
    -----END CERTIFICATE-----
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: replicated-sdk-explorer
spec:
  template:
    spec:
      containers:
      - name: explorer
        env:
        - name: REPLICATED_SDK_SCHEME
          value: "https"
        - name: CA_CERT
          value: "/certs/ca.crt"
        volumeMounts:
        - name: ca-cert
          mountPath: /certs
          readOnly: true
      volumes:
      - name: ca-cert
        configMap:
          name: sdk-ca-cert
```

## Observability

### Log Collection

The application logs to stdout in JSON Lines format, making it compatible with:

- **kubectl logs:** `kubectl logs -f deployment/replicated-sdk-explorer`
- **Grafana Loki:** Automatic parsing of JSON fields
- **Fluentd/Fluent Bit:** JSON parser plugins
- **Elasticsearch/OpenSearch:** JSON ingest pipelines
- **CloudWatch Logs:** JSON parsing filters

### Useful Queries

```bash
# Watch all API calls in real-time
kubectl logs -f deployment/replicated-sdk-explorer | jq -c '.'

# Show only errors
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.success==false)'

# Extract app status data
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.api=="app/status") | .response'

# Calculate request statistics
kubectl logs deployment/replicated-sdk-explorer | jq -s '
  group_by(.api) |
  map({
    api: .[0].api,
    count: length,
    avg_duration: (map(.duration_ms) | add / length),
    success_rate: (map(select(.success==true)) | length) / length
  })
'
```

## Future Enhancements (Not in Scope)

- Prometheus metrics endpoint for observability
- Webhook notifications on specific events
- Configurable log levels (debug, info, warn)
- Support for multiple SDK instances
- Historical data retention and comparison
- Web UI for real-time visualization

## References

- [Replicated SDK APIs](https://docs.replicated.com/reference/replicated-sdk-apis)
- [Replicated SDK Customization](https://docs.replicated.com/vendor/replicated-sdk-customizing)
- [CIS Kubernetes Benchmark](https://www.cisecurity.org/benchmark/kubernetes)
- [JSON Lines Format](https://jsonlines.org/)
