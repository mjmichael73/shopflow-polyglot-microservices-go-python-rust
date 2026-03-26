FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git protobuf-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./cmd/server

FROM alpine:3.19

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /app/bin/server /app/server

EXPOSE 8002

CMD ["/app/server"]
