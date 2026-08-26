package model

import (
	"strings"
	"time"
)

const (
	CardTypeUnit  = "unit"
	CardTypeSpell = "spell"
	CardTypeTrap  = "trap"

	CardRarityCommon    = "common"
	CardRarityRare      = "rare"
	CardRarityEpic      = "epic"
	CardRarityLegendary = "legendary"

	CardStatusActive = "active"
	CardStatusBanned = "banned"
)

var cardTypeSet = map[string]bool{
	CardTypeUnit:  true,
	CardTypeSpell: true,
	CardTypeTrap:  true,
}

var cardRaritySet = map[string]bool{
	CardRarityCommon:    true,
	CardRarityRare:      true,
	CardRarityEpic:      true,
	CardRarityLegendary: true,
}

var cardTransitions = map[string]map[string]bool{
	CardStatusActive: {CardStatusBanned: true},
	CardStatusBanned: {CardStatusActive: true},
}

func CardCanTransition(from, to string) bool {
	if m, ok := cardTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Card struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Rarity      string    `json:"rarity"`
	Cost        int       `json:"cost"`
	Attack      int       `json:"attack"`
	Health      int       `json:"health"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func (c *Card) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return NewValidationError("name", "卡牌名称不能为空")
	}
	if c.Type == "" {
		return NewValidationError("type", "卡牌类型不能为空")
	}
	if !cardTypeSet[c.Type] {
		return NewValidationError("type", "卡牌类型不合法")
	}
	if c.Rarity == "" {
		return NewValidationError("rarity", "卡牌稀有度不能为空")
	}
	if !cardRaritySet[c.Rarity] {
		return NewValidationError("rarity", "卡牌稀有度不合法")
	}
	if c.Cost < 0 {
		return NewValidationError("cost", "卡牌费用不能为负数")
	}
	if c.Attack < 0 {
		return NewValidationError("attack", "攻击力不能为负数")
	}
	if c.Health < 0 {
		return NewValidationError("health", "生命值不能为负数")
	}
	if c.Status == "" {
		c.Status = CardStatusActive
	}
	if c.Status != CardStatusActive && c.Status != CardStatusBanned {
		return NewValidationError("status", "卡牌状态不合法")
	}
	return nil
}

type CardFilter struct {
	Type    string
	Rarity  string
	Status  string
	Keyword string
}

func (f CardFilter) Match(c *Card) bool {
	if f.Type != "" && c.Type != f.Type {
		return false
	}
	if f.Rarity != "" && c.Rarity != f.Rarity {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Name), k) &&
			!strings.Contains(strings.ToLower(c.Description), k) {
			return false
		}
	}
	return true
}
