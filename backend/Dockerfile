# Stage 1: Build binary
FROM golang:alpine AS builder

WORKDIR /app

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source dan compile binary statis
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server ./cmd/api

# Stage 2: Runtime image (non-root biner < 25 MB)
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata \
    && addgroup -S appgroup -g 1000 \
    && adduser -S appuser -u 1000 -G appgroup \
    && mkdir -p /var/www/uploads/public/ledger /var/www/uploads/private/kyc /app \
    && chown -R appuser:appgroup /var/www/uploads /app

WORKDIR /app

COPY --from=builder /app/server .
RUN chown appuser:appgroup /app/server

USER appuser

EXPOSE 8080

CMD ["./server"]
