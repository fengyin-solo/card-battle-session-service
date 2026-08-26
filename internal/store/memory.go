package store

import (
	"sync"

	"cardgame/internal/model"
)

type MemoryStore struct {
	mu        sync.RWMutex
	cards     map[string]*model.Card
	players   map[string]*model.Player
	decks     map[string]*model.Deck
	deckCards map[string]*model.DeckCard
	matches   map[string]*model.Match
	plays     map[string]*model.Play
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		cards:     make(map[string]*model.Card),
		players:   make(map[string]*model.Player),
		decks:     make(map[string]*model.Deck),
		deckCards: make(map[string]*model.DeckCard),
		matches:   make(map[string]*model.Match),
		plays:     make(map[string]*model.Play),
	}
}

var _ Store = (*MemoryStore)(nil)
