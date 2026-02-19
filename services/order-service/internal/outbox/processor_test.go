package outbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/example/go-commerce/services/order-service/internal/domain"
	"github.com/example/go-commerce/services/order-service/internal/logger"
)

type fakeOutboxRepo struct {
	events   []domain.OutboxEvent
	marked   []string
	retried  []string
	fetchErr error
	markErr  error
}

func (f *fakeOutboxRepo) FetchUnpublishedOutbox(ctx context.Context, limit int) ([]domain.OutboxEvent, error) {
	if f.fetchErr != nil {
		return nil, f.fetchErr
	}
	return f.events, nil
}

func (f *fakeOutboxRepo) MarkOutboxPublished(ctx context.Context, eventID string) error {
	if f.markErr != nil {
		return f.markErr
	}
	f.marked = append(f.marked, eventID)
	return nil
}

func (f *fakeOutboxRepo) IncrementOutboxRetry(ctx context.Context, eventID string) error {
	f.retried = append(f.retried, eventID)
	return nil
}

type fakePublisher struct {
	keys []string
	err  error
}

func (f *fakePublisher) Publish(ctx context.Context, routingKey string, payload []byte) error {
	if f.err != nil {
		return f.err
	}
	f.keys = append(f.keys, routingKey)
	return nil
}

func TestProcessor_PublishAndMark(t *testing.T) {
	repo := &fakeOutboxRepo{events: []domain.OutboxEvent{{ID: "e-1", EventType: "OrderCreated.v1", Payload: []byte(`{"a":1}`)}}}
	pub := &fakePublisher{}
	p := NewProcessor(repo, pub, logger.New("test"), 10)

	stop := make(chan struct{})
	go p.Run(stop, 10*time.Millisecond)
	time.Sleep(25 * time.Millisecond)
	close(stop)

	if len(pub.keys) == 0 {
		t.Fatalf("expected publish to be called")
	}
	if len(repo.marked) == 0 || repo.marked[0] != "e-1" {
		t.Fatalf("expected event marked as published")
	}
}

func TestProcessor_PublishFail_DoesNotMark(t *testing.T) {
	repo := &fakeOutboxRepo{events: []domain.OutboxEvent{{ID: "e-1", EventType: "OrderCreated.v1", Payload: []byte(`{"a":1}`)}}}
	pub := &fakePublisher{err: errors.New("broker down")}
	p := NewProcessor(repo, pub, logger.New("test"), 10)

	p.flushOnce()

	if len(repo.marked) != 0 {
		t.Fatalf("expected no mark when publish fails")
	}
	if len(repo.retried) == 0 || repo.retried[0] != "e-1" {
		t.Fatalf("expected retry counter increment")
	}
}

