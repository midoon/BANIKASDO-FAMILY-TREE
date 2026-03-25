ARG GO_VERSION=1.21

# ── Stage 1: Build ──────────────────────────────────────────────
FROM golang:${GO_VERSION}-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Cache go modules layer
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s -extldflags '-static'" \
    -o family-tree .

# ── Stage 2: Runtime ─────────────────────────────────────────────
FROM scratch

# Copy essentials from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /app/family-tree /family-tree

# Metadata
LABEL maintainer="family-tree-app" \
      version="1.0.0" \
      description="Family Tree Tracker - Go Backend"

EXPOSE 8080

ENTRYPOINT ["/family-tree"]