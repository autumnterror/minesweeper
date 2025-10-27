package main

import (
	"log"
	"minesweeper/internal/manager2"
	"minesweeper/internal/net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	//game.Cmd()

	e := net.New(manager2.New())
	go e.MustRun(8080)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop

	if err := e.Stop(); err != nil {
		log.Println("stop echo", err)
	}
}
