# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy dependency definition files
COPY go.mod go.sum ./
RUN go mod download

# Copy all source files
COPY . .

# Build statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server/main.go

# Final release stage
FROM alpine:3.19

WORKDIR /app

# Copy built binary from builder stage
COPY --from=builder /app/main .

# Expose server port
EXPOSE 5286

# Run the compiled binary
CMD ["./main"]
