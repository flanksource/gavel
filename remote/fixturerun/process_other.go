//go:build !unix

package fixturerun

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// StartOptions starts one detached run (unix runners only).
type StartOptions struct {
	SuperviseOptions
	Timeout time.Duration
}

func unsupported() error {
	return fmt.Errorf("detached fixture runs need a unix runner, not %s", runtime.GOOS)
}

func Alive(Record) bool { return false }

func Supervise(context.Context, SuperviseOptions) error { return unsupported() }

func Start(context.Context, StartOptions) (Record, error) { return Record{}, unsupported() }

func Stop(context.Context, string, string, time.Duration) (Record, error) {
	return Record{}, unsupported()
}
