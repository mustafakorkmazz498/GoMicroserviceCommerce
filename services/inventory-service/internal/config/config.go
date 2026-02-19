package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServiceName           string
	HTTPPort              string
	HTTPReadTimeout       time.Duration
	HTTPWriteTimeout      time.Duration
	HTTPIdleTimeout       time.Duration
	ShutdownTimeout       time.Duration
	StartupMaxAttempts    int
	DBDSN                 string
	RedisAddr             string
	RabbitMQURL           string
	RabbitMQExchange      string
	OutboxPublishInterval time.Duration
	OutboxBatchSize       int
}

func Load() Config {
	return Config{
		ServiceName:           getEnv("SERVICE_NAME", "inventory-service"),
		HTTPPort:              getEnv("HTTP_PORT", "8082"),
		HTTPReadTimeout:       parseDurationEnv("HTTP_READ_TIMEOUT", 5*time.Second),
		HTTPWriteTimeout:      parseDurationEnv("HTTP_WRITE_TIMEOUT", 10*time.Second),
		HTTPIdleTimeout:       parseDurationEnv("HTTP_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout:       parseDurationEnv("SHUTDOWN_TIMEOUT", 10*time.Second),
		StartupMaxAttempts:    parseIntEnv("STARTUP_MAX_ATTEMPTS", 20),
		DBDSN:                 getEnv("DB_DSN", "postgres://inventory:inventory@localhost:5434/inventory_db?sslmode=disable"),
		RedisAddr:             getEnv("REDIS_ADDR", "localhost:6379"),
		RabbitMQURL:           getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		RabbitMQExchange:      getEnv("RABBITMQ_EXCHANGE", "ecommerce.events"),
		OutboxPublishInterval: parseDurationEnv("OUTBOX_PUBLISH_INTERVAL", 1*time.Second),
		OutboxBatchSize:       parseIntEnv("OUTBOX_BATCH_SIZE", 50),
	}
}

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func parseDurationEnv(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func parseIntEnv(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil || i <= 0 {
		return fallback
	}
	return i
}

