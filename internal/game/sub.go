package game

import (
	"os"
	"os/exec"
)

func Clean() {
	cmd := exec.Command("cmd", "/C", "cls")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

//func isIn[T comparable] (v T, vs []T) bool {
//	for _, val := range vs {
//		if val == v {
//			return true
//		}
//	}
//	return false
//}
