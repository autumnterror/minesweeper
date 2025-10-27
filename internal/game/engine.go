package game

import (
	"github.com/google/uuid"
	"math/rand"
)

type Game struct {
	Id          string   `json:"id"`
	F           [][]Cell `json:"field"`
	SizeX       int      `json:"sizeX"`
	SizeY       int      `json:"sizeY"`
	MinesAmount int      `json:"minesAmount"`
	IsLose      bool
}

type Cell struct {
	C         content `json:"c"`
	Value     int     `json:"value"`
	IsVisible bool    `json:"isVisible"`
	IsFlag    bool    `json:"isFlag"`
}

func New(
	sizeX int,
	sizeY int,
	minesAmount int,
) *Game {
	field := make([][]Cell, sizeY)
	for i := range field {
		field[i] = make([]Cell, sizeX)
	}
	return &Game{
		Id:          uuid.NewString(),
		F:           field,
		SizeX:       sizeX,
		SizeY:       sizeY,
		MinesAmount: minesAmount,
	}
}

func (g *Game) Tap(p Point) {
	//if g.F[p.Y][p.X].IsFlag {
	//	g.F[p.Y][p.X].IsFlag = false
	//	return
	//}
	switch g.F[p.Y][p.X].C {
	case Digit:
		g.F[p.Y][p.X].IsVisible = true
	case Empty:
		g.OpenEmpty(p)
	case Mine:
		g.F[p.Y][p.X].IsVisible = true
		g.IsLose = true
	}
}

func (g *Game) Flag(p Point) {
	if g.F[p.Y][p.X].IsVisible {
		return
	}
	if g.F[p.Y][p.X].IsFlag {
		g.F[p.Y][p.X].IsFlag = false
	} else {
		g.F[p.Y][p.X].IsFlag = true
	}
}

func (g *Game) FillField() {
	// fill all mines
	ff := make(map[Point]bool, g.MinesAmount)
	for i := 0; i < g.MinesAmount; i++ {
		for {
			rp := Point{
				X: rand.Intn(g.SizeX),
				Y: rand.Intn(g.SizeY),
			}
			if !ff[rp] {
				ff[rp] = true
				g.F[rp.Y][rp.X].C = Mine
				break
			}
		}
	}

	for y := 0; y < g.SizeY; y++ {
		for x := 0; x < g.SizeX; x++ {
			// count all mines around cell
			if g.F[y][x].C == Empty {
				for y1 := -1; y1 <= 1; y1++ {
					for x1 := -1; x1 <= 1; x1++ {
						newY := y + y1
						newX := x + x1
						if newY < 0 || newY >= g.SizeY || newX < 0 || newX >= g.SizeX {
							continue
						}
						if g.F[newY][newX].C == Mine {
							g.F[y][x].Value++
						}
					}
				}
				if g.F[y][x].Value != 0 {
					g.F[y][x].C = Digit
				} else {
					g.F[y][x].C = Empty
				}

			}
		}
	}
}

func (g *Game) CheckWin() bool {
	for y := 0; y < g.SizeY; y++ {
		for x := 0; x < g.SizeX; x++ {
			if !g.F[y][x].IsFlag && g.F[y][x].C == Mine || g.F[y][x].IsFlag && g.F[y][x].C != Mine {
				return false
			}
		}
	}
	return true
}

func (g *Game) OpenEmpty(p Point) {
	if g.F[p.Y][p.X].IsVisible {
		return
	}

	g.F[p.Y][p.X].IsVisible = true

	for y1 := -1; y1 <= 1; y1++ {
		for x1 := -1; x1 <= 1; x1++ {
			if y1 != 0 && x1 != 0 {
				continue
			}
			newY := p.Y + y1
			newX := p.X + x1
			if newY < 0 || newY >= g.SizeY || newX < 0 || newX >= g.SizeX {
				continue
			}
			if g.F[newY][newX].C == Empty || g.F[newY][newX].C == Digit && g.F[p.Y][p.X].C == Empty {
				g.OpenEmpty(Point{
					X: newX,
					Y: newY,
				})
			}
		}
	}

}
