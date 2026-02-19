FROM golang:1.23-alpine AS builder
WORKDIR /app

COPY ./pkg /app/pkg
COPY ./services/inventory-service /app/services/inventory-service
WORKDIR /app/services/inventory-service
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/inventory-service ./cmd/main.go

FROM alpine:3.20
RUN adduser -D -g '' appuser
USER appuser
COPY --from=builder /bin/inventory-service /inventory-service
EXPOSE 8082
ENTRYPOINT ["/inventory-service"]

