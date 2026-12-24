package slots

import (
	"context"
	"errors"
)

var errDaemonUnsupported = errors.New("slots daemon control is unsupported on windows")

func DaemonStatus(context.Context, string) (DaemonState, error) {
	return DaemonState{}, errDaemonUnsupported
}

func StartDaemon(context.Context, string) (DaemonState, error) {
	return DaemonState{}, errDaemonUnsupported
}

func StopDaemon(context.Context, string) (DaemonState, error) {
	return DaemonState{}, errDaemonUnsupported
}
