# ============================================================================
# Build stage
# ============================================================================
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build binary (static, no cgo)
ARG VERSION=0.5.0
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s -X main.version=${VERSION}" \
    -o /rootbox \
    ./cmd/server

# ============================================================================
# Runtime stage
# ============================================================================
FROM alpine:3.20

RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    && addgroup -g 1000 rootbox \
    && adduser -D -u 1000 -G rootbox rootbox

WORKDIR /app

# Copy binary
COPY --from=builder /rootbox /app/rootbox

# Copy migrations (untuk run di startup)
COPY --from=builder /build/migrations /app/migrations

# Storage directory
RUN mkdir -p /app/storage/users && chown -R rootbox:rootbox /app

USER rootbox

EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/rootbox"]
