FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/transfer ./main.go

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /bin/transfer /usr/local/bin/transfer

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/transfer"]
