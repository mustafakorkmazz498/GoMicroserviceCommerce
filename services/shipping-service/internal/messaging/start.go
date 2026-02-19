package messaging

import (
	"context"

	"go.uber.org/fx"

	"github.com/example/go-commerce/services/shipping-service/internal/subscriber"
)

func StartConsumers(lc fx.Lifecycle, consumer *subscriber.PaymentApprovedConsumer) {
	stop := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go consumer.Run(stop)
			return nil
		},
		OnStop: func(context.Context) error {
			close(stop)
			return nil
		},
	})
}

