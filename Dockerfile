# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install protoc and required plugins, pinned: a newer plugin can require a
# newer Go than this image has. Keep the versions in step with Dockerfile.proto.
RUN apk add --no-cache protobuf-dev curl git make

# Install protoc-gen-go
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12

# Install protoc-gen-go-grpc
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2

# Install protoc-gen-grpc-gateway
RUN go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.29.0

# Install protoc-gen-openapiv2 (for Swagger/OpenAPI generation)
RUN go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.29.0

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Regenerate protobuf files from the shared proto contract.
RUN make proto

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o statistiloto-server cmd/server/main.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates wget

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/statistiloto-server .

# Copy .env file if it exists (for local development)
COPY --from=builder /app/.env.example .env.example

# Expose ports for REST gateway and gRPC
EXPOSE 8080 9090

# Run the application
CMD ["./statistiloto-server"]
