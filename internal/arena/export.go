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

func (p *EnvelopePool) Acquire(matchID, player string, payload []byte) *Envelope {
	envelope := p.pool.Get().(*Envelope)
	envelope.MatchID = matchID
	if envelope.Player == "" {
		envelope.Player = player
	}
	envelope.Payload = append(envelope.Payload[:0], payload...)
	return envelope
}

func (p *EnvelopePool) Snapshot(envelope *Envelope) Envelope {
	copyOfEnvelope := *envelope
	copyOfEnvelope.Payload = append([]byte(nil), envelope.Payload...)
	return copyOfEnvelope
}

func (p *EnvelopePool) Release(envelope *Envelope) {
	envelope.MatchID = ""
	envelope.Payload = envelope.Payload[:0]
	p.pool.Put(envelope)
}
