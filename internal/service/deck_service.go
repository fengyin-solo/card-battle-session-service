package service

import (
	"sort"

	"cardgame/internal/model"
	"cardgame/pkg/idgen"
	"time"
)

func (s *Service) CreateDeck(input model.Deck) (*model.Deck, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPlayer(input.OwnerID); err != nil {
		return nil, model.NewValidationError("owner_id", "拥有者玩家不存在")
	}
	d := &model.Deck{
		ID:        idgen.Hex(),
		Name:      input.Name,
		OwnerID:   input.OwnerID,
		MaxCards:  input.MaxCards,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.store.CreateDeck(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) GetDeck(id string) (*model.Deck, error) {
	return s.store.GetDeck(id)
}

func (s *Service) ListDecks(filter model.DeckFilter, page, size int) ([]*model.Deck, int, error) {
	all := s.store.ListDecks()
	matched := make([]*model.Deck, 0, len(all))
	for _, d := range all {
		if filter.Match(d) {
			matched = append(matched, d)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Deck{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateDeck(id string, input model.Deck) (*model.Deck, error) {
	d, err := s.store.GetDeck(id)
	if err != nil {
		return nil, err
	}
	d.Name = input.Name
	d.MaxCards = input.MaxCards
	d.UpdatedAt = time.Now()
	if err := d.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateDeck(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) DeleteDeck(id string) error {
	return s.store.DeleteDeck(id)
}
