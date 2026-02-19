FROM golang:1.23-alpine AS builder
WORKDIR /app

COPY ./pkg /app/pkg
COPY ./services/payment-mock /app/services/payment-mock
WORKDIR /app/services/payment-mock
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/payment-mock ./cmd/main.go

FROM alpine:3.20
RUN adduser -D -g '' appuser
USER appuser
COPY --from=builder /bin/payment-mock /payment-mock
EXPOSE 8083
ENTRYPOINT ["/payment-mock"]

