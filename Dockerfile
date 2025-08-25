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

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Copy the pre-built frontend from CI (expect it to be in the build context)
COPY frontend-nextjs/out ./frontend-nextjs/out

# Copy config file
COPY config.dev.json ./

# Expose port 8080
EXPOSE 8080

# Run with config flag
CMD ["./main", "-config", "config.dev.json"]