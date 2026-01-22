# Builder stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Copy dependency files
COPY go.mod ./
# No go.sum needed - project uses only standard library

# Copy source code
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o replicated-sdk-explorer ./cmd/replicated-sdk-explorer

# Runtime stage
FROM alpine:3.19

# Install CA certificates and create nonroot user
RUN apk --no-cache add ca-certificates && \
    addgroup -g 65532 nonroot && \
    adduser -u 65532 -G nonroot -s /bin/false -D nonroot

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/replicated-sdk-explorer .

# Run as nonroot user
USER 65532:65532

# Set entrypoint
ENTRYPOINT ["/app/replicated-sdk-explorer"]
