# Build stage
FROM golang:1.24-alpine AS builder

# Install dependencies
RUN apk add --no-cache ca-certificates git protobuf protobuf-dev tzdata

# Set the working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

# Final stage
FROM alpine:3.19

# Install ca-certificates for HTTPS and create non-root user
RUN apk --no-cache add ca-certificates tzdata && \
    adduser -D -s /bin/sh appuser

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Change ownership to appuser
RUN chown appuser:appuser main

# Switch to non-root user
USER appuser

# Expose ports
EXPOSE 8080 9090

# Command to run
CMD ["./main"]
