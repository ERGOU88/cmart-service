package event

import (
	"cmart-service/server/global/app/log"
	"os"
	"os/signal"
	"syscall"
)

var closing bool

func InitSignal() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGINT)
	for {
		s := <-sigChan
		switch s {
		case syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGINT:
			log.Log.Errorf("system signal")
			closing = true
			return
		case syscall.SIGHUP:
			reload()
		default:
			return
		}
	}
}

func reload() {
}
