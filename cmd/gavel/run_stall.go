package main

import (
	"time"

	"github.com/flanksource/clicky/task"
)

type stallCheck struct {
	Now, Started time.Time
	Window       time.Duration
}

// runStalled reports whether no task in the process changed for a whole
// window (counted from the run's start when none has yet) and no declared wait
// (task.ExpectWait), such as a fixture polling a readiness probe or sleeping
// before a retry, is still before its deadline.
func runStalled(check stallCheck) bool {
	if len(task.ExpectedWaits(check.Now)) > 0 {
		return false
	}
	last := task.LastActivity()
	if last.Before(check.Started) {
		last = check.Started
	}
	return check.Now.Sub(last) >= check.Window
}
