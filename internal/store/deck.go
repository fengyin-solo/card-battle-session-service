package store

import (
	"cardgame/internal/model"
)

func (s *MemoryStore) CreateDeck(d *model.Deck) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.decks {
		if exist.OwnerID == d.OwnerID && exist.Name == d.Name {
			return ErrConflict
		}
	}
	s.decks[d.ID] = cloneDeck(d)
	return nil
}

func (s *MemoryStore) GetDeck(id string) (*model.Deck, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.decks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneDeck(d), nil
}

func (s *MemoryStore) ListDecks() []*model.Deck {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Deck, 0, len(s.decks))
	for _, d := range s.decks {
		list = append(list, cloneDeck(d))
	}
	return list
}

func (s *MemoryStore) UpdateDeck(d *model.Deck) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.decks[d.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.decks {
		if exist.ID != d.ID && exist.OwnerID == d.OwnerID && exist.Name == d.Name {
			return ErrConflict
		}
	}
	s.decks[d.ID] = cloneDeck(d)
	return nil
}

func (s *MemoryStore) DeleteDeck(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.decks[id]; !ok {
		return ErrNotFound
	}
	delete(s.decks, id)
	return nil
}
