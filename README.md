# Replicated SDK Explorer

A pedagogical Go application that periodically queries [Replicated SDK APIs](https://docs.replicated.com/reference/replicated-sdk-apis) and logs responses in JSON Lines format for exploration during Helm chart development.

## Purpose

This tool helps developers understand what data the Replicated SDK provides by:
- Querying all read-only SDK API endpoints
- Logging complete API responses in machine-parseable format
- Running safely alongside the SDK in Kubernetes
- Supporting both HTTP and HTTPS with custom certificates

## Features

- **Read-Only:** Only queries GET endpoints, never modifies state
- **Configurable Intervals:** Different polling frequencies for app, license, and integration APIs
- **JSON Lines Logging:** One JSON object per line for easy parsing with `jq` or log aggregators
- **TLS Support:** HTTPS with custom CA certificates or insecure mode for self-signed certs
- **CIS Compliant:** Kubernetes deployment follows CIS benchmark security standards
- **Fail-Fast:** Exits on any error, relies on Kubernetes restart policy for resilience

## Quick Start

### Local Development

```bash
# Build
go build -o replicated-sdk-explorer ./cmd/replicated-sdk-explorer

# Run against local SDK
./replicated-sdk-explorer --sdk-host=localhost:3000

# Run with custom intervals
./replicated-sdk-explorer \
  --sdk-host=localhost:3000 \
  --app-interval=10s \
  --license-interval=1m \
  --integration-interval=30s
```

### Docker

```bash
# Build image
docker build -t replicated-sdk-explorer:latest .

# Run with environment variables
docker run --rm \
  -e REPLICATED_SDK_HOST=replicated:3000 \
  replicated-sdk-explorer:latest
```

### Kubernetes

```bash
# Deploy with HTTP
kubectl apply -f deploy/deployment.yaml

# View logs
kubectl logs -f deployment/replicated-sdk-explorer

# Filter logs with jq
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.api=="app/status")'
```

## Configuration

All options available as flags and environment variables (flags take precedence):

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

## API Endpoints Queried

### App APIs (every 30s by default)
- `GET /api/v1/app/info` - Application instance details
- `GET /api/v1/app/status` - Resource states and overall status
- `GET /api/v1/app/updates` - Available upgrades
- `GET /api/v1/app/history` - Deployment history

### License APIs (every 5m by default)
- `GET /api/v1/license/info` - License metadata and entitlements
- `GET /api/v1/license/fields` - All license fields with signatures

### Integration APIs (every 1m by default)
- `GET /api/v1/integration/status` - Development mode status
- `GET /api/v1/integration/mock-data` - Mock data configuration

## Log Format

JSON Lines format (one JSON object per line):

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
    "channelID": "stable"
  }
}
```

## Log Analysis Examples

```bash
# Watch all API calls in real-time
kubectl logs -f deployment/replicated-sdk-explorer | jq -c '.'

# Show only errors
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.success==false)'

# Extract app status data
kubectl logs deployment/replicated-sdk-explorer | jq 'select(.api=="app/status") | .response'

# Calculate average request duration by API
kubectl logs deployment/replicated-sdk-explorer | jq -s '
  group_by(.api) |
  map({
    api: .[0].api,
    avg_duration: (map(.duration_ms) | add / length)
  })
'
```

## Development

### Run Tests

```bash
go test ./... -v
```

### Project Structure

```
replicated-sdk-explorer/
├── cmd/replicated-sdk-explorer/       # Main entry point
├── internal/
│   ├── config/              # Configuration parsing
│   ├── client/              # HTTP client with TLS
│   ├── logger/              # JSON Lines logger
│   └── poller/              # API polling logic
├── deploy/                  # Kubernetes manifests
├── docs/plans/              # Design documents
├── Dockerfile
└── README.md
```

## Security

- Runs as non-root user (UID 65532)
- Read-only root filesystem
- All Linux capabilities dropped
- Seccomp profile enabled
- No shell access in container
- Minimal Alpine base image

## License

MIT

## References

- [Replicated SDK APIs](https://docs.replicated.com/reference/replicated-sdk-apis)
- [Replicated SDK Customization](https://docs.replicated.com/vendor/replicated-sdk-customizing)
- [JSON Lines Format](https://jsonlines.org/)
