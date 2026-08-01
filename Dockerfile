# Stage 1: Build the Go application
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy dependency files first for Docker layer caching.
COPY go.mod go.sum ./

RUN go mod download

# Copy the rest of the source code.
COPY . .

# Build a static Linux binary.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /app/cardcheck-api \
    ./cmd/api


# Stage 2: Run the compiled application
FROM alpine:3.21

WORKDIR /app

# Required for HTTPS/TLS connections to Neon.
RUN apk add --no-cache ca-certificates && \
    addgroup -S cardcheck && \
    adduser -S cardcheck -G cardcheck

COPY --from=builder /app/cardcheck-api ./cardcheck-api

USER cardcheck

EXPOSE 8097

CMD ["./cardcheck-api"]
