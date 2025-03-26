package event

import (
	"os"
	"os/signal"
	"syscall"
	"fmt"
)

var closing bool

func InitSignal() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGINT)
	for {
		s := <-sigChan
		switch s {
		case syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT:
			fmt.Println("system signal")
			closing = true
			return
		default:
			return
		}
	}
}

func reload() {
}
