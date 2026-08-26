package service

import (
	"sort"

	"cardgame/internal/model"
)

func (s *Service) CreatePlay(input model.Play) (*model.Play, error) {
	return s.RecordPlay(input.MatchID, input)
}

func (s *Service) GetPlay(id string) (*model.Play, error) {
	return s.store.GetPlay(id)
}

func (s *Service) ListPlays(filter model.PlayFilter, page, size int) ([]*model.Play, int, error) {
	all := s.store.ListPlays()
	matched := make([]*model.Play, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].Round != matched[j].Round {
			return matched[i].Round > matched[j].Round
		}
		return matched[i].Sequence > matched[j].Sequence
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Play{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeletePlay(id string) error {
	return s.store.DeletePlay(id)
}

func (s *Service) BatchDeletePlays(ids []string) (int, error) {
	deleted := 0
	for _, id := range ids {
		if err := s.store.DeletePlay(id); err == nil {
			deleted++
		}
	}
	return deleted, nil
}
