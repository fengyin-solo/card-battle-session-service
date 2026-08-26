package store

import (
	"cardgame/internal/model"
)

func (s *MemoryStore) CreateCard(c *model.Card) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.cards {
		if exist.Name == c.Name {
			return ErrConflict
		}
	}
	s.cards[c.ID] = cloneCard(c)
	return nil
}

func (s *MemoryStore) GetCard(id string) (*model.Card, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.cards[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneCard(c), nil
}

func (s *MemoryStore) ListCards() []*model.Card {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Card, 0, len(s.cards))
	for _, c := range s.cards {
		list = append(list, cloneCard(c))
	}
	return list
}

func (s *MemoryStore) UpdateCard(c *model.Card) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cards[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.cards {
		if exist.ID != c.ID && exist.Name == c.Name {
			return ErrConflict
		}
	}
	s.cards[c.ID] = cloneCard(c)
	return nil
}

func (s *MemoryStore) DeleteCard(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cards[id]; !ok {
		return ErrNotFound
	}
	delete(s.cards, id)
	return nil
}
