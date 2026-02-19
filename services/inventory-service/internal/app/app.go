package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	contracts "github.com/example/go-commerce/pkg/contracts/events"
	pkgmessaging "github.com/example/go-commerce/pkg/messaging"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"

	"github.com/example/go-commerce/services/inventory-service/internal/config"
	"github.com/example/go-commerce/services/inventory-service/internal/handlers"
	invhttp "github.com/example/go-commerce/services/inventory-service/internal/http"
	"github.com/example/go-commerce/services/inventory-service/internal/logger"
	appmessaging "github.com/example/go-commerce/services/inventory-service/internal/messaging"
	"github.com/example/go-commerce/services/inventory-service/internal/outbox"
	"github.com/example/go-commerce/services/inventory-service/internal/repository"
	"github.com/example/go-commerce/services/inventory-service/internal/service"
	"github.com/example/go-commerce/services/inventory-service/internal/subscriber"
	"github.com/example/go-commerce/services/inventory-service/internal/workers"
)

func New() *fx.App {
	return fx.New(
		fx.Provide(
			func() config.Config { return config.Load() },
			func(cfg config.Config) *logger.Logger { return logger.New(cfg.ServiceName) },
			NewDB,
			NewRedis,
			NewRabbitConn,
			repository.NewPostgres,
			func(repo *repository.Postgres) *service.ReservationService { return service.NewReservationService(repo, repo) },
			service.NewStockService,
			func(ch *amqp091.Channel, cfg config.Config, svc *service.ReservationService, logg *logger.Logger) *subscriber.OrderCreatedConsumer {
				return subscriber.NewOrderCreatedConsumer(ch, cfg.RabbitMQExchange, svc, logg)
			},
			func(ch *amqp091.Channel, cfg config.Config) *outbox.RabbitPublisher {
				return outbox.NewRabbitPublisher(ch, cfg.RabbitMQExchange, cfg.ServiceName)
			},
			func(repo *repository.Postgres, pub *outbox.RabbitPublisher, logg *logger.Logger, cfg config.Config) *outbox.Processor {
				return outbox.NewProcessor(repo, pub, logg, cfg.OutboxBatchSize)
			},
			workers.NewOutboxWorker,
			handlers.NewStockHandler,
			handlers.NewHealthHandler,
			invhttp.NewRouter,
			invhttp.NewHTTPServer,
		),
		fx.Invoke(
			invhttp.RegisterRoutes,
			StartHTTPServer,
			workers.Start,
			appmessaging.StartConsumers,
		),
	)
}

func NewDB(cfg config.Config, logg *logger.Logger) (*pgxpool.Pool, error) {
	var lastErr error
	for i := 0; i < cfg.StartupMaxAttempts; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		pool, err := pgxpool.New(ctx, cfg.DBDSN)
		cancel()
		if err == nil {
			ctxPing, cancelPing := context.WithTimeout(context.Background(), 3*time.Second)
			err = pool.Ping(ctxPing)
			cancelPing()
			if err == nil {
				return pool, nil
			}
			pool.Close()
		}
		lastErr = err
		logg.Error("db_connect_retry", map[string]any{"attempt": i + 1, "error": errString(err)})
		time.Sleep(time.Duration(250*(i+1)) * time.Millisecond)
	}
	return nil, lastErr
}

func NewRedis(cfg config.Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	ctxPing, cancelPing := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelPing()
	if err := rdb.Ping(ctxPing).Err(); err != nil {
		return nil, err
	}
	return rdb, nil
}

func NewRabbitConn(cfg config.Config, logg *logger.Logger) (*amqp091.Connection, *amqp091.Channel, error) {
	var lastErr error
	for i := 0; i < cfg.StartupMaxAttempts; i++ {
		conn, err := amqp091.Dial(cfg.RabbitMQURL)
		if err == nil {
			ch, chErr := conn.Channel()
			if chErr == nil {
				if err = pkgmessaging.EnsureTopicExchange(ch, contracts.ExchangeEcommerceEvents); err == nil {
					err = pkgmessaging.EnsureDLX(ch)
				}
				if err == nil {
					return conn, ch, nil
				}
				_ = ch.Close()
			}
			_ = conn.Close()
			if chErr != nil {
				err = chErr
			}
		}
		lastErr = err
		logg.Error("rabbit_connect_retry", map[string]any{"attempt": i + 1, "error": errString(err)})
		time.Sleep(time.Duration(250*(i+1)) * time.Millisecond)
	}
	return nil, nil, lastErr
}

func StartHTTPServer(lc fx.Lifecycle, cfg config.Config, logg *logger.Logger, db *pgxpool.Pool, rdb *redis.Client, conn *amqp091.Connection, ch *amqp091.Channel, srv *http.Server) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				logg.Info("server_start", map[string]any{"port": cfg.HTTPPort})
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logg.Error("server_error", map[string]any{"error": err.Error()})
				}
			}()
			return nil
		},
		OnStop: func(context.Context) error {
			ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
			defer cancel()
			if err := srv.Shutdown(ctx); err != nil {
				logg.Error("shutdown_error", map[string]any{"error": err.Error()})
			}
			if ch != nil {
				_ = ch.Close()
			}
			if conn != nil {
				_ = conn.Close()
			}
			rdb.Close()
			db.Close()
			return nil
		},
	})
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

