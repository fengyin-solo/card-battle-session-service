package store

import (
	"cardgame/internal/model"
)

func (s *MemoryStore) CreateDeckCard(dc *model.DeckCard) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.deckCards {
		if exist.DeckID == dc.DeckID && exist.CardID == dc.CardID {
			return ErrConflict
		}
	}
	s.deckCards[dc.ID] = cloneDeckCard(dc)
	return nil
}

func (s *MemoryStore) GetDeckCard(id string) (*model.DeckCard, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	dc, ok := s.deckCards[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneDeckCard(dc), nil
}

func (s *MemoryStore) ListDeckCards() []*model.DeckCard {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.DeckCard, 0, len(s.deckCards))
	for _, dc := range s.deckCards {
		list = append(list, cloneDeckCard(dc))
	}
	return list
}

func (s *MemoryStore) UpdateDeckCard(dc *model.DeckCard) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.deckCards[dc.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.deckCards {
		if exist.ID != dc.ID && exist.DeckID == dc.DeckID && exist.CardID == dc.CardID {
			return ErrConflict
		}
	}
	s.deckCards[dc.ID] = cloneDeckCard(dc)
	return nil
}

func (s *MemoryStore) DeleteDeckCard(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.deckCards[id]; !ok {
		return ErrNotFound
	}
	delete(s.deckCards, id)
	return nil
}
