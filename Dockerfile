# syntax=docker/dockerfile:1

# Development stage with Air for hot reload
FROM golang:1.25-alpine AS development

# Install required packages
RUN apk add --no-cache \
    git \
    make \
    curl \
    bash

# Set working directory
WORKDIR /app

# Install Air for hot reload
RUN go install github.com/air-verse/air@latest

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the entire project
COPY . .

# Expose ports
EXPOSE 8080 8081 50051

# Default command (will be overridden by docker-compose)
CMD ["air", "-c", ".air.toml"]

# Builder stage for production
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git make

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/rest cmd/rest/main.go
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/graphql cmd/graphql/main.go
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/grpc cmd/grpc/main.go

# Production stage
FROM alpine:latest AS production

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app

# Copy binaries from builder
COPY --from=builder /app/bin/rest /app/bin/rest
COPY --from=builder /app/bin/graphql /app/bin/graphql
COPY --from=builder /app/bin/grpc /app/bin/grpc

# Copy migration files
COPY --from=builder /app/db/migrations /app/db/migrations

# Change ownership
RUN chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Expose ports
EXPOSE 8080 8081 50051

# Default command (REST API)
CMD ["/app/bin/rest"]
