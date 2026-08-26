package service

import (
	"sort"

	"cardgame/internal/model"
	"cardgame/pkg/idgen"
	"time"
)

func (s *Service) CreatePlayer(input model.Player) (*model.Player, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	p := &model.Player{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Rating:    input.Rating,
		Wins:      0,
		Losses:    0,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreatePlayer(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetPlayer(id string) (*model.Player, error) {
	return s.store.GetPlayer(id)
}

func (s *Service) ListPlayers(filter model.PlayerFilter, page, size int) ([]*model.Player, int, error) {
	all := s.store.ListPlayers()
	matched := make([]*model.Player, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Player{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdatePlayer(id string, input model.Player) (*model.Player, error) {
	p, err := s.store.GetPlayer(id)
	if err != nil {
		return nil, err
	}
	p.Name = input.Name
	p.Rating = input.Rating
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePlayer(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) DeletePlayer(id string) error {
	return s.store.DeletePlayer(id)
}
