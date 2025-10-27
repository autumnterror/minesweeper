package net

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"minesweeper/internal/game"
	"net/http"
)

func (e *Echo) Healthz(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "health"})
}

type GameView struct {
	Id          string        `json:"id"`
	SizeX       int           `json:"sizeX"`
	SizeY       int           `json:"sizeY"`
	MinesAmount int           `json:"minesAmount"`
	Field       [][]game.Cell `json:"field"`
}

type MoveResponse struct {
	State  GameView `json:"state"`
	Status string   `json:"status"` // "continue" | "win" | "lose"
}

const (
	Continue = "continue"
	Win      = "win"
	Lose     = "lose"
)

func (e *Echo) CreateGame(c echo.Context) error {
	var setup struct {
		SizeX int `json:"sizeX"`
		SizeY int `json:"sizeY"`
		Mines int `json:"mines"`
	}
	if err := c.Bind(&setup); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad json"})
	}
	if setup.SizeX < 1 || setup.SizeY < 1 || setup.Mines < 0 || setup.Mines >= setup.SizeX*setup.SizeY {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad sizes or mines"})
	}

	g := game.New(setup.SizeX, setup.SizeY, setup.Mines)
	g.FillField()
	e.m.SetGame(g)

	return c.JSON(http.StatusCreated, MoveResponse{State: viewFromGame(g), Status: Continue})
}

func (e *Echo) GetGame(c echo.Context) error {
	id := c.QueryParam("id")
	if uuid.Validate(id) != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad req"})
	}
	g, err := e.m.GetGame(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "game not exist"})
	}
	return c.JSON(http.StatusOK, MoveResponse{State: viewFromGame(g), Status: Continue})
}

func (e *Echo) Tap(c echo.Context) error {
	id := c.QueryParam("id")
	if uuid.Validate(id) != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad req"})
	}
	var p game.Point
	if err := c.Bind(&p); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad json"})
	}
	g, err := e.m.GetGame(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "game not exist"})
	}
	if p.X < 0 || p.X >= g.SizeX || p.Y < 0 || p.Y >= g.SizeY {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad point"})
	}

	g.Tap(p)
	if g.IsLose {
		resp := MoveResponse{State: viewFromGame(g), Status: Lose}
		_ = e.m.RmGame(id)
		return c.JSON(http.StatusOK, resp)
	}
	return c.JSON(http.StatusOK, MoveResponse{State: viewFromGame(g), Status: Continue})
}

func (e *Echo) Flag(c echo.Context) error {
	id := c.QueryParam("id")
	if uuid.Validate(id) != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad req"})
	}
	var p game.Point
	if err := c.Bind(&p); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad json"})
	}
	g, err := e.m.GetGame(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "game not exist"})
	}
	if p.X < 0 || p.X >= g.SizeX || p.Y < 0 || p.Y >= g.SizeY {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad point"})
	}
	g.Flag(p)
	if g.CheckWin() {
		return c.JSON(http.StatusOK, MoveResponse{State: viewFromGame(g), Status: Win})
	}
	return c.JSON(http.StatusOK, MoveResponse{State: viewFromGame(g), Status: Continue})
}

func (e *Echo) RemoveGame(c echo.Context) error {
	id := c.QueryParam("id")
	if uuid.Validate(id) != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "bad req"})
	}
	err := e.m.RmGame(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "game not exist"})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "game delete"})
}

func viewFromGame(g *game.Game) GameView {
	v := GameView{
		Id:          g.Id,
		SizeX:       g.SizeX,
		SizeY:       g.SizeY,
		MinesAmount: g.MinesAmount,
		Field:       make([][]game.Cell, g.SizeY),
	}
	for y := 0; y < g.SizeY; y++ {
		row := make([]game.Cell, g.SizeX)
		copy(row, g.F[y])
		for x := 0; x < g.SizeX; x++ {
			if !row[x].IsVisible {
				row[x].C = -1
				row[x].Value = -1
			}
		}
		v.Field[y] = row
	}
	return v
}
