package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/remote/job"
)

// usagePause is how often a runner is told at most what the run's models used.
var usagePause = 3 * time.Second

// resultPipe is what a `gavel ssh serve` runner reads from the run it started:
// the finished run and, if it asked, what the run's models used until then.
type resultPipe struct {
	file *os.File
	// endUsage writes the last totals and closes their pipe. The runner reads that
	// to its end before it sends the result on.
	endUsage func() error
}

// openResultPipe adopts the pipes of --result-fd and --usage-fd; nil without the first.
func openResultPipe(resultFD, usageFD int, meter *aiuse.Meter) (*resultPipe, error) {
	if usageFD != 0 && resultFD == 0 {
		return nil, errors.New("--usage-fd goes with --result-fd")
	}
	file, err := openInheritedFD("result-fd", resultFD)
	if err != nil || file == nil {
		return nil, err
	}
	usage, err := openInheritedFD("usage-fd", usageFD)
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return &resultPipe{file: file, endUsage: writeUsage(usage, meter)}, nil
}

// writeUsage writes what meter counts to pipe, until the end it returns is called. A nil pipe takes nothing.
func writeUsage(pipe *os.File, meter *aiuse.Meter) (end func() error) {
	if pipe == nil {
		return func() error { return nil }
	}
	var failed error
	stop := meter.Follow(usagePause, func(totals []client.AIUsage) {
		if failed == nil {
			failed = job.WriteUsage(pipe, totals)
		}
	})
	return func() error {
		stop()
		if err := errors.Join(failed, pipe.Close()); err != nil {
			return fmt.Errorf("--usage-fd: %w", err)
		}
		return nil
	}
}

func (p *resultPipe) end() error {
	if p.endUsage == nil {
		return nil
	}
	return p.endUsage()
}
