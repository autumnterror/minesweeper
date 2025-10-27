package game

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Cmd() {
	g := New(5, 5, 3)
	g.FillField()
	for {
		Clean()
		g.Print()
		if g.CheckWin() {
			g.Win()
		}
		fmt.Println("write coordinates of cell in format Y/X if u want flag write Y/X/f")

		var input string
		_, err := fmt.Scan(&input)
		if err != nil {
			panic(err)
		}

		cds := strings.Split(input, "/")
		switch len(cds) {
		case 2:
			p1, err := strconv.Atoi(cds[0])
			if err != nil {
				panic(err)
			}

			p2, err := strconv.Atoi(cds[1])
			if err != nil {
				panic(err)
			}

			g.Tap(Point{
				X: p2,
				Y: p1,
			})
		case 3:
			if cds[2] != "f" {
				panic("not f")
			}
			p1, err := strconv.Atoi(cds[0])
			if err != nil {
				panic(err)
			}

			p2, err := strconv.Atoi(cds[1])
			if err != nil {
				panic(err)
			}

			g.Flag(Point{
				X: p2,
				Y: p1,
			})
		default:
			panic("bad write")
		}
	}
}

func (g *Game) Print() {
	for y := 0; y < g.SizeY; y++ {
		if y >= 10 {
			fmt.Printf("%d ", y%10)
		} else {
			fmt.Printf("%d ", y)
		}

		for x := 0; x < g.SizeX; x++ {
			if g.F[y][x].IsFlag {
				fmt.Print("F ")
				continue
			}

			if !g.F[y][x].IsVisible {
				fmt.Print("▓ ")
				continue
			}

			switch g.F[y][x].C {
			case Digit:
				fmt.Printf("%d ", g.F[y][x].Value)
			case Empty:
				fmt.Print("* ")
			case Mine:
				fmt.Print("# ")
			}
		}
		fmt.Println()
	}
	fmt.Print("  ")
	for x := 0; x < g.SizeX; x++ {
		if x >= 10 {
			fmt.Printf("%d ", x%10)
		} else {
			fmt.Printf("%d ", x)
		}
	}
	fmt.Println()
}

func (g *Game) Lose() {
	Clean()
	fmt.Println("YOU LOOSE")
	g.Print()
	os.Exit(0)
}

func (g *Game) Win() {
	Clean()
	fmt.Println("YOU WIN")
	g.Print()
	os.Exit(0)
}
