package service

import (
	"sort"

	"cardgame/internal/model"
)

type OverviewStats struct {
	CardsByRarity   map[string]int  `json:"cards_by_rarity"`
	CardsByType     map[string]int  `json:"cards_by_type"`
	MatchesByStatus map[string]int  `json:"matches_by_status"`
	TopPlayers      []*model.Player `json:"top_players"`
	TopCards        []TopCardStat   `json:"top_cards"`
}

type TopCardStat struct {
	CardID    string `json:"card_id"`
	CardName  string `json:"card_name"`
	PlayCount int    `json:"play_count"`
}

func (s *Service) Overview() (*OverviewStats, error) {
	cards := s.store.ListCards()
	cardsByRarity := make(map[string]int)
	cardsByType := make(map[string]int)
	for _, c := range cards {
		cardsByRarity[c.Rarity]++
		cardsByType[c.Type]++
	}

	matches := s.store.ListMatches()
	matchesByStatus := make(map[string]int)
	for _, m := range matches {
		matchesByStatus[m.Status]++
	}

	players := s.store.ListPlayers()
	sort.Slice(players, func(i, j int) bool {
		if players[i].Rating != players[j].Rating {
			return players[i].Rating > players[j].Rating
		}
		return players[i].Wins > players[j].Wins
	})
	topN := 10
	if len(players) < topN {
		topN = len(players)
	}
	topPlayers := make([]*model.Player, topN)
	copy(topPlayers, players[:topN])

	plays := s.store.ListPlays()
	cardPlayCount := make(map[string]int)
	cardNameMap := make(map[string]string)
	for _, c := range cards {
		cardNameMap[c.ID] = c.Name
	}
	for _, p := range plays {
		cardPlayCount[p.CardID]++
	}
	topCards := make([]TopCardStat, 0, len(cardPlayCount))
	for cardID, count := range cardPlayCount {
		topCards = append(topCards, TopCardStat{
			CardID:    cardID,
			CardName:  cardNameMap[cardID],
			PlayCount: count,
		})
	}
	sort.Slice(topCards, func(i, j int) bool {
		return topCards[i].PlayCount > topCards[j].PlayCount
	})
	if len(topCards) > 10 {
		topCards = topCards[:10]
	}

	return &OverviewStats{
		CardsByRarity:   cardsByRarity,
		CardsByType:     cardsByType,
		MatchesByStatus: matchesByStatus,
		TopPlayers:      topPlayers,
		TopCards:        topCards,
	}, nil
}
