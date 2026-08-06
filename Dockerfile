FROM golang:1.22-alpine AS builder

WORKDIR /build
COPY . .
RUN go build -o /app/main .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
COPY secrets/api_keys.txt secrets/api_keys.txt
COPY data/todos.json data/todos.json

RUN chown 1000:1000 /app/main /app/secrets /app/data
RUN chmod 600 /app/secrets/api_keys.txt
RUN chmod 640 /app/data/todos.json

USER 1000:1000
EXPOSE 8081
CMD ["./main"]
