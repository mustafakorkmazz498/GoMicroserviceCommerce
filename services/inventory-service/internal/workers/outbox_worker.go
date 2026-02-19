package workers

import (
	"context"
	"time"

	"go.uber.org/fx"

	"github.com/example/go-commerce/services/inventory-service/internal/config"
	"github.com/example/go-commerce/services/inventory-service/internal/outbox"
)

type OutboxWorker struct {
	processor *outbox.Processor
	interval  time.Duration
}

func NewOutboxWorker(cfg config.Config, processor *outbox.Processor) *OutboxWorker {
	return &OutboxWorker{processor: processor, interval: cfg.OutboxPublishInterval}
}

func Start(lc fx.Lifecycle, worker *OutboxWorker) {
	stop := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go worker.processor.Run(stop, worker.interval)
			return nil
		},
		OnStop: func(context.Context) error {
			close(stop)
			return nil
		},
	})
}

