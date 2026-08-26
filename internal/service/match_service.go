package service

import (
	"sort"
	"time"

	"cardgame/internal/model"
	"cardgame/pkg/idgen"
)

func (s *Service) CreateMatch(input model.Match) (*model.Match, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPlayer(input.PlayerAID); err != nil {
		return nil, model.NewValidationError("player_a_id", "玩家A不存在")
	}
	if _, err := s.store.GetPlayer(input.PlayerBID); err != nil {
		return nil, model.NewValidationError("player_b_id", "玩家B不存在")
	}
	m := &model.Match{
		ID:           idgen.Hex(),
		PlayerAID:    input.PlayerAID,
		PlayerBID:    input.PlayerBID,
		Status:       model.MatchStatusPending,
		CurrentRound: 0,
		CreatedAt:    time.Now(),
	}
	if err := s.store.CreateMatch(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) GetMatch(id string) (*model.Match, error) {
	return s.store.GetMatch(id)
}

func (s *Service) ListMatches(filter model.MatchFilter, page, size int) ([]*model.Match, int, error) {
	all := s.store.ListMatches()
	matched := make([]*model.Match, 0, len(all))
	for _, m := range all {
		if filter.Match(m) {
			matched = append(matched, m)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Match{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateMatch(id string, input model.Match) (*model.Match, error) {
	m, err := s.store.GetMatch(id)
	if err != nil {
		return nil, err
	}
	if input.PlayerAID != "" {
		m.PlayerAID = input.PlayerAID
	}
	if input.PlayerBID != "" {
		m.PlayerBID = input.PlayerBID
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	if m.PlayerAID == m.PlayerBID {
		return nil, model.NewValidationError("player_b_id", "对战双方不能为同一玩家")
	}
	if _, err := s.store.GetPlayer(m.PlayerAID); err != nil {
		return nil, model.NewValidationError("player_a_id", "玩家A不存在")
	}
	if _, err := s.store.GetPlayer(m.PlayerBID); err != nil {
		return nil, model.NewValidationError("player_b_id", "玩家B不存在")
	}
	if err := s.store.UpdateMatch(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) StartMatch(id string) (*model.Match, error) {
	m, err := s.store.GetMatch(id)
	if err != nil {
		return nil, err
	}
	if !model.MatchCanTransition(m.Status, model.MatchStatusOngoing) {
		return nil, model.NewValidationError("status", "对局状态不允许从 "+m.Status+" 流转到 ongoing")
	}
	m.Status = model.MatchStatusOngoing
	now := time.Now()
	m.StartedAt = &now
	if err := s.store.UpdateMatch(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) RecordPlay(matchID string, input model.Play) (*model.Play, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	m, err := s.store.GetMatch(matchID)
	if err != nil {
		return nil, model.NewValidationError("match_id", "对局不存在")
	}
	if m.Status != model.MatchStatusOngoing {
		return nil, model.NewValidationError("status", "对局未在进行中，无法记录出牌")
	}
	if input.PlayerID != m.PlayerAID && input.PlayerID != m.PlayerBID {
		return nil, model.NewValidationError("player_id", "该玩家不在此对局中")
	}
	if _, err := s.store.GetCard(input.CardID); err != nil {
		return nil, model.NewValidationError("card_id", "卡牌不存在")
	}
	if input.Round > m.CurrentRound+1 {
		return nil, model.NewValidationError("round", "回合数跳度过大")
	}
	if input.Round > m.CurrentRound {
		m.CurrentRound = input.Round
		if err := s.store.UpdateMatch(m); err != nil {
			return nil, err
		}
	}
	p := &model.Play{
		ID:       idgen.Hex(),
		MatchID:  matchID,
		PlayerID: input.PlayerID,
		CardID:   input.CardID,
		Round:    input.Round,
		Sequence: input.Sequence,
		PlayedAt: time.Now(),
	}
	if err := s.store.CreatePlay(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) FinishMatch(id string, winnerID string) (*model.Match, error) {
	m, err := s.store.GetMatch(id)
	if err != nil {
		return nil, err
	}
	if !model.MatchCanTransition(m.Status, model.MatchStatusFinished) {
		return nil, model.NewValidationError("status", "对局状态不允许从 "+m.Status+" 流转到 finished")
	}
	if winnerID != "" && winnerID != m.PlayerAID && winnerID != m.PlayerBID {
		return nil, model.NewValidationError("winner_id", "获胜者不在此对局中")
	}
	m.Status = model.MatchStatusFinished
	m.WinnerID = winnerID
	now := time.Now()
	m.EndedAt = &now
	if err := s.store.UpdateMatch(m); err != nil {
		return nil, err
	}
	if winnerID != "" {
		winner, err := s.store.GetPlayer(winnerID)
		if err == nil {
			winner.Wins++
			_ = s.store.UpdatePlayer(winner)
		}
		loserID := m.PlayerAID
		if winnerID == m.PlayerAID {
			loserID = m.PlayerBID
		}
		loser, err := s.store.GetPlayer(loserID)
		if err == nil {
			loser.Losses++
			_ = s.store.UpdatePlayer(loser)
		}
	}
	return m, nil
}

func (s *Service) DeleteMatch(id string) error {
	return s.store.DeleteMatch(id)
}
