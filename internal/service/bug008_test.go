package service

import (
	"testing"

	"cardgame/internal/arena"
)

func TestDelayedReplayStateCannotReplaceFinishedState(t *testing.T) {
	cache := arena.NewSegmentCache()
	svc := &Service{}
	if !svc.ApplyReplayState(cache, arena.Segment{MatchID: "match-8", Version: 2, Payload: []byte("finished")}) {
		t.Fatal("finished state was rejected")
	}
	if svc.ApplyReplayState(cache, arena.Segment{MatchID: "match-8", Version: 1, Payload: []byte("processing")}) {
		t.Fatal("delayed processing state was accepted")
	}
	state, ok := cache.Get("match-8")
	if !ok || state.Version != 2 || string(state.Payload) != "finished" {
		t.Fatalf("match state regressed: version=%d payload=%q", state.Version, state.Payload)
	}
}
