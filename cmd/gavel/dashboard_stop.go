package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/flanksource/commons/logger"
)

// dashboardContext is the context a local dashboard serves under. The first SIGINT or SIGTERM ends
// it, so the dashboard shuts down; a second one exits at once, should that shutdown be stuck.
//
// The dashboard can't leave stopping to Go's default: genkit.Init, which its first model call runs,
// registers for both signals and never unregisters, and from then on neither ends the process.
func dashboardContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		logger.Infof("received %s, stopping the dashboard; signal again to exit at once", <-signals)
		cancel()
		<-signals
		os.Exit(1)
	}()
	return ctx, cancel
}
