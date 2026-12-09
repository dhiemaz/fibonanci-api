
# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build application
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /app/fibonacci-api ./cmd

# Runtime stage
FROM scratch

WORKDIR /app

# Copy CA certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy executable
COPY --from=builder /app/fibonacci-api .

# Copy OpenAPI specification for Swagger UI
COPY --from=builder /app/api/openapi.yaml ./api/openapi.yaml

EXPOSE 8080

USER 65532:65532

ENTRYPOINT ["./fibonacci-api"]