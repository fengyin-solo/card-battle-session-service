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

func (c *SegmentCache) Put(segment Segment) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.segments[segment.MatchID]
	if ok && segment.Version < current.Version {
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
			err = fmt.Errorf("summary build panic: %v", recovered)
		}
	}()
	summary = Summary{MatchID: matchID, Lines: make([]string, 0, len(segments))}
	for index, segment := range segments {
		summary.Lines = append(summary.Lines, string(segment.Payload))
		if index == failAt {
			panic("segment decoder rejected payload")
		}
	}
	summary.Ready = true
	return summary, nil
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
