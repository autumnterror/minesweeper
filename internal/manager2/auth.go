package manager2

import (
	"errors"
	"minesweeper/internal/game"
	"slices"
)

type Repo interface {
	GetGame(id string) (*game.Game, error)
	SetGame(*game.Game)
	RmGame(id string) error
	GetAll() []*game.Game
}

type Manager struct {
	gs []*game.Game
}

func New() *Manager {
	return &Manager{gs: make([]*game.Game, 0)}
}

func (m *Manager) GetGame(id string) (*game.Game, error) {
	idx := slices.IndexFunc(m.gs, func(g *game.Game) bool {
		return g.Id == id
	})
	if idx != -1 {
		return m.gs[idx], nil
	}
	return nil, errors.New("game not exist")
}
func (m *Manager) SetGame(g *game.Game) {
	m.gs = append(m.gs, g)
}
func (m *Manager) RmGame(id string) error {
	idx := slices.IndexFunc(m.gs, func(g *game.Game) bool {
		return g.Id == id
	})
	if idx != -1 {
		m.gs = append(m.gs[:idx], m.gs[idx+1:]...)
		return nil
	}
	return errors.New("game not exist")
}

func (m *Manager) GetAll() []*game.Game {
	return m.gs
}
