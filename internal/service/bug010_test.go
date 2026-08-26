package service

import (
	"testing"

	"cardgame/internal/arena"
)

func TestEnvelopePoolDoesNotReusePreviousPlayer(t *testing.T) {
	pool := arena.NewEnvelopePool()
	svc := &Service{}
	var first, second arena.Envelope
	svc.DispatchEnvelope(pool, "match-10-a", "player-a", []byte("draw"), func(envelope arena.Envelope) {
		first = envelope
	})
	svc.DispatchEnvelope(pool, "match-10-b", "player-b", []byte("attack"), func(envelope arena.Envelope) {
		second = envelope
	})
	if first.Player != "player-a" {
		t.Fatalf("first envelope player=%q", first.Player)
	}
	if second.Player != "player-b" || second.MatchID != "match-10-b" || string(second.Payload) != "attack" {
		t.Fatalf("second envelope leaked player=%q match=%q payload=%q", second.Player, second.MatchID, second.Payload)
	}
}
