# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Set the working directory
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o perplexity-cli .

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS calls
RUN apk --no-cache add ca-certificates

# Create a non-root user
RUN adduser -D -s /bin/sh perplexity-cli

WORKDIR /home/perplexity-cli

# Copy the binary from builder stage
COPY --from=builder /app/perplexity-cli .

# Change ownership to non-root user
RUN chown perplexity-cli:perplexity-cli perplexity-cli

# Switch to non-root user
USER perplexity-cli

# Set the entrypoint
ENTRYPOINT ["./perplexity-cli"]