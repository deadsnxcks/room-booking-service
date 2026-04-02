FROM golang:1.26.1-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/test-backend/main.go

FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/main .

COPY --from=builder /app/migrations ./migrations

COPY --from=builder /app/.env ./.env

EXPOSE 8080

CMD ["./main"]