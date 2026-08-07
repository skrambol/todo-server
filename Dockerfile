FROM golang:1.23-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -o /app/main ./cmd/server

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
COPY secrets/api_keys.txt secrets/api_keys.txt
COPY data/todos.json data/todos.json

RUN chown -R 1000:1000 /app/main /app/secrets /app/data
RUN chmod 640 /app/secrets/api_keys.txt
RUN chmod 640 /app/data/todos.json

USER 1000:1000
EXPOSE 8081
CMD ["./main"]
