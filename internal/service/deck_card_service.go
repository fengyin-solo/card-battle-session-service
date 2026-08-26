package service

import (
	"sort"

	"cardgame/internal/model"
	"cardgame/pkg/idgen"
	"time"
)

func (s *Service) CreateDeckCard(input model.DeckCard) (*model.DeckCard, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetDeck(input.DeckID); err != nil {
		return nil, model.NewValidationError("deck_id", "牌组不存在")
	}
	if _, err := s.store.GetCard(input.CardID); err != nil {
		return nil, model.NewValidationError("card_id", "卡牌不存在")
	}
	all := s.store.ListDeckCards()
	var totalCount int
	for _, dc := range all {
		if dc.DeckID == input.DeckID {
			totalCount += dc.Count
		}
	}
	deck, err := s.store.GetDeck(input.DeckID)
	if err != nil {
		return nil, err
	}
	if totalCount+input.Count > deck.MaxCards {
		return nil, model.NewValidationError("count", "牌组总卡数超过上限")
	}
	dc := &model.DeckCard{
		ID:        idgen.Hex(),
		DeckID:    input.DeckID,
		CardID:    input.CardID,
		Count:     input.Count,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateDeckCard(dc); err != nil {
		return nil, err
	}
	return dc, nil
}

func (s *Service) GetDeckCard(id string) (*model.DeckCard, error) {
	return s.store.GetDeckCard(id)
}

func (s *Service) ListDeckCards(filter model.DeckCardFilter, page, size int) ([]*model.DeckCard, int, error) {
	all := s.store.ListDeckCards()
	matched := make([]*model.DeckCard, 0, len(all))
	for _, dc := range all {
		if filter.Match(dc) {
			matched = append(matched, dc)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.DeckCard{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateDeckCard(id string, input model.DeckCard) (*model.DeckCard, error) {
	dc, err := s.store.GetDeckCard(id)
	if err != nil {
		return nil, err
	}
	if input.Count <= 0 {
		return nil, model.NewValidationError("count", "卡牌数量必须大于0")
	}
	if input.Count > 4 {
		return nil, model.NewValidationError("count", "同一张卡牌数量不能超过4")
	}
	all := s.store.ListDeckCards()
	var totalCount int
	for _, exist := range all {
		if exist.DeckID == dc.DeckID && exist.ID != dc.ID {
			totalCount += exist.Count
		}
	}
	deck, err := s.store.GetDeck(dc.DeckID)
	if err != nil {
		return nil, err
	}
	if totalCount+input.Count > deck.MaxCards {
		return nil, model.NewValidationError("count", "牌组总卡数超过上限")
	}
	dc.Count = input.Count
	if err := s.store.UpdateDeckCard(dc); err != nil {
		return nil, err
	}
	return dc, nil
}

func (s *Service) DeleteDeckCard(id string) error {
	return s.store.DeleteDeckCard(id)
}

func (s *Service) BatchAdjustDeckCards(deckID string, adjustments []model.DeckCardAdjustment) error {
	if _, err := s.store.GetDeck(deckID); err != nil {
		return model.NewValidationError("deck_id", "牌组不存在")
	}
	all := s.store.ListDeckCards()
	existing := make(map[string]*model.DeckCard)
	var totalCount int
	for _, dc := range all {
		if dc.DeckID == deckID {
			existing[dc.CardID] = dc
			totalCount += dc.Count
		}
	}
	deck, err := s.store.GetDeck(deckID)
	if err != nil {
		return err
	}
	var newTotal int
	for cardID, dc := range existing {
		found := false
		for _, adj := range adjustments {
			if adj.CardID == cardID {
				found = true
				break
			}
		}
		if !found {
			newTotal += dc.Count
		}
	}
	for _, adj := range adjustments {
		if adj.Count <= 0 {
			continue
		}
		if adj.Count > 4 {
			return model.NewValidationError("count", "同一张卡牌数量不能超过4")
		}
		if _, err := s.store.GetCard(adj.CardID); err != nil {
			return model.NewValidationError("card_id", "卡牌不存在: "+adj.CardID)
		}
		newTotal += adj.Count
	}
	if newTotal > deck.MaxCards {
		return model.NewValidationError("count", "批量调整后牌组总卡数超过上限")
	}
	for cardID := range existing {
		found := false
		for _, adj := range adjustments {
			if adj.CardID == cardID {
				found = true
				break
			}
		}
		if !found {
			if err := s.store.DeleteDeckCard(existing[cardID].ID); err != nil {
				return err
			}
		}
	}
	for _, adj := range adjustments {
		if adj.Count <= 0 {
			continue
		}
		if dc, ok := existing[adj.CardID]; ok {
			dc.Count = adj.Count
			if err := s.store.UpdateDeckCard(dc); err != nil {
				return err
			}
		} else {
			newDc := &model.DeckCard{
				ID:        idgen.Hex(),
				DeckID:    deckID,
				CardID:    adj.CardID,
				Count:     adj.Count,
				CreatedAt: time.Now(),
			}
			if err := s.store.CreateDeckCard(newDc); err != nil {
				return err
			}
		}
	}
	return nil
}
