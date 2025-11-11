# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Step 1: Copy go.mod and go.sum FIRST (for layer caching)
COPY go.mod go.sum ./

# Step 2: Download dependencies
RUN go mod download

# Step 3: Copy everything else
COPY . .

# Step 4: Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bot ./cmd/bot/main.go

# Final stage
FROM alpine:latest

# Install CA certificates (required for HTTPS calls to Discord API)
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy binary from builder stage
COPY --from=builder /app/bot .

# Copy env example (will be overridden by docker-compose env_file)
COPY .env.example .env

# Run the bot
CMD ["./bot"]