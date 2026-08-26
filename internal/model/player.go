package model

import (
	"strings"
	"time"
)

type Player struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Rating    int       `json:"rating"`
	Wins      int       `json:"wins"`
	Losses    int       `json:"losses"`
	CreatedAt time.Time `json:"created_at"`
}

func (p *Player) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return NewValidationError("name", "玩家名称不能为空")
	}
	if p.Rating < 0 {
		return NewValidationError("rating", "评分不能为负数")
	}
	if p.Wins < 0 {
		return NewValidationError("wins", "胜场数不能为负数")
	}
	if p.Losses < 0 {
		return NewValidationError("losses", "败场数不能为负数")
	}
	return nil
}

type PlayerFilter struct {
	Keyword string
}

func (f PlayerFilter) Match(p *Player) bool {
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Name), k) {
			return false
		}
	}
	return true
}
