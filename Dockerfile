FROM golang:1.24-alpine3.21 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -ldflags="-w -s" -o go-server main.go && \
    go install github.com/pressly/goose/v3/cmd/goose@latest

FROM alpine:latest

RUN apk --no-cache add ca-certificates
WORKDIR /app

COPY --from=builder /app/go-server /app/go-server
COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY --from=builder /app/internal/sqlc/migrations ./migrations

EXPOSE 8080

# Use a shell script for better signal handling
COPY entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

CMD ["/app/entrypoint.sh"]