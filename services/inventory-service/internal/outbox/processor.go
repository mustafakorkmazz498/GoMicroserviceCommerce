package outbox

import (
	"context"
	"time"

	"github.com/example/go-commerce/services/inventory-service/internal/domain"
	"github.com/example/go-commerce/services/inventory-service/internal/logger"
)

type Repository interface {
	FetchUnpublishedOutbox(ctx context.Context, limit int) ([]domain.OutboxEvent, error)
	MarkOutboxPublished(ctx context.Context, eventID string) error
}

type Publisher interface {
	Publish(ctx context.Context, routingKey string, payload []byte) error
}

type Processor struct {
	repo      Repository
	publisher Publisher
	logg      *logger.Logger
	batchSize int
}

func NewProcessor(repo Repository, publisher Publisher, logg *logger.Logger, batchSize int) *Processor {
	if batchSize <= 0 {
		batchSize = 50
	}
	return &Processor{repo: repo, publisher: publisher, logg: logg, batchSize: batchSize}
}

func (p *Processor) Run(stop <-chan struct{}, every time.Duration) {
	if every <= 0 {
		every = time.Second
	}
	ticker := time.NewTicker(every)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			p.flushOnce()
		}
	}
}

func (p *Processor) flushOnce() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	events, err := p.repo.FetchUnpublishedOutbox(ctx, p.batchSize)
	if err != nil {
		p.logg.Error("outbox_fetch_failed", map[string]any{"error": err.Error()})
		return
	}

	for _, ev := range events {
		pubCtx, pubCancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := p.publisher.Publish(pubCtx, ev.RoutingKey, ev.Payload)
		pubCancel()
		if err != nil {
			p.logg.Error("outbox_publish_failed", map[string]any{"event_id": ev.ID, "error": err.Error()})
			continue
		}

		markCtx, markCancel := context.WithTimeout(context.Background(), 2*time.Second)
		err = p.repo.MarkOutboxPublished(markCtx, ev.ID)
		markCancel()
		if err != nil {
			p.logg.Error("outbox_mark_published_failed", map[string]any{"event_id": ev.ID, "error": err.Error()})
		}
	}
}

