package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	testui "github.com/flanksource/gavel/testrunner/ui"
)

// checkRunnerFlags validates the internal flags a `gavel ssh serve` runner
// starts `gavel test|lint` with.
func checkRunnerFlags(ui bool, listenerFD, resultFD int) error {
	switch {
	case !ui && listenerFD != 0:
		return fmt.Errorf("--ui-listener-fd configures the --ui server; it needs --ui")
	case listenerFD < 0 || resultFD < 0:
		return fmt.Errorf("--ui-listener-fd and --result-fd must be positive fds, got %d and %d", listenerFD, resultFD)
	case listenerFD != 0 && listenerFD == resultFD:
		return fmt.Errorf("--ui-listener-fd and --result-fd must differ, both are %d", resultFD)
	}
	return nil
}

// uiToken is the token the --ui server requires: --ui-token, else
// $GAVEL_UI_TOKEN ("" leaves the UI open).
func uiToken(flag string) string {
	if flag != "" {
		return flag
	}
	return os.Getenv(testui.TokenEnv)
}

// notifyStopSignals is a run's stop context: it ends on the first SIGINT or
// SIGTERM, or when parent ends. A run built on it is cancelled and finishes
// through its own error path (emitting its result) instead of dying mid-run,
// and its --ui is held until it ends, so a run stopped mid-flight is never
// held for a second signal. After the first signal the default disposition is
// back, so another one kills the process.
func notifyStopSignals(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	ctx, stop := signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-ctx.Done()
		stop()
	}()
	return ctx, stop
}
