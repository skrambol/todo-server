FROM golang:1.23-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -o /app/main ./cmd/server

# Generate OpenAPI documentation
RUN go install github.com/swaggo/swag/cmd/swag@latest && swag init -g cmd/server/main.go -o docs/openapi -d .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /build/docs/openapi/openapi.json .
COPY api_keys.txt .
COPY todos.json .

RUN chown -R 1000:1000 /app
RUN chmod 640 /app/api_keys.txt
RUN chmod 640 /app/todos.json

USER 1000:1000
EXPOSE 8081
CMD ["./main"]
