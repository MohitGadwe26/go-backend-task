# Stage 1: Build the Go App
FROM golang:alpine AS builder
WORKDIR /app

# Install SQLC globally inside the container
RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Copy module files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy your source code
COPY . .

# Generate the database code using the SQLC we just installed
RUN sqlc generate

# Build the final Go binary
RUN go build -o main ./cmd/server

# Stage 2: Run the app
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .

EXPOSE 3000
CMD ["./main"]