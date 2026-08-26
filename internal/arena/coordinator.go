package arena

import (
	"context"
	"sync"
)

type loadResult struct {
	segment Segment
	err     error
}

func Collect(ctx context.Context, source Source, matchIDs []string) ([]Segment, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan loadResult, len(matchIDs))
	var workers sync.WaitGroup
	workers.Add(len(matchIDs))
	for _, id := range matchIDs {
		id := id
		go func() {
			defer workers.Done()
			segment, err := source.Load(ctx, id)
			select {
			case results <- loadResult{segment: segment, err: err}:
			case <-ctx.Done():
			}
		}()
	}
	go func() {
		workers.Wait()
		close(results)
	}()

	segments := make([]Segment, 0, len(matchIDs))
	for result := range results {
		if result.err != nil {
			cancel()
			return nil, result.err
		}
		segments = append(segments, CloneSegment(result.segment))
	}
	return segments, nil
}

func RunRetries(ctx context.Context, maxAttempts int, operation func(context.Context) error) error {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		// Honor cancellation between attempts so a canceled request stops
		// publishing immediately instead of driving through every attempt.
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		lastErr = operation(ctx)
		if lastErr == nil || !IsTemporary(lastErr) {
			return lastErr
		}
	}
	return lastErr
}
