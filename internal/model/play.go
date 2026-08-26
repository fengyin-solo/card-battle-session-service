package model

import (
	"time"
)

type Play struct {
	ID       string    `json:"id"`
	MatchID  string    `json:"match_id"`
	PlayerID string    `json:"player_id"`
	CardID   string    `json:"card_id"`
	Round    int       `json:"round"`
	Sequence int       `json:"sequence"`
	PlayedAt time.Time `json:"played_at"`
}

func (p *Play) Validate() error {
	if p.MatchID == "" {
		return NewValidationError("match_id", "对局ID不能为空")
	}
	if p.PlayerID == "" {
		return NewValidationError("player_id", "玩家ID不能为空")
	}
	if p.CardID == "" {
		return NewValidationError("card_id", "卡牌ID不能为空")
	}
	if p.Round <= 0 {
		return NewValidationError("round", "回合数必须大于0")
	}
	if p.Sequence < 0 {
		return NewValidationError("sequence", "出牌顺序不能为负数")
	}
	return nil
}

type PlayFilter struct {
	MatchID  string
	PlayerID string
	Round    int
}

func (f PlayFilter) Match(p *Play) bool {
	if f.MatchID != "" && p.MatchID != f.MatchID {
		return false
	}
	if f.PlayerID != "" && p.PlayerID != f.PlayerID {
		return false
	}
	if f.Round > 0 && p.Round != f.Round {
		return false
	}
	return true
}

type PlayBatchDelete struct {
	IDs []string `json:"ids"`
}
