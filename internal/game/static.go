package game

type content int

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

const (
	Empty content = iota
	Mine
	Digit
)
