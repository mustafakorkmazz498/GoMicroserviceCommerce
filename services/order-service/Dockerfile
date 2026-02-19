FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY ./pkg /app/pkg
COPY ./services/order-service /app/services/order-service
WORKDIR /app/services/order-service
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/order-service ./cmd/main.go

FROM alpine:3.20
RUN adduser -D -g '' appuser
USER appuser
COPY --from=builder /bin/order-service /order-service
EXPOSE 8081
ENTRYPOINT ["/order-service"]

