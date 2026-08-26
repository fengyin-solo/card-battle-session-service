package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"cardgame/internal/arena"
)

type blockingRetryPublisher struct{ started chan struct{} }

func (p *blockingRetryPublisher) Publish(ctx context.Context, _ string, _ arena.Segment) error {
	select {
	case p.started <- struct{}{}:
	default:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(150 * time.Millisecond):
		return &arena.DeliveryError{Temporary: true, Err: errors.New("gateway busy")}
	}
}

func TestCanceledReplayPublishStopsRetrying(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	publisher := &blockingRetryPublisher{started: make(chan struct{}, 1)}
	done := make(chan error, 1)
	go func() {
		done <- (&Service{}).PublishReplay(ctx, publisher, "event-9", arena.Segment{MatchID: "match-9"}, 5)
	}()
	<-publisher.started
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("publish returned %v, want context canceled", err)
		}
	case <-time.After(80 * time.Millisecond):
		t.Fatal("publish kept retrying after request cancellation")
	}
}
