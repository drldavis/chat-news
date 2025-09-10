# Build stage
FROM golang:1.24 AS builder

WORKDIR /app

# Copy go mod and sum files first for better dependency caching
COPY go.mod go.sum ./

# Download Go dependencies (this layer will be cached unless go.mod/go.sum change)
RUN go mod download

# Copy source code
COPY . .

# Install playwright CLI with matching version from go.mod
RUN PWGO_VER=$(grep -oE "playwright-community/playwright-go v[0-9.]+\.[0-9]+" /app/go.mod | sed 's/.*v/v/') \
    && go install github.com/playwright-community/playwright-go/cmd/playwright@${PWGO_VER}

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage - Use Ubuntu noble as recommended by official playwright-go example
FROM ubuntu:noble

WORKDIR /root/

# Install system dependencies first (changes rarely, good for caching)
RUN apt-get update && apt-get install -y ca-certificates tzdata && rm -rf /var/lib/apt/lists/*

# Copy playwright CLI and install browsers (changes rarely, good for caching)
COPY --from=builder /go/bin/playwright .
RUN ./playwright install chromium && ./playwright install-deps chromium

# Copy static assets that change less frequently
COPY config.dev.json ./
COPY frontend-nextjs/out ./frontend-nextjs/out

# Copy the binary last (changes most frequently, worst for caching)
COPY --from=builder /app/main .

# Create non-root user for security
RUN useradd -m -s /bin/bash appuser && \
    chown -R appuser:appuser /root
USER appuser

# Expose port 8080
EXPOSE 8080

# Run with config flag
CMD ["./main", "-config", "config.dev.json"]