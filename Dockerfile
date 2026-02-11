# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o shortener-api ./cmd/server

# Run stage
FROM gcr.io/distroless/static-debian12

WORKDIR /app

COPY --from=builder /app/shortener-api .
# Copy migrations if we ever want to run them from app container (optional)
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./shortener-api"]
