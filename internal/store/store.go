// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"cardgame/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

type Store interface {
	CreateCard(c *model.Card) error
	GetCard(id string) (*model.Card, error)
	ListCards() []*model.Card
	UpdateCard(c *model.Card) error
	DeleteCard(id string) error

	CreatePlayer(p *model.Player) error
	GetPlayer(id string) (*model.Player, error)
	ListPlayers() []*model.Player
	UpdatePlayer(p *model.Player) error
	DeletePlayer(id string) error

	CreateDeck(d *model.Deck) error
	GetDeck(id string) (*model.Deck, error)
	ListDecks() []*model.Deck
	UpdateDeck(d *model.Deck) error
	DeleteDeck(id string) error

	CreateDeckCard(dc *model.DeckCard) error
	GetDeckCard(id string) (*model.DeckCard, error)
	ListDeckCards() []*model.DeckCard
	UpdateDeckCard(dc *model.DeckCard) error
	DeleteDeckCard(id string) error

	CreateMatch(m *model.Match) error
	GetMatch(id string) (*model.Match, error)
	ListMatches() []*model.Match
	UpdateMatch(m *model.Match) error
	DeleteMatch(id string) error

	CreatePlay(p *model.Play) error
	GetPlay(id string) (*model.Play, error)
	ListPlays() []*model.Play
	UpdatePlay(p *model.Play) error
	DeletePlay(id string) error
}
