FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY order-service/go.mod order-service/go.sum ./
RUN go mod download

COPY order-service/ .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./cmd/server

FROM alpine:3.19

RUN apk add --no-cache ca-certificates wget

WORKDIR /app
COPY --from=builder /app/bin/server /app/server

EXPOSE 8002

CMD ["/app/server"]
