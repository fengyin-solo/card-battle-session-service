package service

import (
	"sort"

	"cardgame/internal/model"
	"cardgame/pkg/idgen"
	"time"
)

func (s *Service) CreateCard(input model.Card) (*model.Card, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c := &model.Card{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Type:        input.Type,
		Rarity:      input.Rarity,
		Cost:        input.Cost,
		Attack:      input.Attack,
		Health:      input.Health,
		Description: input.Description,
		Status:      input.Status,
		CreatedAt:   time.Now(),
	}
	if err := s.store.CreateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCard(id string) (*model.Card, error) {
	return s.store.GetCard(id)
}

func (s *Service) ListCards(filter model.CardFilter, page, size int) ([]*model.Card, int, error) {
	all := s.store.ListCards()
	matched := make([]*model.Card, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Card{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCard(id string, input model.Card) (*model.Card, error) {
	c, err := s.store.GetCard(id)
	if err != nil {
		return nil, err
	}
	c.Name = input.Name
	c.Type = input.Type
	c.Rarity = input.Rarity
	c.Cost = input.Cost
	c.Attack = input.Attack
	c.Health = input.Health
	c.Description = input.Description
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) UpdateCardStatus(id string, newStatus string) (*model.Card, error) {
	c, err := s.store.GetCard(id)
	if err != nil {
		return nil, err
	}
	if !model.CardCanTransition(c.Status, newStatus) {
		return nil, model.NewValidationError("status", "卡牌状态不允许从 "+c.Status+" 流转到 "+newStatus)
	}
	c.Status = newStatus
	if err := s.store.UpdateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCard(id string) error {
	return s.store.DeleteCard(id)
}
