FROM golang:1.25.5-alpine3.23 AS builder

WORKDIR /app

COPY . .

RUN go mod tidy
RUN go build -o server ./cmd/server

FROM alpine:3.23.0
WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/sql ./sql

EXPOSE 8080
CMD ["./server"]

