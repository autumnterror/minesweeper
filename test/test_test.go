package test

import (
	"fmt"
	"testing"
)

type Point struct {
	X int
	Y int
}

func Test(t *testing.T) {
	for i := 0; i < 300; i++ {
		fmt.Printf("%d: %c ", i, i)
		if i%10 == 0 {
			fmt.Println()
		}
	}

	//ff := make(map[Point]int, 1)
	//ff[Point{
	//	X: 1,
	//	Y: 2,
	//}] = 2
	//ff[Point{
	//	X: 2,
	//	Y: 3,
	//}] = 3
	//log.Println(ff[Point{
	//	X: 2,
	//	Y: 3,
	//}])
	//log.Println(ff[Point{
	//	X: 1,
	//	Y: 2,
	//}])
}
