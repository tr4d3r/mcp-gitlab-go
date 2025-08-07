# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o mcp-server-gitlab .

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/mcp-server-gitlab .

# Make binary executable
RUN chmod +x ./mcp-server-gitlab

# Set environment variables (can be overridden)
ENV GITLAB_API_URL=https://gitlab.com/api/v4

# Run the binary
CMD ["./mcp-server-gitlab"]
