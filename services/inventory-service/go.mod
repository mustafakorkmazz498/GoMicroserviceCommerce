module github.com/example/go-commerce/services/inventory-service

go 1.23.0

require (
	github.com/example/go-commerce/pkg v0.0.0
	github.com/go-chi/chi/v5 v5.2.1
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.7.2
	github.com/rabbitmq/amqp091-go v1.10.0
	github.com/redis/go-redis/v9 v9.7.0
	go.uber.org/fx v1.23.0
)

replace github.com/example/go-commerce/pkg => ../../pkg

