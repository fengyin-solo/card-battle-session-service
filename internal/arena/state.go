package arena

import (
	"fmt"
	"sync"
)

type SegmentCache struct {
	mu       sync.RWMutex
	segments map[string]Segment
}

func NewSegmentCache() *SegmentCache {
	return &SegmentCache{segments: make(map[string]Segment)}
}

// Put stores a segment unless a newer or equal-version segment is already
// cached for the match. A strictly older write (Version < cached Version) is
// rejected so that a delayed callback from an earlier processing round cannot
// regress an already-terminal state. Returns true when the write was accepted.
func (c *SegmentCache) Put(segment Segment) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if existing, ok := c.segments[segment.MatchID]; ok && segment.Version < existing.Version {
		return false
	}
	c.segments[segment.MatchID] = CloneSegment(segment)
	return true
}

func (c *SegmentCache) Get(matchID string) (Segment, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	segment, ok := c.segments[matchID]
	return CloneSegment(segment), ok
}

type Summary struct {
	MatchID string
	Lines   []string
	Ready   bool
}

type SummaryCache struct {
	mu      sync.RWMutex
	entries map[string]Summary
}

func NewSummaryCache() *SummaryCache {
	return &SummaryCache{entries: make(map[string]Summary)}
}

func BuildSummary(matchID string, segments []Segment, failAt int) (summary Summary, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			summary = Summary{}
			err = fmt.Errorf("summary build panic: %v", recovered)
		}
	}()
	working := Summary{MatchID: matchID, Lines: make([]string, 0, len(segments))}
	for index, segment := range segments {
		working.Lines = append(working.Lines, string(segment.Payload))
		if index == failAt {
			panic("segment decoder rejected payload")
		}
	}
	working.Ready = true
	return working, nil
}

func (c *SummaryCache) Store(summary Summary) {
	c.mu.Lock()
	defer c.mu.Unlock()
	copyOfSummary := summary
	copyOfSummary.Lines = append([]string(nil), summary.Lines...)
	c.entries[summary.MatchID] = copyOfSummary
}

func (c *SummaryCache) Load(matchID string) (Summary, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	summary, ok := c.entries[matchID]
	summary.Lines = append([]string(nil), summary.Lines...)
	return summary, ok
}
