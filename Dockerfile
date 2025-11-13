# Build stage
FROM golang:1.23-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o expense-tracker ./cmd/expense-tracker

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Create app directory
WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/expense-tracker .

# Create volume for data persistence
VOLUME ["/root/data"]

# Set working directory for data
WORKDIR /root/data

# Set the binary as entrypoint
ENTRYPOINT ["/root/expense-tracker"]

# Default command
CMD ["help"]
