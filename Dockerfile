# Stage 1: Modules caching
FROM golang:1.24 AS modules
COPY go.mod go.sum /modules/
WORKDIR /modules
RUN go mod download

# Stage 2: Build
FROM golang:1.24 AS builder
COPY --from=modules /go/pkg /go/pkg
COPY . /app
WORKDIR /app

# Install playwright CLI with matching version from go.mod
RUN PWGO_VER=$(grep -oE "playwright-go v[0-9.]+\.[0-9]+" /app/go.mod | sed 's/playwright-go //g') \
    && echo "Installing Playwright CLI version: $PWGO_VER" \
    && go install github.com/playwright-community/playwright-go/cmd/playwright@${PWGO_VER}

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Stage 3: Final
FROM ubuntu:noble
WORKDIR /root/

# Copy the playwright CLI and app binary
COPY --from=builder /go/bin/playwright /app/main ./

# Copy static assets
COPY config.dev.json ./
COPY frontend-nextjs/out ./frontend-nextjs/out

# Install system dependencies and browsers using Go Playwright CLI
RUN apt-get update && apt-get install -y ca-certificates tzdata \
    && ./playwright install --with-deps chromium \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user for security
RUN useradd -m -s /bin/bash appuser && \
    chown -R appuser:appuser /root
USER appuser

# Expose port 8080
EXPOSE 8080

# Run with config flag
CMD ["./main", "-config", "config.dev.json"]