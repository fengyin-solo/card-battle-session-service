package model

import (
	"strings"
	"time"
)

type Deck struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	OwnerID   string    `json:"owner_id"`
	MaxCards  int       `json:"max_cards"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (d *Deck) Validate() error {
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" {
		return NewValidationError("name", "牌组名称不能为空")
	}
	if d.OwnerID == "" {
		return NewValidationError("owner_id", "拥有者不能为空")
	}
	if d.MaxCards <= 0 {
		d.MaxCards = 30
	}
	if d.MaxCards > 60 {
		return NewValidationError("max_cards", "牌组最大卡数不能超过60")
	}
	return nil
}

type DeckFilter struct {
	OwnerID string
	Keyword string
}

func (f DeckFilter) Match(d *Deck) bool {
	if f.OwnerID != "" && d.OwnerID != f.OwnerID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(d.Name), k) {
			return false
		}
	}
	return true
}
