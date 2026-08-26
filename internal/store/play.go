package store

import (
	"cardgame/internal/model"
)

func (s *MemoryStore) CreatePlay(p *model.Play) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.plays[p.ID] = clonePlay(p)
	return nil
}

func (s *MemoryStore) GetPlay(id string) (*model.Play, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.plays[id]
	if !ok {
		return nil, ErrNotFound
	}
	return clonePlay(p), nil
}

func (s *MemoryStore) ListPlays() []*model.Play {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Play, 0, len(s.plays))
	for _, p := range s.plays {
		list = append(list, clonePlay(p))
	}
	return list
}

func (s *MemoryStore) UpdatePlay(p *model.Play) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.plays[p.ID]; !ok {
		return ErrNotFound
	}
	s.plays[p.ID] = clonePlay(p)
	return nil
}

func (s *MemoryStore) DeletePlay(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.plays[id]; !ok {
		return ErrNotFound
	}
	delete(s.plays, id)
	return nil
}
