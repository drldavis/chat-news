# Stage 1: Build frontend assets
FROM node:20-bullseye AS frontend-builder
WORKDIR /frontend

# Install dependencies and build the production bundle
COPY frontend/package*.json ./
RUN npm ci
COPY frontend ./
RUN npm run build

# Stage 2: Build Go application with cache mounts
FROM golang:1.24 AS builder
WORKDIR /app

# Copy go mod files first for better layer caching
COPY go.mod go.sum ./

# Download modules using cache mount
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy source code
COPY . .

# Install playwright CLI with matching version from go.mod
RUN --mount=type=cache,target=/go/pkg/mod \
    PWGO_VER=$(grep -oE "playwright-go v[0-9.]+\.[0-9]+" /app/go.mod | sed 's/playwright-go //g') \
    && echo "Installing Playwright CLI version: $PWGO_VER" \
    && go install github.com/playwright-community/playwright-go/cmd/playwright@${PWGO_VER}

# Build the application using cache mounts
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Stage 3: Final
FROM ubuntu:noble
WORKDIR /root/

# Copy the playwright CLI and app binary
COPY --from=builder /go/bin/playwright /app/main ./

# Copy static assets
COPY config.dev.json ./
COPY --from=frontend-builder /frontend/dist ./frontend/dist

# Install system dependencies first as root
RUN apt-get update && apt-get install -y ca-certificates tzdata \
    && ./playwright install-deps chromium \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user and set permissions
RUN useradd -m -s /bin/bash appuser \
    && chown -R appuser:appuser /root

# Switch to appuser and install browsers only (without deps)
USER appuser
RUN ./playwright install chromium

# Expose port 8080
EXPOSE 8080

# Run with config flag
CMD ["./main", "-config", "config.dev.json"]
