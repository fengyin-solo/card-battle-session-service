package model

import (
	"time"
)

const (
	MatchStatusPending  = "pending"
	MatchStatusOngoing  = "ongoing"
	MatchStatusFinished = "finished"
)

var matchStatusSet = map[string]bool{
	MatchStatusPending:  true,
	MatchStatusOngoing:  true,
	MatchStatusFinished: true,
}

var matchTransitions = map[string]map[string]bool{
	MatchStatusPending:  {MatchStatusOngoing: true},
	MatchStatusOngoing:  {MatchStatusFinished: true},
	MatchStatusFinished: {},
}

func MatchCanTransition(from, to string) bool {
	if m, ok := matchTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Match struct {
	ID           string     `json:"id"`
	PlayerAID    string     `json:"player_a_id"`
	PlayerBID    string     `json:"player_b_id"`
	Status       string     `json:"status"`
	WinnerID     string     `json:"winner_id"`
	CurrentRound int        `json:"current_round"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	EndedAt      *time.Time `json:"ended_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (m *Match) Validate() error {
	if m.PlayerAID == "" {
		return NewValidationError("player_a_id", "玩家A不能为空")
	}
	if m.PlayerBID == "" {
		return NewValidationError("player_b_id", "玩家B不能为空")
	}
	if m.PlayerAID == m.PlayerBID {
		return NewValidationError("player_b_id", "对战双方不能为同一玩家")
	}
	if m.Status == "" {
		m.Status = MatchStatusPending
	}
	if !matchStatusSet[m.Status] {
		return NewValidationError("status", "对局状态不合法")
	}
	if m.CurrentRound < 0 {
		return NewValidationError("current_round", "当前回合数不能为负数")
	}
	return nil
}

type MatchFilter struct {
	Status    string
	PlayerAID string
	PlayerBID string
}

func (f MatchFilter) Match(m *Match) bool {
	if f.Status != "" && m.Status != f.Status {
		return false
	}
	if f.PlayerAID != "" && m.PlayerAID != f.PlayerAID && m.PlayerBID != f.PlayerAID {
		return false
	}
	if f.PlayerBID != "" && m.PlayerAID != f.PlayerBID && m.PlayerBID != f.PlayerBID {
		return false
	}
	return true
}
