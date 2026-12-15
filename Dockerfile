FROM golang:1.27 AS builder
WORKDIR /app

COPY go.mod ./

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o vanguard-server ./cmd/vanguard

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/vanguard-server .

EXPOSE 8000

CMD ["./vanguard-server"]
