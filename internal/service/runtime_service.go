package service

import (
	"context"
	"errors"

	"cardgame/internal/arena"
)

func (s *Service) CollectReplay(ctx context.Context, source arena.Source, matchIDs []string, policy arena.Policy) ([]arena.Segment, error) {
	segments, err := arena.Collect(ctx, source, matchIDs)
	if err != nil {
		return nil, err
	}
	if policy == nil {
		return segments, nil
	}
	for _, segment := range segments {
		if err := policy.Check(segment); err != nil {
			return nil, err
		}
	}
	return segments, nil
}

func (s *Service) PublishReplay(ctx context.Context, publisher arena.Publisher, eventID string, segment arena.Segment, maxAttempts int) error {
	return arena.RunRetries(ctx, maxAttempts, func(callCtx context.Context) error {
		return publisher.Publish(callCtx, eventID, arena.CloneSegment(segment))
	})
}

func (s *Service) BuildAndCacheSummary(cache *arena.SummaryCache, matchID string, segments []arena.Segment, failAt int) (arena.Summary, error) {
	summary, err := arena.BuildSummary(matchID, arena.CloneSegments(segments), failAt)
	if err != nil {
		return arena.Summary{}, err
	}
	if !summary.Ready {
		return arena.Summary{}, errors.New("summary is incomplete")
	}
	cache.Store(summary)
	return summary, nil
}

func (s *Service) QueueReplayExport(queue *arena.ExportQueue, segments []arena.Segment) {
	queue.Enqueue(arena.CloneSegments(segments))
}

func (s *Service) ApplyReplayState(cache *arena.SegmentCache, segment arena.Segment) bool {
	return cache.Put(arena.CloneSegment(segment))
}

// DispatchEnvelope stamps the envelope with the current match's identity
// (matchID and player) at acquisition time and delivers a detached snapshot
// to the consumer. Player is passed straight through to Acquire — never
// filled in only-when-empty — so each match's player is isolated from the
// previous match that recycled the same pooled envelope.
func (s *Service) DispatchEnvelope(pool *arena.EnvelopePool, matchID, player string, payload []byte, consume func(arena.Envelope)) {
	envelope := pool.Acquire(matchID, player, payload)
	snapshot := pool.Snapshot(envelope)
	pool.Release(envelope)
	consume(snapshot)
}
