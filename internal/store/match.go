package store

import (
	"cardgame/internal/model"
)

func (s *MemoryStore) CreateMatch(m *model.Match) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.matches[m.ID] = cloneMatch(m)
	return nil
}

func (s *MemoryStore) GetMatch(id string) (*model.Match, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.matches[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneMatch(m), nil
}

func (s *MemoryStore) ListMatches() []*model.Match {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Match, 0, len(s.matches))
	for _, m := range s.matches {
		list = append(list, cloneMatch(m))
	}
	return list
}

func (s *MemoryStore) UpdateMatch(m *model.Match) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.matches[m.ID]; !ok {
		return ErrNotFound
	}
	s.matches[m.ID] = cloneMatch(m)
	return nil
}

func (s *MemoryStore) DeleteMatch(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.matches[id]; !ok {
		return ErrNotFound
	}
	delete(s.matches, id)
	return nil
}
