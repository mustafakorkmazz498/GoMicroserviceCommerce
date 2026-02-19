COMPOSE := docker compose

.PHONY: up down logs rebuild test migrate lint

up:
	$(COMPOSE) up -d rabbitmq redis postgres
	$(COMPOSE) --profile tools run --rm migrate-order
	$(COMPOSE) --profile tools run --rm migrate-inventory
	$(COMPOSE) --profile tools run --rm migrate-payment
	$(COMPOSE) --profile tools run --rm migrate-shipping
	$(COMPOSE) up -d order-service inventory-service payment-mock shipping-service

down:
	$(COMPOSE) down -v

logs:
	$(COMPOSE) logs -f --tail=200

rebuild:
	$(COMPOSE) build --no-cache order-service inventory-service payment-mock shipping-service

test:
	$(COMPOSE) run --rm order-service /bin/sh -c "echo 'container test entrypoint placeholder'"

lint:
	docker run --rm -v "%cd%:/workspace" -w /workspace golangci/golangci-lint:v1.61.0 golangci-lint run --config .golangci.yml ./services/order-service/... ./services/inventory-service/... ./services/payment-mock/... ./services/shipping-service/... ./pkg/...

migrate:
	$(COMPOSE) --profile tools run --rm migrate-order
	$(COMPOSE) --profile tools run --rm migrate-inventory
	$(COMPOSE) --profile tools run --rm migrate-payment
	$(COMPOSE) --profile tools run --rm migrate-shipping

