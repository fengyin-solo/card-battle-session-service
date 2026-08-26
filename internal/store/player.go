package store

import (
	"cardgame/internal/model"
)

func (s *MemoryStore) CreatePlayer(p *model.Player) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.players {
		if exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.players[p.ID] = clonePlayer(p)
	return nil
}

func (s *MemoryStore) GetPlayer(id string) (*model.Player, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.players[id]
	if !ok {
		return nil, ErrNotFound
	}
	return clonePlayer(p), nil
}

func (s *MemoryStore) ListPlayers() []*model.Player {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Player, 0, len(s.players))
	for _, p := range s.players {
		list = append(list, clonePlayer(p))
	}
	return list
}

func (s *MemoryStore) UpdatePlayer(p *model.Player) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.players[p.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.players {
		if exist.ID != p.ID && exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.players[p.ID] = clonePlayer(p)
	return nil
}

func (s *MemoryStore) DeletePlayer(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.players[id]; !ok {
		return ErrNotFound
	}
	delete(s.players, id)
	return nil
}
