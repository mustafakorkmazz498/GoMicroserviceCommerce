FROM golang:1.23-alpine AS builder
WORKDIR /app

COPY ./pkg /app/pkg
COPY ./services/shipping-service /app/services/shipping-service
WORKDIR /app/services/shipping-service
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/shipping-service ./cmd/main.go

FROM alpine:3.20
RUN adduser -D -g '' appuser
USER appuser
COPY --from=builder /bin/shipping-service /shipping-service
EXPOSE 8084
ENTRYPOINT ["/shipping-service"]

