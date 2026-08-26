package store

import "cardgame/internal/model"

func cloneCard(v *model.Card) *model.Card {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func clonePlayer(v *model.Player) *model.Player {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func cloneDeck(v *model.Deck) *model.Deck {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func cloneDeckCard(v *model.DeckCard) *model.DeckCard {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func cloneMatch(v *model.Match) *model.Match {
	if v == nil {
		return nil
	}
	c := *v
	if v.StartedAt != nil {
		started := *v.StartedAt
		c.StartedAt = &started
	}
	if v.EndedAt != nil {
		ended := *v.EndedAt
		c.EndedAt = &ended
	}
	return &c
}

func clonePlay(v *model.Play) *model.Play {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}
