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
    && echo "Installing Playwright CLI version: $PWGO_VER" \
    && go install github.com/playwright-community/playwright-go/cmd/playwright@${PWGO_VER} \
    && ls -la /go/bin/playwright \
    && /go/bin/playwright --version

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage - Use Ubuntu noble as recommended by official playwright-go example
FROM ubuntu:noble

WORKDIR /root/

# Install system dependencies first (changes rarely, good for caching)
RUN apt-get update && apt-get install -y ca-certificates tzdata nodejs npm && rm -rf /var/lib/apt/lists/*

# Set environment variables for Playwright
ENV PLAYWRIGHT_BROWSERS_PATH=/ms-playwright
ENV PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1

# Install Playwright Node.js version (what the Go library actually needs)
RUN echo "Installing Playwright Node.js version..." \
    && npm install -g playwright@1.52.0 \
    && echo "Installing Chromium browser and dependencies..." \
    && playwright install chromium \
    && playwright install-deps chromium \
    && echo "Verifying installation..." \
    && ls -la ~/.cache/ms-playwright/ || ls -la /root/.cache/ms-playwright/ || echo "Cache directory not found" \
    && playwright --version \
    && echo "Playwright Node.js installation complete"

# Also copy the Go playwright CLI for completeness
COPY --from=builder /go/bin/playwright ./playwright-go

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