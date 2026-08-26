package service

import (
	"testing"

	"cardgame/internal/arena"
)

func TestQueuedReplayKeepsOriginalPayload(t *testing.T) {
	queue := arena.NewExportQueue()
	batch := []arena.Segment{{MatchID: "match-7", PlayerID: "player-a", Payload: []byte("first-turn")}}
	(&Service{}).QueueReplayExport(queue, batch)

	copy(batch[0].Payload, []byte("next-request"))
	batch[0].PlayerID = "player-b"
	exported := queue.Drain()
	if len(exported) != 1 || len(exported[0]) != 1 {
		t.Fatalf("unexpected export batches: %#v", exported)
	}
	segment := exported[0][0]
	if string(segment.Payload) != "first-turn" || segment.PlayerID != "player-a" {
		t.Fatalf("queued replay changed to player=%s payload=%q", segment.PlayerID, segment.Payload)
	}
}
