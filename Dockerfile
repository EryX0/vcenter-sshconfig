FROM golang:1.24-alpine3.23 AS builder

WORKDIR /app

COPY . .

RUN go build -o app cmd/main.go

FROM alpine:3.23

WORKDIR /opt

COPY --from=builder ./app .

EXPOSE 8080

CMD ["./app"]
