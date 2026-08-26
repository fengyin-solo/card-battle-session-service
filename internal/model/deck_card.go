package model

import (
	"time"
)

type DeckCard struct {
	ID        string    `json:"id"`
	DeckID    string    `json:"deck_id"`
	CardID    string    `json:"card_id"`
	Count     int       `json:"count"`
	CreatedAt time.Time `json:"created_at"`
}

func (dc *DeckCard) Validate() error {
	if dc.DeckID == "" {
		return NewValidationError("deck_id", "牌组ID不能为空")
	}
	if dc.CardID == "" {
		return NewValidationError("card_id", "卡牌ID不能为空")
	}
	if dc.Count <= 0 {
		return NewValidationError("count", "卡牌数量必须大于0")
	}
	if dc.Count > 4 {
		return NewValidationError("count", "同一张卡牌数量不能超过4")
	}
	return nil
}

type DeckCardFilter struct {
	DeckID string
	CardID string
}

func (f DeckCardFilter) Match(dc *DeckCard) bool {
	if f.DeckID != "" && dc.DeckID != f.DeckID {
		return false
	}
	if f.CardID != "" && dc.CardID != f.CardID {
		return false
	}
	return true
}

type DeckCardBatchAdjust struct {
	Adjustments []DeckCardAdjustment `json:"adjustments"`
}

type DeckCardAdjustment struct {
	CardID string `json:"card_id"`
	Count  int    `json:"count"`
}
