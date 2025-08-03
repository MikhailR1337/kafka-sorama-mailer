# Multi-stage Dockerfile for Kafka microservices
FROM golang:1.24-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build argument to specify which service to build
ARG SERVICE_NAME

# Build the specified service (pure Go, no CGO needed)
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/${SERVICE_NAME}/

# Final stage - minimal runtime image
FROM alpine:latest

# Install ca-certificates for HTTPS calls and wget for health checks
RUN apk --no-cache add ca-certificates wget

# Create app directory
WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Default command (can be overridden)
CMD ["./main"]