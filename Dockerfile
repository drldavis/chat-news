# Build stage
FROM golang:1.24-alpine AS builder

# Install Node.js for building frontend
RUN apk add --no-cache nodejs npm

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy frontend source and build
COPY frontend-nextjs/ ./frontend-nextjs/
WORKDIR /app/frontend-nextjs
RUN npm ci && npm run build

# Switch back to app root
WORKDIR /app

# Copy remaining source code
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

# Copy the built frontend from builder stage
COPY --from=builder /app/frontend-nextjs/out ./frontend-nextjs/out

# Copy config file for production
COPY config.dev.json ./

# Expose port 8080
EXPOSE 8080

# Run with config flag
CMD ["./main", "-config", "config.dev.json"]