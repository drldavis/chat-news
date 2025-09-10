# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod and sum files first for better dependency caching
COPY go.mod go.sum ./

# Download Go dependencies (this layer will be cached unless go.mod/go.sum change)
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage - Use official Playwright image with all browsers and dependencies
FROM mcr.microsoft.com/playwright:v1.52.0-jammy

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Copy the pre-built frontend from CI (expect it to be in the build context)
COPY frontend-nextjs/out ./frontend-nextjs/out

# Copy config file
COPY config.dev.json ./

# Create non-root user for security
RUN useradd -m -s /bin/bash appuser && \
    chown -R appuser:appuser /root && \
    # Ensure appuser can write to playwright cache directory
    chown -R appuser:appuser /ms-playwright
USER appuser

# Expose port 8080
EXPOSE 8080

# Run with config flag
CMD ["./main", "-config", "config.dev.json"]