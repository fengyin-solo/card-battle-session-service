package arena

import "sync"

type ExportQueue struct {
	mu      sync.Mutex
	pending [][]Segment
}

func NewExportQueue() *ExportQueue { return &ExportQueue{} }

func CloneSegments(segments []Segment) []Segment {
	cloned := make([]Segment, len(segments))
	for i, segment := range segments {
		cloned[i] = CloneSegment(segment)
	}
	return cloned
}

func (q *ExportQueue) Enqueue(segments []Segment) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.pending = append(q.pending, CloneSegments(segments))
}

func (q *ExportQueue) Drain() [][]Segment {
	q.mu.Lock()
	defer q.mu.Unlock()
	batches := make([][]Segment, len(q.pending))
	for i, batch := range q.pending {
		batches[i] = CloneSegments(batch)
	}
	q.pending = nil
	return batches
}

type Envelope struct {
	MatchID string
	Player  string
	Payload []byte
}

type EnvelopePool struct{ pool sync.Pool }

func NewEnvelopePool() *EnvelopePool {
	p := &EnvelopePool{}
	p.pool.New = func() any { return &Envelope{} }
	return p
}

// Acquire fetches an envelope from the pool and stamps it with the current
// match's identity. Player is assigned unconditionally so that a stale value
// left behind by a previous match can never bleed into the next one — the
// pool reuses the same *Envelope object across matches, so every field that
// carries identity must be (re)set here, not filled in only when empty.
func (p *EnvelopePool) Acquire(matchID, player string, payload []byte) *Envelope {
	envelope := p.pool.Get().(*Envelope)
	envelope.MatchID = matchID
	envelope.Player = player
	envelope.Payload = append(envelope.Payload[:0], payload...)
	return envelope
}

func (p *EnvelopePool) Snapshot(envelope *Envelope) Envelope {
	copyOfEnvelope := *envelope
	copyOfEnvelope.Payload = append([]byte(nil), envelope.Payload...)
	return copyOfEnvelope
}

func (p *EnvelopePool) Release(envelope *Envelope) {
	// Clear every identity-bearing field so a recycled envelope never carries
	// a previous match's player or match id into the next acquisition.
	envelope.MatchID = ""
	envelope.Player = ""
	envelope.Payload = envelope.Payload[:0]
	p.pool.Put(envelope)
}
