# Build stage
FROM golang:1.24.2-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git make

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./cmd/server/main.go

# Final stage
FROM alpine:3.17

WORKDIR /app

# Install dependencies
RUN apk add --no-cache postgresql-client bash netcat-openbsd

# Copy wait-for-postgres script
COPY wait-for-postgres.sh ./
RUN chmod +x wait-for-postgres.sh

# Copy the binary from builder
COPY --from=builder /app/bin/server /app/server
COPY --from=builder /app/configs ./configs
COPY --from=builder /app/migrations ./migrations

# Expose port
EXPOSE 8080

# Command to run the application
CMD ["sh", "-c", "./wait-for-postgres.sh postgres:5432 -- /app/server"]