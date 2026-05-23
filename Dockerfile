# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the server binary
# CGO_ENABLED=0 for a statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server/main.go

# Final stage
FROM alpine:3.19

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/server .

# Copy the data folder (needed for synthetic_cases.json)
COPY --from=builder /app/data ./data

# Expose the default Cloud Run port
EXPOSE 8080

# Run the server
CMD ["./server"]
